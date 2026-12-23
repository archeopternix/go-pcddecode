// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import "encoding/binary"

// HighlightMode controls additional mapping for the integer image.
type HighlightMode uint8

const (
	HighlightDefault      HighlightMode = iota
	HighlightExperimental               // Peak-based shoulder in raw index or transform output space
)

// ProfileInfo is optional metadata supplied by a RowTransform implementing
// ProfileReporter. Set Uncompressed only if the output retains highlights
// and is safe to map. Unknown transforms are left alone.
type ProfileInfo struct {
	Identity     string
	Uncompressed bool
}

// ProfileReporter lets a RowTransform identify its profile and opt into
// additional highlight processing. ProfileInfo is called once before row zero.
type ProfileReporter interface {
	ProfileInfo() ProfileInfo
}

// HighlightReport describes additional decoder processing. A transform may
// perform its own mapping independently of the requested decoder mode.
type HighlightReport struct {
	Requested     HighlightMode
	Applied       HighlightMode
	SkippedReason string
}

func (c *Conversion) configureHighlights(mode HighlightMode, tr RowTransform) {
	c.Highlights = HighlightReport{Requested: mode}
	c.ProfileIdentity = ""
	if tr != nil {
		var info ProfileInfo
		if reporter, ok := tr.(ProfileReporter); ok {
			info = reporter.ProfileInfo()
			c.ProfileIdentity = info.Identity
		}
		if mode != HighlightDefault && !info.Uncompressed {
			c.Highlights.SkippedReason = "profile handles highlights or its highlight behavior is unknown"
			return
		}
	}
	c.Highlights.Applied = mode
}

// shoulder uses a common gain so that RGB ratios survive compression.
// The normalized peak joins the identity at 0.8 with unit slope and
// approaches 1 asymptotically. This is an experimental rendering choice.
func shoulder(rgb [3]float64) [3]float64 {
	const knee = 0.8
	peak := max(rgb[0], rgb[1], rgb[2])
	if peak <= knee {
		return rgb
	}
	excess := peak - knee
	gain := (knee + (1-knee)*excess/(excess+(1-knee))) / peak
	for i := range rgb {
		rgb[i] *= gain
	}
	return rgb
}

// interpolateIndex linearly interpolates the reference samples in index
// units. Only the opt-in renderer uses fractional table coordinates.
func interpolateIndex(table string, x float64) float64 {
	x = min(max(x, 0), maxColorIndex)
	lo := int(x)
	a := float64(tableValue(table, lo))
	b := float64(tableValue(table, min(lo+1, maxColorIndex)))
	return a + (b-a)*(x-float64(lo))
}

func rawSamples(l, u, v int) [3]float64 {
	return [3]float64{float64(l+v) / 1024, float64(l)/1024 - float64(u)/5278 - float64(v)/2012, float64(l+u) / 1024}
}

func developHighlights(raw [3]float64, opts Options) [3]float64 {
	for i := range raw {
		raw[i] /= maxColorIndex
	}
	rgb := shoulder(raw)
	if opts.ColorSpace == RawRGB {
		return rgb
	}
	for i := range rgb {
		rgb[i] = interpolateIndex(toLinearLight, rgb[i]*maxColorIndex)
	}
	if opts.WhiteBalance == D50 {
		r, g, b := rgb[0], rgb[1], rgb[2]
		rgb = [3]float64{(5930*r - 143*g + 393*b) / 8192, (-176*r + 6268*g + 131*b) / 8192, (76*r - 128*g + 8256*b) / 8192}
	}
	for i := range rgb {
		if opts.ColorSpace == SRGB {
			rgb[i] = interpolateIndex(CCIR709tosRGB, rgb[i])
		}
		rgb[i] /= maxColorIndex
	}
	return rgb
}

func writeRGB(dst []byte, rgb [3]float64) {
	if len(dst) == 4 {
		for i, v := range rgb {
			dst[i] = byte(min(max(v, 0), 1)*255 + 0.5)
		}
		dst[3] = 255
		return
	}
	for i, v := range rgb {
		binary.BigEndian.PutUint16(dst[i*2:], uint16(min(max(v, 0), 1)*65535+0.5))
	}
	dst[6], dst[7] = 255, 255
}
