// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

// Command pcdmeasure reports full-frame display RGB statistics as JSON.
// It assumes opaque sRGB input and uses stored JPEG/PNG orientation.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	pcd "github.com/archeopternix/go-pcddecode"
)

type report struct {
	File                  string
	Levels                string
	Experimental          bool
	Reference             string          `json:",omitempty"`
	BrightnessCorrelation *float64        `json:",omitempty"`
	HistogramDistance     *float64        `json:",omitempty"`
	Medium, Film          string          `json:",omitempty"`
	Family                pcd.FilmFamily  `json:",omitempty"`
	Recommended           pcd.Profile     `json:",omitempty"`
	Conversion            *pcd.Conversion `json:",omitempty"`
	Width, Height         int
	Depth                 int      `json:",omitempty"`
	Resolution            string   `json:",omitempty"`
	Orientation           *int     `json:",omitempty"`
	RawPeak               *float32 `json:",omitempty"`
	AboveIndexLimit       *int     `json:",omitempty"`
	PixelSHA256           string   `json:",omitempty"`
	Warnings              []string `json:",omitempty"`
	P01, P99              int
	MeanBrightness        float64
	MeanRGB               [3]float64
	RedBlueRatio          *float64
	AnyBlack, AnyWhite    int
	Histogram             []int `json:",omitempty"`
}

func main() {
	base := flag.Bool("base", false, "limit PCD resolution to Base")
	resolution := flag.String("resolution", "auto", "PCD level (auto, base/16, base/4, base, 4base, 16base, 64base)")
	extended := flag.Bool("extended", false, "measure raw peak and pixels above index 1388")
	profile := flag.String("profile", "", "inspect selection and fallback without an ICC provider (auto or profile name)")
	ref := flag.String("reference", "", "compare against an opaque sRGB JPEG or PNG of the same dimensions")
	depth := flag.Int("depth", 16, "PCD output bits per channel (8 or 16)")
	highlights := flag.Bool("highlights", false, "use experimental PCD highlight compression")
	hist := flag.Bool("histogram", false, "include 256 brightness bins")
	levels := flag.String("levels", "none", "simulate restoration levels on all inputs (none, full, or limited)")
	flag.Parse()
	if flag.NArg() == 0 || (*depth != 8 && *depth != 16) || (*levels != "none" && *levels != "full" && *levels != "limited") {
		flag.Usage()
		os.Exit(2)
	}
	opts := pcd.Options{BitDepth: pcd.BitDepth(*depth), Extended: *extended}
	for opts.Resolution <= pcd.SixtyFourBase && !strings.EqualFold(*resolution, opts.Resolution.String()) {
		opts.Resolution++
	}
	if opts.Resolution > pcd.SixtyFourBase || (*base && opts.Resolution != pcd.Auto && opts.Resolution != pcd.Base) {
		log.Fatal("invalid or conflicting PCD resolution")
	}
	opts.SourceProfile = pcd.Profile(*profile)
	if *base {
		opts.Resolution = pcd.Base
	}
	if *highlights {
		opts.Highlights = pcd.HighlightExperimental
	}
	enc := json.NewEncoder(os.Stdout)
	var reference image.Image
	if *ref != "" {
		f, err := os.Open(*ref)
		if err != nil {
			log.Fatal(err)
		}
		reference, _, err = image.Decode(f)
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
	}
	for _, path := range flag.Args() {
		r := report{File: filepath.Base(path), Levels: *levels, Experimental: *highlights && strings.EqualFold(filepath.Ext(path), ".pcd")}
		img, err := r.load(path, opts)
		if err != nil {
			log.Fatal(err)
		}
		if reference != nil {
			r.Reference = filepath.Base(*ref)
		}
		r.measure(img, reference, *levels, *hist)
		if err := enc.Encode(r); err != nil {
			log.Fatal(err)
		}
	}
}

