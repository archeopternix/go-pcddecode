// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

package pcd

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"os"
	"time"
)

// Resolution identifies a native Photo CD image level.
type Resolution uint8

const (
	Auto          Resolution = iota
	Base16                   // Base/16, 192 × 128
	Base4                    // Base/4, 384 × 256
	Base                     // Base, 768 × 512
	FourBase                 // 4Base, 1536 × 1024
	SixteenBase              // 16Base, 3072 × 2048
	SixtyFourBase            // 64Base, 6144 × 4096
)

func (r Resolution) String() string {
	names := [...]string{"Auto", "Base/16", "Base/4", "Base", "4Base", "16Base", "64Base"}
	if r >= Resolution(len(names)) {
		return fmt.Sprintf("Resolution(%d)", uint8(r))
	}
	return names[r]
}

// ColorSpace selects the RGB conversion.
type ColorSpace uint8

const (
	SRGB      ColorSpace = iota
	LinearRGB            // Linear CCIR709 samples
	RawRGB               // PhotoYCC-derived RGB before linearization
)

// BitDepth selects the number of bits per RGB sample.
type BitDepth uint8

const (
	DepthDefault BitDepth = 0
	Depth8       BitDepth = 8
	Depth16      BitDepth = 16
)

// WhiteBalance selects the reference white for processed RGB.
type WhiteBalance uint8

const (
	D65 WhiteBalance = iota
	D50
)

// Options controls decoding. The zero value selects automatic resolution,
// 16-bit sRGB D65, and recovery with warnings.
type Options struct {
	Resolution    Resolution // Maximum native resolution
	ColorSpace    ColorSpace
	BitDepth      BitDepth
	WhiteBalance  WhiteBalance
	Monochrome    bool               // Force grayscale in addition to automatic detection
	Strict        bool               // Require complete data and any explicitly requested level
	SourceProfile Profile            // Empty or ProfileStandard uses the built-in conversion
	Transforms    *TransformProvider `json:"-"` // Runtime only, reattach after loading options
	Highlights    HighlightMode      // Zero preserves the original rendering
	Extended      bool               // Also retain oriented floating-point RGB in Result.Extended
}

// Source provides the main image and, optionally, its 64Base extension.
type Source struct {
	Image io.ReaderAt
	IPE   fs.FS // Rooted at the directory containing INFO.IC
}

// Metadata describes the main image header. Unknown text is empty and
// unspecified dates are zero. A valid SBA block supplies FilmTermNumber even
// if the film is unknown. Unknown films have zero ProductCode and GenerationCode.
// A known film with an unspecified generation has GenerationCode -1.
type Metadata struct {
	SpecificationVersion string
	AuthoringVersion     string
	ScanTime             time.Time
	ModificationTime     time.Time
	Medium               string
	ProductIdentity      string
	Film                 string
	FilmFamily           FilmFamily
	RecommendedProfile   Profile
	FilmTermNumber       int
	ProductCode          int
	GenerationCode       int
	ScannerVendor        string
	ScannerProduct       string
	ScannerSerial        string
	ScannerFirmware      string
	ScannerFirmwareDate  string
	ScannerPixelSize     float64 // Micrometers
	WorkstationVendor    string
	PhotoFinisher        string
	SBASignature         string
	SBARevision          string
	SBACommand           string
	CopyrightStatus      uint8
	CopyrightFile        string
	CompressionClass     int
	IPEAdvertised        bool // Advisory flag from the Image Pak header
	Orientation          int  // Original code 0 through 3, counterclockwise
	Width                int  // Oriented width of the advertised internal level
	Height               int
	MaxResolution        Resolution // Advertised internal level
}

// Result contains the oriented image, decoded resolution and source metadata.
// Image is an *image.NRGBA or *image.NRGBA64 with opaque alpha.
type Result struct {
	Image        image.Image
	Metadata     Metadata
	Resolution   Resolution
	ColorSpace   ColorSpace
	BitDepth     BitDepth
	WhiteBalance WhiteBalance
	Warnings     []string
	Conversion   Conversion
	Extended     *FloatRGB
}

var (
	// ErrInvalidFormat identifies an invalid or unreadable Image Pak header.
	ErrInvalidFormat = errors.New("invalid Photo CD format")
	// ErrUnsupported identifies a recognized feature outside the decoder's scope.
	ErrUnsupported = errors.New("unsupported Photo CD feature")
	// ErrCorrupt identifies invalid or incomplete image data.
	ErrCorrupt = errors.New("corrupt Photo CD data")
	// ErrUnavailableResolution identifies an unavailable explicitly requested level.
	ErrUnavailableResolution = errors.New("Photo CD resolution unavailable")
)

// Decode reads one image synchronously. It leaves caller-owned sources open.
func Decode(ctx context.Context, source Source, opts Options) (*Result, error) {
	return decode(ctx, source, opts, "")
}

