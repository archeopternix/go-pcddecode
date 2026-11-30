# Photo CD format reference

These notes describe the format handled by the Go decoder, based on Sandy
McGuffog and contributors' pcdDecode v1.0.17 (April 2022). Run `go doc .` for
the package API and decoding behavior.
[Upstream header](pcdDecode.h) · [Upstream source](pcdDecode.cpp) ·
[Provenance and license notices](../NOTICE)

## Image Pak layout

Image Paks use 2048-byte sectors and big-endian multibyte fields. Sector zero
contains the pack signature area. The 1536-byte IPI header starts at sector
one with `PCD_IPI`. The first 512-byte image component attribute record
starts immediately after IPI.

In that record, byte 2 encodes orientation in bits 0–1, maximum internal
resolution in bits 2–3, IPE availability in bit 4, and compression class
minus one in bits 5–6. The 4Base and 16Base stop sectors are stored at byte
offsets 3 and 5 as 16-bit values. Byte 9 holds the interleave ratio.
[Reference structures](pcdDecode.cpp#L202) · [Reference parser](pcdDecode.cpp#L3372)

| Native level | Unoriented luma dimensions | Data sector | Huffman table sector |
| --- | --- | --- | --- |
| Base/16 | 192 × 128 | 4 | — |
| Base/4 | 384 × 256 | 23 | — |
| Base | 768 × 512 | 96 | — |
| 4Base | 1536 × 1024 | 389 | 388 |
| 16Base | 3072 × 2048 | 4Base stop + 14 | 4Base stop + 12 |
| 64Base | 6144 × 4096 | IPE files | INFO.IC |

Each base-image row group stores two luma rows of width W, followed by one
C1 and one C2 row of width W/2. IPI scan and modification times are stored
as Unix seconds. Scanner pixel size uses four BCD digits in two bytes, with
two digits after the decimal point. SBA metadata begins with an `SBA`
signature.
[Reference base reader](pcdDecode.cpp#L2441) · [Reference metadata](pcdDecode.cpp#L2695)

## Huffman tables and residual headers

A Huffman table starts with the entry count minus one. Each four-byte entry
contains the code length minus one, a big-endian left-aligned 16-bit
codeword, and a signed 8-bit residual. A subsequent table with fewer than
four entries reuses the preceding table.

Each sequence starts with the 24-bit marker `0xfffffe`. The table gives
the bit positions relative to the value read immediately after the marker,
as used by the Go decoder.

| Level | Header bits | Plane shift / mask | Row shift / mask | Sequence shift / mask |
| --- | --- | --- | --- | --- |
| 4Base and 16Base | 16 | 14 / `0x3` | 1 / `0x1fff` | — |
| 64Base | 24 | 19 / `0x6` | 6 / `0x3fff` | 1 / `0xf` |

Internal sequence plane codes 0, 2, and 3 identify Y, C1, and C2. For internal
chroma, the decoder divides the stored row index by two. The nominal luma
height is the end marker for an internal level. In 64Base, the plane flags
decode to 0, 2, and 4, and chroma rows are already expressed in chroma
coordinates.
[Reference Huffman parser](pcdDecode.cpp#L1648) · [Reference residual reader](pcdDecode.cpp#L1833)

## 64Base index records

`INFO.IC` starts with a 60-byte header. Four 32-bit offsets beginning at
byte 44 point to the layer descriptors, filenames, pointers, and Huffman
tables. Counts and multibyte values are big-endian.

- A layer descriptor is at least 28 bytes. It stores a 16-bit record length,
  one byte each for color and fill, 16-bit width, height, and horizontal
  offset, and 32-bit values for samples per sequence, pointer section offset,
  and Huffman table offset. Six bytes follow those fields.
- A 16-byte filename record contains a 12-byte name and a 32-bit file size.
  A six-byte pointer contains a zero-based 16-bit file index and a 32-bit
  byte offset.
- The decoder accepts one or three declared layers and processes only luma
  for monochrome. The file count must be at least the number of active layers
  and at most ten. The decoder caps `INFO.IC` at 16 MiB and each companion
  file at 80 MiB.

The descriptor's horizontal offset is in luma pixels. The decoder halves it
for chroma and places residuals using the row and sequence coordinates.
[Reference IPE parser](pcdDecode.cpp#L3156)

## Color and orientation

RGB conversion starts with the following integer PhotoYCC calculations.
Each channel index is clamped to the range 0 through 1388.

```text
L  = Y * 5573
C1 = (C1sample - 156) * 9085
C2 = (C2sample - 137) * 7461
R  = (L + C2) >> 10
G  = (L >> 10) - C1/5278 - C2/2012
B  = (L + C1) >> 10
```

Monochrome conversion uses zero chroma terms. Processed RGB uses the
linearization table. D50 adaptation uses the matrix rows `(5930, -143, 393)`,
`(-176, 6268, 131)`, and `(76, -128, 8256)` with a 13-bit right shift.
sRGB then uses the CCIR 709 to sRGB table before the final 8-bit or 16-bit
output lookup. [Reference RGB conversion](pcdDecode.cpp#L2324)

| Orientation code | Destination of source pixel `(x, y)` | Output dimensions |
| --- | --- | --- |
| 0 | `(x, y)` | W × H |
| 1 | `(y, W - 1 - x)` | H × W |
| 2 | `(W - 1 - x, H - 1 - y)` | W × H |
| 3 | `(H - 1 - y, x)` | H × W |

## Recorded validation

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

Coverage for genuine class 2, class 4, and T-Max media remains unverified.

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
