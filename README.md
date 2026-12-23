# go-pcddecode

A dependency-free Go 1.27 library for reading Kodak Photo CD Image Paks and
Pro Photo CD 64Base extensions. It returns standard Go images and typed
metadata. The decoder runs synchronously, supports context cancellation, and
builds with `CGO_ENABLED=0`.

## Decode an image

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/archeopternix/go-pcddecode"
)

func main() {
	result, err := pcd.DecodeFile(context.Background(), "PHOTO_CD/IMAGES/IMG0001.PCD", pcd.Options{
		Resolution: pcd.SixteenBase,
		BitDepth:   pcd.Depth8,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Resolution, result.Image.Bounds())
}
```

- `DecodeFile(ctx, path, opts)` opens the Image Pak and looks for Pro Photo CD
  companion files when the resolution is `Auto` or `SixtyFourBase`.
- `Decode(ctx, source, opts)` accepts an `io.ReaderAt` in `Source.Image` and an
  optional `fs.FS` in `Source.IPE` rooted at the directory containing `INFO.IC`.
  The caller retains ownership of both inputs.

Zero options select the highest available native level, 16-bit sRGB D65,
and recovery with warnings. The result reports the actual decoded resolution
and includes the oriented image. If no 64Base companion is found, the result
warns when the header advertises IPE or 64Base was explicitly requested.

## Optional source profiles

`ReadMetadata` and decoding report `FilmFamily` and `RecommendedProfile`.
Colour negatives use the medium code unless the film term conflicts.
Colour reversal requires an explicit E-6 or K-14 term and matching product
code in the SBA lookup. These identify processing families, not exact stocks.
Generic slides and ambiguous term 517 remain unknown. Monochrome scans
and forced grayscale always use the built-in conversion.

To enable automatic selection with a caller-supplied ICC engine, pass
`provider` of type `*pcd.TransformProvider`.

```go
opts := pcd.Options{
    SourceProfile: pcd.ProfileAuto,
    Transforms:    provider,
    ColorSpace:    pcd.LinearRGB,
    Extended:      true,
}
```

| Family | First choice | Alternative if opening fails |
| --- | --- | --- |
| Colour negative | pcdcnycc | Standard |
| E-6 | pcd4050e | pcdekycc |
| K-14 | pcd4050k | pcdkoycc |

Use a specific profile name to bypass automatic selection, or
`pcd.ProfileStandard` (also the zero-value behaviour) to bypass the provider.
Source profiles require sRGB or linear RGB output. The provider verifies
scanner and encoding compatibility in `Open` and supplies all profile files.
The decoder includes no ICC engine or profiles.

The transform receives borrowed, full-width Y, C1 and C2 byte slices after
chroma interpolation, in source row order. Codes span 0–255 with neutral
chroma at 156 and 137. Fill every RGB triple in the requested output space
and white point, including any white adaptation. The decoder applies
orientation and rounds to 8 or 16 bits after clipping to [0, 1].
It skips the built-in RGB conversion for these pixels.

Inspect `Result.Conversion` for the requested, selected and effective profiles
and any fallback reason. If opening fails for all candidates, a row fails,
or a sample is non-finite, the entire image uses standard conversion.
Fallback produces a warning. Context cancellation aborts decoding.

## Extended RGB

`Extended: true` retains a second buffer in `Result.Extended.Pix` with three
float32 values per oriented pixel (12 bytes per pixel, 288 MiB at 64Base).
Check `Result.Extended.Space` before interpreting it, especially after fallback.

- With a successful profile transform, the buffer preserves its RGB values
  before clipping or quantization, including negatives and values above
  reference white (1). Choose `LinearRGB` for linear working values.
- With standard conversion, the buffer always holds `RawRGB` in reference
  index units before integer rounding, clipping to 0–1388, linearization
  or white adaptation. It uses fractional division in the PhotoYCC matrix.
  The index limit is not a calibrated reference white.

The [reference tables](docs/PCD%20format%20description/11-photoycc-color.md)
describe pcdDecode's rendering. [Kodak PCD 042](https://scarse.sourceforge.net/docs/kodak/pcd-042.pdf#page=5)
provides example monitor mapping points. A complete Kodak LUT remains
unverified. A provider that clips highlights cannot recover them by enabling
extended output.

## Highlight rendering and RawStudio integration

Set `Options.Highlights = pcd.HighlightExperimental` to compress bright
peaks before integer output. The default retains the reference conversion.
The experimental renderer uses fractional table coordinates throughout,
so even shadows can differ slightly. It leaves `Result.Extended` untouched.

For standard conversion the curve acts on raw RGB divided by 1388, before
table lookup. A profile transform can implement `pcd.ProfileReporter` and
return `pcd.ProfileInfo{Identity: versionOrDigest, Uncompressed: true}`
to allow the curve in its output space. Otherwise the decoder skips the
curve to avoid double compression. Prefer linear RGB for linear processing.
If conversion falls back, the report and both buffers describe the final
standard render.

Use the same options and provider for preview and export. Save the requested
`SourceProfile`, `Highlights` and output settings with the project. The
runtime provider is omitted from JSON and must be reattached on load.
Missing settings keep older projects on the original path. Save
`Result.Conversion.ProfileIdentity` alongside the effective profile to
detect version changes. Show `Metadata.FilmFamily`, `Conversion` (including
`Highlights.SkippedReason`) and `Warnings` in Image Info. Apply editable
levels in the host after conversion. The decoder does not bake in a preset.

## Measuring a rendering

```sh
go run ./cmd/pcdmeasure -base -reference IMG0001.jpg IMG0001.PCD
go run ./cmd/pcdmeasure -base -highlights -levels limited -reference IMG0001.jpg IMG0001.PCD
```

The command emits one JSON record per input. Use `-histogram` for all bins,
`-depth 8` for 8-bit PCD output, and `-levels full` for the full stretch.
Use `-resolution 4base` or another native level to cap decoding and check
the reported resolution for fallback. The `-base` shortcut selects Base.
Use `-extended` to report the peak raw index and number of pixels with
any raw channel above 1388 before rendering. These differ from display
endpoint counts and do not measure scene reflectance.
The pixel digest covers the oriented PCD output before simulated levels.
JPEG and PNG inputs must already be opaque sRGB in the correct orientation.
See [colour measurements and limitations](docs/colour-validation.md).

## Metadata APIs

- `ReadMetadata(reader)` returns typed header metadata, including the original
  orientation code, scanner and film information, and the advertised internal
  resolution. It preserves the film term number from a valid SBA block even
  when the film is unknown.
- `DecodeConfig(reader)` returns the oriented dimensions of the advertised
  internal level and the default `color.NRGBA64Model`.

Both functions read only the main image header. For the complete API and
decoding behavior, run `go doc .` from this repository. Format tables and
recorded compatibility results are available in the format reference.
[Package documentation](doc.go) ·
[Photo CD format reference](docs/pcd_decode_go_concept_v1.1.md)

## License

Andreas Eisner wrote the Go implementation. The decoder as a whole is
distributed under GPL-2.0-only. Inherited code and lookup tables retain
their original GPL-2.0-or-later grant. See
[LICENSE](LICENSE) for the license text and [NOTICE](NOTICE) for attribution.

For any binary release, include `LICENSE` and `NOTICE` and provide the complete
corresponding source for that exact build, including any scripts used to
compile or install it. For downloadable binaries, make the corresponding
source available alongside them.