func (r *report) load(path string, opts pcd.Options) (image.Image, error) {
	if strings.EqualFold(filepath.Ext(path), ".pcd") {
		d, err := pcd.DecodeFile(context.Background(), path, opts)
		if err != nil {
			return nil, err
		}
		r.Depth, r.Resolution, r.Warnings = int(d.BitDepth), d.Resolution.String(), d.Warnings
		r.Orientation = &d.Metadata.Orientation
		if f := d.Extended; f != nil && f.Space == pcd.RawRGB {
			peak, above := float32(0), 0
			for i := 0; i < len(f.Pix); i += 3 {
				v := max(f.Pix[i], f.Pix[i+1], f.Pix[i+2])
				peak = max(peak, v)
				if v > 1388 {
					above++
				}
			}
			r.RawPeak, r.AboveIndexLimit = &peak, &above
		}
		r.Medium, r.Film = d.Metadata.Medium, d.Metadata.Film
		r.Family, r.Recommended, r.Conversion = d.Metadata.FilmFamily, d.Metadata.RecommendedProfile, &d.Conversion
		var pix []byte
		switch v := d.Image.(type) {
		case *image.NRGBA:
			pix = v.Pix
		case *image.NRGBA64:
			pix = v.Pix
		default:
			return nil, fmt.Errorf("unexpected decoder image %T", v)
		}
		r.PixelSHA256 = fmt.Sprintf("%x", sha256.Sum256(pix))
		return d.Image, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func (r *report) measure(img, reference image.Image, levels string, includeHistogram bool) {
	b := img.Bounds()
	if reference != nil && b != reference.Bounds() {
		log.Fatal("reference and source bounds differ")
	}
	var refBins [256]int
	var sumY, sumYY, sumXX, sumXY float64
	r.Width, r.Height = b.Dx(), b.Dy()
	bins := make([]int, 256)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			red, green, blue, a := img.At(x, y).RGBA()
			if a != 65535 {
				log.Fatal("only opaque images are supported")
			}
			rgb := [3]float64{float64(red) / 257, float64(green) / 257, float64(blue) / 257}
			for i, v := range rgb {
				switch levels {
				case "full":
					rgb[i] = min(255, max(0, (v-11)*255/148))
				case "limited":
					rgb[i] = min(255, max(0, 1+(v-11)*206/148))
				}
				r.MeanRGB[i] += rgb[i]
			}
			if min(rgb[0], rgb[1], rgb[2]) == 0 {
				r.AnyBlack++
			}
			if max(rgb[0], rgb[1], rgb[2]) == 255 {
				r.AnyWhite++
			}
			brightness := 0.299*rgb[0] + 0.587*rgb[1] + 0.114*rgb[2]
			bins[int(math.Round(brightness))]++
			r.MeanBrightness += brightness
			if reference != nil {
				rr, gg, bb, aa := reference.At(x, y).RGBA()
				if aa != 65535 {
					log.Fatal("only opaque references are supported")
				}
				v := 0.299*(float64(rr)/257) + 0.587*(float64(gg)/257) + 0.114*(float64(bb)/257)
				refBins[int(math.Round(v))]++
				sumY += v
				sumYY += v * v
				sumXX += brightness * brightness
				sumXY += brightness * v
			}
		}
	}
	n := float64(r.Width) * float64(r.Height)
	if reference != nil {
		sumX := r.MeanBrightness
		den := math.Sqrt(max(0, n*sumXX-sumX*sumX) * max(0, n*sumYY-sumY*sumY))
		if den > 0 {
			corr := (n*sumXY - sumX*sumY) / den
			r.BrightnessCorrelation = &corr
		}
		var distance float64
		for i, count := range bins {
			distance += math.Abs(float64(count - refBins[i]))
		}
		distance /= 2 * n
		r.HistogramDistance = &distance
	}
	r.MeanBrightness /= n
	for i := range r.MeanRGB {
		r.MeanRGB[i] /= n
	}
	if r.MeanRGB[2] != 0 {
		ratio := r.MeanRGB[0] / r.MeanRGB[2]
		r.RedBlueRatio = &ratio
	}
	percentile := func(q float64) int {
		rank := int(math.Ceil(n * q))
		for i, count := range bins {
			rank -= count
			if rank <= 0 {
				return i
			}
		}
		return 255
	}
	r.P01, r.P99 = percentile(.01), percentile(.99)
	if includeHistogram {
		r.Histogram = bins
	}
}
