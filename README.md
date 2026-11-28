# pcd_decode_go

A dependency-free Go 1.27 library for reading Kodak Photo CD Image Paks. It
returns standard Go images and typed metadata. The decoder runs synchronously,
supports context cancellation, and builds with `CGO_ENABLED=0`.

## Decode an image

```go
import (
    "context"

    "github.com/archeopternix/pcd_decode_go"
)

ctx := context.Background()
result, err := pcd.DecodeFile(ctx, "PHOTO_CD/IMAGES/IMG0001.PCD", pcd.Options{
    Resolution: pcd.SixteenBase,
    BitDepth:   pcd.Depth8,
})
```

On success, use `result.Image.Bounds()` and `result.Resolution` for the decoded
geometry and level. The image is an `*image.NRGBA` at 8 bits or an
`*image.NRGBA64` at 16 bits, with opaque alpha and the stored orientation
already applied.

Zero options select the highest available level, 16-bit sRGB, D65, and recovery
with warnings. The native levels are Base/16, Base/4, Base, 4Base, 16Base, and
Pro Photo CD 64Base. An explicit resolution is an upper limit. With
`Strict: true`, an explicitly requested unavailable level or a corrupt level
in the requested range returns an error. In recovery mode, an incomplete level
falls back to the largest complete lower level. An invalid Huffman sequence can
be replaced with zero residuals when complete coverage can still be established.
Both forms of recovery report warnings.

`LinearRGB` returns linear CCIR709 samples and `RawRGB` returns the
PhotoYCC-derived RGB samples before linearization. Use these as sample
containers. `D50` applies the reference adaptation in the processed color spaces
and requires the caller to identify the output as D50. `Monochrome` forces
grayscale processing. Black-and-white media are detected automatically.

## Reader and metadata APIs

- `Decode(ctx, pcd.Source{Image: reader, IPE: extensionFS}, opts)` takes an
  `io.ReaderAt` and an optional `fs.FS` rooted at the directory containing
  `INFO.IC`. The caller retains ownership of the reader and filesystem.
- `ReadMetadata(reader)` and `DecodeConfig(reader)` read the main image header.
  The config reports the advertised internal dimensions and the default
  `color.NRGBA64Model`. The original orientation code is in `Metadata`.
- Film term, product, and generation codes are zero when the film is absent or
  unknown. Some known film entries use `-1` for an unspecified code. Times are
  UTC when present. The metadata includes the product identity, scanner firmware
  date, workstation vendor, SBA fields and IPE flag in addition to the fields
  in the concept's API listing.

## 64Base companion files

`DecodeFile` resolves `IPE/<image-stem>/64BASE` alongside the `IMAGES`
directory. Companion names are matched case-insensitively with preference for
an exact match. Ambiguous matches are errors. The header's IPE flag is
advisory. A 64Base result requires a complete 16Base image and complete
residual coverage for each active extension layer.

A color image with one IPE layer uses chroma predicted from its 16Base level.
For a cropped IPE active area, pixels outside the declared residual area also
use prediction from 16Base. Supplied filesystems are trusted to resolve their
own paths and file types. OS-backed discovery uses a confined root and
rejects symlink entries where the filesystem exposes them.

Overview packs and Image Paks with interleaved audio return
`ErrUnsupported`. The library returns images in memory and leaves image
encoding and output profiles to the caller.

## Manual validation

On Windows with Go 1.27 and `CGO_ENABLED=0`, `go vet ./...` passed.
`go build ./...` passed for `windows/amd64`, `linux/amd64`, `linux/386`,
and `darwin/arm64`. The reference buffers came from the supplied
pcdDecode v1.0.17, built with `g++ -O2 -std=c++11 -DmNoPThreads` and
configured for Kodak bilinear interpolation.

- The five internal levels matched byte for byte in 250 comparisons across
  five genuine images, both output depths, and all applicable RGB and white
  balance settings. Real headers covered Huffman classes 1 and 3 and
  orientations 0 and 1. Header variants exercised orientations 2 and 3.
- Genuine 64Base output matched in 20 comparisons across output depths,
  RGB and white balance settings, and forced monochrome. Two more genuine
  64Base images with split luma matched at 16-bit sRGB D65.
- Manual variants covered one-layer IPE, automatic monochrome, a cropped
  residual area with 4608-sample sequences, and a single-sequence final
  file. In the cropped fixture, the Go decoder applied the final sequence
  that pcdDecode skipped. The difference was confined to 32 pixels at
  oriented coordinates x=4094 and y=5344–5375. The maximum absolute
  channel difference was 3117 in 16-bit raw RGB, with a mean of 0.003921
  over all RGB samples.
- Manual checks covered incomplete base, table, and sequence data, missing
  IPE files, invalid Huffman recovery, overview and audio rejection,
  cancellation, and concurrent calls. The genuine 16Base and 64Base
  16-bit sRGB decodes recorded Windows peak working sets of about 80 MiB
  and 297 MiB respectively. The 64Base run used an IPE filesystem with
  streaming file handles.

Genuine class 2, class 4, and T-Max media still need reference validation.

| Source fixture | SHA-256 |
| --- | --- |
| Purdue IMG0001.PCD | `47f3e10f2cd2aee0d00e2fbbcfa4159cd865f5046864ac30c0b74f6d394e48ef` |
| Purdue IMG0010.PCD | `8395bb75e84f1b3f6f37f35642078a7431920ee6da5e1ef95eb9111e4b58f5ee` |
| USGS IMG0001.PCD | `fcb1a0a686faed41ec1d760e28ff74f3426f55a5ba185acc7ee81a61694c0d96` |
| USGS IMG0007.PCD | `103dd0a678450dbaa7ae8ef2e21e5bf3ff32680cebf55b308d67ad124c32b489` |
| USGS IMG0009.PCD | `fbe37b57935fddf841eb5a8a77744db083cbcfe4bf3cf0dd70825bd7db303b8a` |
| PCD0570 IMG0001 and IPE files | `77dbaf65a518f6ff89c67c44e775b5b7826fa9c689666d69adc6517d692c791c` |
| PCD0570 IMG0007 and IPE files | `b8859075ec035ac046ff7fad0995ec1a178a1c6df43710e50afc900a3c786688` |
| PCD0570 IMG0024 and IPE files | `7f1a97ea4b8c4fb35891fd63ebe8e465f8d3ff18f19734d2c9db01215eb17bf3` |

Each PCD0570 checksum covers the PCD bytes followed by the companion files
in alphabetical filename order, extracted from `PCD0570.img`.
[Purdue Photo CD images](https://www.math.purdue.edu/~lucier/PHOTO_CD/IMAGES/)
[USGS Photo CD images](https://pubs.usgs.gov/dds/dds-39/images/PCD/)
[Argentina Photo CD Pro archive](https://archive.org/details/argentina_photo_cd_pro_1997_dump)

## License

The Go decoder as a whole is distributed under GPL-2.0-only. The upstream C++
reference and material inherited from pcdDecode retain their original
GPL-2.0-or-later grant. See [LICENSE](LICENSE) for the GPLv2 text and
[NOTICE](NOTICE) for upstream attribution and adaptation details.

For any binary release, include `LICENSE` and `NOTICE` and provide the complete
corresponding source for that exact build, including any scripts used to
compile or install it. For downloadable binaries, make the corresponding
source available alongside them.
