// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Andreas Eisner.

// Package pcd decodes Kodak Photo CD Image Paks and Pro Photo CD 64Base
// extensions into Go images and typed metadata.
//
// # Decoding an image
//
// [DecodeFile] opens a Photo CD image by path and looks for companion files
// when the resolution is [Auto] or [SixtyFourBase]. [Decode] accepts a
// [Source] containing an [io.ReaderAt] and an optional [io/fs.FS] rooted at
// the directory containing INFO.IC. Decode leaves caller-owned inputs open.
// Both functions close the files they open and check the context during
// decoding. A read already blocked in the supplied reader or filesystem can
// delay cancellation.
//
// The zero value of [Options] selects the highest available native level,
// 16-bit [SRGB] with [D65] white balance, and recovery with warnings. The
// native levels are Base/16, Base/4, Base, 4Base, 16Base, and 64Base. A
// requested [Resolution] sets an upper limit. With [Options.Strict], an
// explicitly requested unavailable level or corruption in a level being
// decoded returns an error. In recovery mode, an incomplete level falls
// back to the highest complete lower level. An invalid Huffman sequence can
// be replaced with zero residuals if the decoder can resynchronize and confirm
// coverage for the level. These recoveries are recorded in [Result.Warnings].
//
// [Result.Image] is an [image.NRGBA] at 8 bits or an [image.NRGBA64] at 16
// bits, with opaque alpha and the stored orientation applied. Its bounds and
// [Result.Resolution] describe the actual decoded image. Overview packs and
// Image Paks with interleaved audio return [ErrUnsupported]. Callers handle
// image encoding and output profiles.
//
// # Color and metadata
//
// [LinearRGB] contains linear CCIR 709 samples. [RawRGB] contains RGB samples
// derived from PhotoYCC before linearization. Both are sample containers. [D50]
// applies the reference adaptation to [SRGB] and [LinearRGB]. Callers should
// identify that output as D50. The combination of D50 and RawRGB is invalid.
//
// [Options.SourceProfile] defaults to the built-in renderer. [ProfileAuto]
// uses the source metadata to suggest a profile to [TransformProvider].
// The provider checks compatibility and returns a per-image [RowTransform].
// RawRGB cannot be combined with a source profile. [Result.Conversion]
// identifies the effective renderer after any fallback. A failed row
// restarts standard rendering for the entire image.
//
// [Options.Extended] retains an oriented [FloatRGB] buffer before optional
// decoder highlight processing. Check its Space after fallback. Standard
// rendering retains raw index units. Profile rendering retains the provider's
// output. [HighlightExperimental] affects the integer image only and requires
// explicit opt-in from a profile via [ProfileReporter].
// Black-and-white media are detected from the image header. [Options.Monochrome]
// also lets callers force grayscale processing.
//
// [ReadMetadata] and [DecodeConfig] read the main image header without decoding
// pixels or opening companion files. DecodeConfig reports the oriented
// dimensions of the advertised internal level and [image/color.NRGBA64Model].
// [Metadata] preserves the original orientation code and includes scanner,
// media, film, and SBA information. Present timestamps are UTC. Unknown text
// is empty and unspecified timestamps are zero. The film term number is
// preserved when present in a valid SBA block. Product and generation codes
// are zero for unknown films. A known film can have a generation code of -1
// when its generation is unspecified.
//
// # 64Base companions
//
// For an image in IMAGES, [DecodeFile] looks in the sibling IPE directory at
// IPE/<image-stem>/64BASE/INFO.IC. Case-insensitive matches are supported,
// with exact matches preferred and ambiguous matches rejected. Discovery uses
// a confined filesystem root and rejects symlink entries where exposed by the
// filesystem. With [Decode], the supplied filesystem controls path and file
// type resolution. The IPE flag in the main image header is advisory.
// When decoding falls back because there is no companion, it warns if the
// header advertises IPE or the caller requested [SixtyFourBase].
//
// A 64Base result requires a complete 16Base image and complete coverage in
// each active IPE layer. A color image with a single IPE layer uses chroma
// predicted from 16Base. For cropped extensions, samples outside the declared
// residual area also use prediction from 16Base.
//
// # Image reconstruction
//
// The three lowest native levels store interleaved luma and half-resolution
// chroma. Enhancement levels use Huffman-coded signed residuals. The decoder
// reads compressed regions incrementally and checks residual coverage before
// using a level. It predicts samples from the preceding level with Kodak
// bilinear interpolation, then adds the residuals with saturation. The 4Base
// enhancement stores luma residuals. Higher levels can also supply chroma
// residuals. Final conversion expands chroma and applies the PhotoYCC RGB
// conversion, the selected transfer tables, and the stored orientation.
package pcd
