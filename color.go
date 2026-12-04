// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner (original Go contributions).
// Copyright 2009-2022 Sandy McGuffog and Contributors (inherited portions).
// Adapted RGB conversion from pcdDecode 1.0.17 on 2026-11-28.
// The inherited portions retain their GPL-2.0-or-later grant. See NOTICE.

package pcd

import (
	"context"
	"image"
)

const maxColorIndex = 1388

func convertRGB(ctx context.Context, p planes, orientation int, opts Options) (image.Image, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for i := 1; i < len(p.pixels) && p.pixels[i] != nil; i++ {
		chroma, err := interpolate(ctx, p.pixels[i], nil, p.w/2, p.h/2)
		if err != nil {
			return nil, err
		}
		p.pixels[i] = chroma
	}
	w, h := orientedSize(p.w, p.h, orientation)
	rect := image.Rect(0, 0, w, h)
	var result image.Image
	var pix []byte
	bytesPerPixel := 4
	if opts.BitDepth == Depth16 {
		out := image.NewNRGBA64(rect)
		result, pix = out, out.Pix
		bytesPerPixel = 8
	} else {
		out := image.NewNRGBA(rect)
		result, pix = out, out.Pix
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
	for y := 0; y < p.h; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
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
	return result, nil
}

func colorIndex(v int) int {
	return min(max(v, 0), maxColorIndex)
}

func tableValue(table string, i int) int {
	return int(table[2*i])<<8 | int(table[2*i+1])
}
