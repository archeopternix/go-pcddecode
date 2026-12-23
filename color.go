// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted RGB conversion from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"context"
	"fmt"
	"image"
	"math"
)

const maxColorIndex = 1388

// FloatRGB stores oriented, tightly packed RGB triples in row-major order.
// Bounds match Result.Image. RawRGB uses unclipped reference index units
// (nominally 0..1388) before linearization or white adaptation. For a source
// transform, Space and Result.WhiteBalance describe the output, with 1 at
// reference white. Neither representation is clamped to its nominal range.
type FloatRGB struct {
	Space ColorSpace
	Pix   []float32
}

func convertRGB(ctx context.Context, p planes, opts Options, result *Result, warnings *warningList) error {
	orientation := result.Metadata.Orientation
	if err := ctx.Err(); err != nil {
		return err
	}
	for i := 1; i < len(p.pixels) && p.pixels[i] != nil; i++ {
		chroma, err := interpolate(ctx, p.pixels[i], nil, p.w/2, p.h/2)
		if err != nil {
			return err
		}
		p.pixels[i] = chroma
	}
	w, h := orientedSize(p.w, p.h, orientation)
	rect := image.Rect(0, 0, w, h)
	var pix []byte
	bytesPerPixel := 4
	if opts.BitDepth == Depth16 {
		out := image.NewNRGBA64(rect)
		result.Image, pix = out, out.Pix
		bytesPerPixel = 8
	} else {
		out := image.NewNRGBA(rect)
		result.Image, pix = out, out.Pix
	}

	// Walk the source in row order and step directly through the oriented image.
	stride := w * bytesPerPixel
	start, dx, dy := 0, bytesPerPixel, stride
	switch orientation {
	case 1:
		start, dx, dy = (p.w-1)*stride, -stride, bytesPerPixel
	case 2:
		start, dx, dy = len(pix)-bytesPerPixel, -bytesPerPixel, -stride
	case 3:
		start, dx, dy = (p.h-1)*bytesPerPixel, stride, -bytesPerPixel
	}
	if opts.Extended {
		result.Extended = &FloatRGB{Space: RawRGB, Pix: make([]float32, 3*w*h)}
	}
	c := &result.Conversion
	if tr := c.resolve(ctx, opts, result.Metadata, p.pixels[1] == nil, warnings); tr != nil {
		c.configureHighlights(opts.Highlights, tr)
		err := renderProfile(ctx, tr, p, pix, bytesPerPixel, start, dx, dy, result.Extended, c.Highlights.Applied)
		if err == nil {
			if result.Extended != nil {
				result.Extended.Space = opts.ColorSpace
			}
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		reason := fmt.Sprintf("%s: %v", c.Effective, err)
		if c.FallbackReason != "" {
			reason = c.FallbackReason + ", " + reason
		}
		c.Effective = ProfileStandard
		c.fallback(reason, warnings)
		// Overwrite both outputs from row zero using the original planes.
	}
	c.configureHighlights(opts.Highlights, nil)
	for y := 0; y < p.h; y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest := start + y*dy
		for x := 0; x < p.w; x++ {
			i := y*p.w + x
			l := int(p.pixels[0][i]) * 5573
			var c1, c2 int
			if p.pixels[1] != nil {
				c1 = (int(p.pixels[1][i]) - 156) * 9085
				c2 = (int(p.pixels[2][i]) - 137) * 7461
			}
			if result.Extended != nil || opts.Highlights == HighlightExperimental {
				raw := rawSamples(l, c1, c2)
				if f := result.Extended; f != nil {
					j := 3 * (dest / bytesPerPixel)
					for k, v := range raw {
						f.Pix[j+k] = float32(v)
					}
				}
				if opts.Highlights == HighlightExperimental {
					writeRGB(pix[dest:dest+bytesPerPixel], developHighlights(raw, opts))
					dest += dx
					continue
				}
			}
			r := colorIndex((l + c2) >> 10)
			g := colorIndex((l >> 10) - c1/5278 - c2/2012)
			b := colorIndex((l + c1) >> 10)
			if opts.ColorSpace != RawRGB {
				r, g, b = tableValue(toLinearLight, r), tableValue(toLinearLight, g), tableValue(toLinearLight, b)
				if opts.WhiteBalance == D50 {
					r, g, b = (5930*r-143*g+393*b)>>13, (-176*r+6268*g+131*b)>>13, (76*r-128*g+8256*b)>>13
				}
				r, g, b = colorIndex(r), colorIndex(g), colorIndex(b)
				if opts.ColorSpace == SRGB {
					r, g, b = tableValue(CCIR709tosRGB, r), tableValue(CCIR709tosRGB, g), tableValue(CCIR709tosRGB, b)
				}
			}
			if bytesPerPixel == 8 {
				dst := pix[dest : dest+8]
				copy(dst[0:2], uint16Output[2*r:2*r+2])
				copy(dst[2:4], uint16Output[2*g:2*g+2])
				copy(dst[4:6], uint16Output[2*b:2*b+2])
				dst[6], dst[7] = 255, 255
			} else {
				dst := pix[dest : dest+4]
				dst[0], dst[1], dst[2], dst[3] = uint8Output[r], uint8Output[g], uint8Output[b], 255
			}
			dest += dx
		}
	}
	return nil
}

func renderProfile(ctx context.Context, tr RowTransform, p planes, pix []byte, bpp, start, dx, dy int, extended *FloatRGB, mode HighlightMode) error {
	defer tr.Close()
	row := make([]float32, 3*p.w)
	// Keep reconstructed planes pristine for a full restart even if an
	// external transform uses its input as scratch space.
	input := make([]byte, 3*p.w)
	luma, c1, c2 := input[:p.w:p.w], input[p.w:2*p.w:2*p.w], input[2*p.w:]
	for y := 0; y < p.h; y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		a, b := y*p.w, (y+1)*p.w
		for i := range row {
			row[i] = float32(math.NaN())
		}
		copy(luma, p.pixels[0][a:b])
		copy(c1, p.pixels[1][a:b])
		copy(c2, p.pixels[2][a:b])
		if err := tr.TransformRow(ctx, luma, c1, c2, row); err != nil {
			return fmt.Errorf("row %d: %w", y, err)
		}
		dest := start + y*dy
		for x := 0; x < p.w; x++ {
			rgb := row[3*x : 3*x+3]
			if extended != nil {
				copy(extended.Pix[3*(dest/bpp):], rgb)
			}
			values := [3]float64{float64(rgb[0]), float64(rgb[1]), float64(rgb[2])}
			for _, v := range values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return fmt.Errorf("non-finite sample at (%d,%d)", x, y)
				}
			}
			if mode == HighlightExperimental {
				values = shoulder(values)
			}
			writeRGB(pix[dest:dest+bpp], values)
			dest += dx
		}
	}
	return nil
}

func colorIndex(v int) int {
	return min(max(v, 0), maxColorIndex)
}

func tableValue(table string, i int) int {
	return int(table[2*i])<<8 | int(table[2*i+1])
}
