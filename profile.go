// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import (
	"context"
	"fmt"
	"strings"
)

// FilmFamily describes the source medium or processing family, not a stock ID.
type FilmFamily string

const (
	FilmUnknown    FilmFamily = ""
	FilmNegative   FilmFamily = "color negative"
	FilmE6         FilmFamily = "E-6"
	FilmK14        FilmFamily = "K-14"
	FilmMonochrome FilmFamily = "monochrome"
)

// Profile identifies a source profile. Custom names are allowed for overrides.
type Profile string

const (
	ProfileStandard       Profile = "standard"
	ProfileAuto           Profile = "auto"
	ProfileNegative       Profile = "pcdcnycc"
	ProfileE6             Profile = "pcd4050e"
	ProfileE6Alternative  Profile = "pcdekycc"
	ProfileK14            Profile = "pcd4050k"
	ProfileK14Alternative Profile = "pcdkoycc"
)

func (p Profile) enabled() bool { return p != "" && p != ProfileStandard }

func classifyFilm(m Metadata) (FilmFamily, Profile) {
	// Product and generation come from the SBA film term lookup. Require
	// an explicit process label too (e.g. term 517 has an ambiguous name).
	switch m.Medium {
	case "black and white negative", "black and white reversal", "black and white hard copy":
		return FilmMonochrome, ProfileStandard
	case "color negative":
		switch m.ProductCode {
		case 52, 116, 67, 130:
			return FilmUnknown, ProfileStandard
		}
		return FilmNegative, ProfileNegative
	case "color reversal":
		switch {
		case m.ProductCode == 52 && (strings.Contains(m.Film, " E6") || strings.Contains(m.Film, " E-6")):
			return FilmE6, ProfileE6
		case m.ProductCode == 116 && strings.Contains(m.Film, " K14"):
			return FilmK14, ProfileK14
		}
	}
	return FilmUnknown, ProfileStandard
}

// Conversion records the request, first candidate and actual rendering path.
// Selected is standard when automatic selection finds no candidate.
type Conversion struct {
	Requested, Selected, Effective Profile
	FallbackReason                 string
	ProfileIdentity                string // Provider-supplied version or digest of the effective profile
	Highlights                     HighlightReport
}

// TransformProvider supplies per-image transforms. Open must verify scanner,
// PhotoYCC encoding and output compatibility. Return an error if unavailable.
// On success the decoder calls Close once, including on cancellation.
type TransformProvider struct {
	Open func(context.Context, Profile, Metadata, ColorSpace, WhiteBalance) (RowTransform, error)
}

// RowTransform converts consecutive full-width source rows before orientation.
// Y, C1 and C2 are read-only 0..255 codes with offsets 0, 156 and 137.
// Fill dst with interleaved finite float32 RGB in the requested space and
// white point, black 0 and reference white 1. Extended values are allowed.
// All slices are borrowed only for this call. Close releases resources.
type RowTransform interface {
	TransformRow(ctx context.Context, y, c1, c2 []byte, dst []float32) error
	Close()
}

func (c *Conversion) fallback(reason string, warnings *warningList) {
	c.FallbackReason = reason
	warnings.add("pcd: " + reason + " (using " + string(c.Effective) + ")")
}

func (c *Conversion) resolve(ctx context.Context, opts Options, m Metadata, mono bool, warnings *warningList) RowTransform {
	*c = Conversion{Requested: opts.SourceProfile, Selected: ProfileStandard, Effective: ProfileStandard}
	if !opts.SourceProfile.enabled() {
		return nil
	}
	c.Selected = opts.SourceProfile
	if c.Selected == ProfileAuto {
		c.Selected = m.RecommendedProfile
		if mono {
			c.Selected = ProfileStandard
			return nil
		}
		if c.Selected == ProfileStandard {
			c.fallback("no reliable film profile", warnings)
			return nil
		}
	}
	if mono {
		c.fallback("source profiles disabled for monochrome", warnings)
		return nil
	}
	if opts.Transforms == nil || opts.Transforms.Open == nil {
		c.fallback(fmt.Sprintf("no transform provider for %s", c.Selected), warnings)
		return nil
	}
	candidates := []Profile{c.Selected}
	if opts.SourceProfile == ProfileAuto {
		switch c.Selected {
		case ProfileE6:
			candidates = append(candidates, ProfileE6Alternative)
		case ProfileK14:
			candidates = append(candidates, ProfileK14Alternative)
		}
	}
	var failures []string
	for _, profile := range candidates {
		if ctx.Err() != nil {
			return nil
		}
		tr, err := opts.Transforms.Open(ctx, profile, m, opts.ColorSpace, opts.WhiteBalance)
		if err == nil && tr != nil {
			c.Effective = profile
			if len(failures) > 0 {
				c.fallback(strings.Join(failures, ", "), warnings)
			}
			return tr
		}
		if err == nil {
			err = fmt.Errorf("no transform returned")
		}
		failures = append(failures, fmt.Sprintf("%s: %v", profile, err))
	}
	c.fallback(strings.Join(failures, ", "), warnings)
	return nil
}