// DecodeFile opens an Image Pak and discovers its single 64Base companion
// directory when appropriate. It closes the files it opens.
func DecodeFile(ctx context.Context, path string, opts Options) (*Result, error) {
	if ctx == nil {
		return nil, errors.New("pcd: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("pcd: open image: %w", err)
	}
	defer file.Close()

	return decode(ctx, Source{Image: file}, opts, path)
}

// ReadMetadata reads the header without inspecting image pixels or IPE files.
func ReadMetadata(r io.ReaderAt) (Metadata, error) {
	h, err := readHeader(r, nil)
	return h.metadata, err
}

// DecodeConfig returns the oriented dimensions advertised by the image
// header and the default color model. Decode may return a different size.
func DecodeConfig(r io.ReaderAt) (image.Config, error) {
	m, err := ReadMetadata(r)
	if err != nil {
		return image.Config{}, err
	}
	return image.Config{ColorModel: color.NRGBA64Model, Width: m.Width, Height: m.Height}, nil
}

func decode(ctx context.Context, source Source, opts Options, imagePath string) (*Result, error) {
	if ctx == nil {
		return nil, errors.New("pcd: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Highlights > HighlightExperimental || opts.Resolution > SixtyFourBase || opts.ColorSpace > RawRGB || opts.WhiteBalance > D50 ||
		(opts.BitDepth != DepthDefault && opts.BitDepth != Depth8 && opts.BitDepth != Depth16) ||
		(opts.ColorSpace == RawRGB && (opts.WhiteBalance == D50 || opts.SourceProfile.enabled())) {
		return nil, fmt.Errorf("pcd: invalid options: %+v", opts)
	}
	if opts.BitDepth == DepthDefault {
		opts.BitDepth = Depth16
	}

	var warnings warningList
	h, err := readHeader(source.Image, &warnings)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	target := opts.Resolution
	if target == Auto {
		target = SixtyFourBase
	}

	level := min(target, Base)
	var samples planes
	for {
		samples, err = readBase(ctx, source.Image, level, h.monochrome || opts.Monochrome)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if opts.Strict || level == Base16 {
			return nil, err
		}
		warnings.add(fmt.Sprintf("%v (falling back to %s)", err, level-1))
		level--
	}

	for level >= Base && level < min(target, h.metadata.MaxResolution) {
		next := level + 1
		var residuals planes
		residuals, err = readEnhancement(ctx, source.Image, h, next, opts.Strict, &warnings)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			if opts.Strict {
				return nil, err
			}
			warnings.add(fmt.Sprintf("%v (falling back to %s)", err, level))
			break
		}
		samples, err = reconstruct(ctx, samples, residuals)
		if err != nil {
			return nil, err
		}
		level = next
	}

	if target == SixtyFourBase {
		ipe := source.IPE
		err = nil
		if imagePath != "" {
			root, discoveryErr := discoverIPE(ctx, imagePath)
			err = discoveryErr
			if root != nil {
				defer root.Close()
				ipe = root.FS()
			}
		}
		if err == nil && ipe != nil {
			if level < SixteenBase {
				err = fmt.Errorf("pcd: 64Base IPE: %w: requires a complete 16Base level", ErrUnavailableResolution)
			} else {
				var residuals planes
				residuals, err = readIPE(ctx, ipe, h.monochrome || opts.Monochrome, opts.Strict, &warnings)
				if err == nil {
					samples, err = reconstruct(ctx, samples, residuals)
					if err != nil {
						return nil, err
					}
					level = SixtyFourBase
				}
			}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			if opts.Strict {
				return nil, err
			}
			warnings.add(fmt.Sprintf("%v (falling back to %s)", err, level))
		} else if ipe == nil && (opts.Resolution == SixtyFourBase || h.metadata.IPEAdvertised) {
			warnings.add(fmt.Sprintf("pcd: 64Base IPE companion missing (falling back to %s)", level))
		}
	}

	if opts.Strict && opts.Resolution != Auto && level < target {
		return nil, fmt.Errorf("pcd: %w: requested %s, available %s", ErrUnavailableResolution, target, level)
	}
	result := &Result{
		Metadata: h.metadata, Resolution: level,
		ColorSpace: opts.ColorSpace, BitDepth: opts.BitDepth, WhiteBalance: opts.WhiteBalance,
	}
	err = convertRGB(ctx, samples, opts, result, &warnings)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result.Warnings = warnings.finish()
	return result, nil
}

func dimensions(level Resolution) (int, int) {
	return 192 << (level - Base16), 128 << (level - Base16)
}

func orientedSize(w, h, orientation int) (int, int) {
	if orientation&1 != 0 {
		return h, w
	}
	return w, h
}

type warningList struct {
	messages []string
	omitted  int
}

func (w *warningList) add(message string) {
	if w == nil {
		return
	}
	if len(w.messages) < 100 {
		w.messages = append(w.messages, message)
	} else {
		w.omitted++
	}
}

func (w *warningList) finish() []string {
	if w.omitted != 0 {
		return append(w.messages, fmt.Sprintf("pcd: %d additional warnings omitted", w.omitted))
	}
	return w.messages
}
