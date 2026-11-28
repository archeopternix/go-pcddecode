# pcd_decode_go — implementation specification

Version 1.1 | Standalone Pure-Go Kodak Photo CD decoder | Codex implementation brief

## 1. Objective and scope

Implement a reusable, dependency-free Go 1.27 library for Kodak Photo CD image decoding, including professional 64Base extensions. Preserve the original image information as faithfully as the supplied GPL reference permits. Return standard Go image objects and typed metadata, not encoded files. This repository must build independently of `pcdgopng` and any application.

Reference baseline: Sandy McGuffog and contributors, pcdDecode v1.0.17 (April 2022), supplied `pcdDecode.cpp`, `pcdDecode.h`, and `main.cpp`. The last file is relevant only for IPE discovery and usage conventions. The earlier identified `jdeng/gopcd` is an optional comparison implementation, not a dependency; its completeness and code provenance must be checked before any reuse. Do not import its code solely on the strength of its declared license.

### Mandatory requirements

- Pure Go, `CGO_ENABLED=0`, Windows/Linux/macOS, no subprocess, DLL, native library, or third-party runtime dependency.
- All six native resolution levels, Huffman classes 1–4, signed differential reconstruction, Kodak bilinear interpolation, orientation, monochrome media, metadata and IPE extensions.
- 8- and 16-bit RGB output, reference-compatible sRGB, linear CCIR709 RGB and raw RGB; D65/D50 for processed spaces.
- Synchronous API with context cancellation; caller controls concurrency. Independent calls must be safe concurrently.
- No PNG/JPEG/TIFF export, ICC embedding, CLI, directory-wide image enumeration, logging, batch scheduler, image enhancement or upscaling.
- No `unsafe`, reflection, unnecessary interface layers, global mutable state, or direct C++-style translation of memory management.
- No automated test files without explicit authorization. Functional reference validation remains mandatory before claiming compatibility.

## 2. Repository and licensing

Proposed module: `github.com/archeopternix/pcd_decode_go`; package declaration `package pcd`. The underscore repository name is intentional. Use GPL-2.0-only for the new project, retaining upstream copyright and notices and accurately preserving the original GPL-2.0-or-later grant on inherited material. Add full GPL v2 text and provenance in NOTICE; identify modifications and dates where required. Do not incorporate restricted non-GPL AHD routines. No claim of MIT compatibility or relicensing upstream copyrights.

```text
pcd_decode_go/
  go.mod
  decoder.go
  header.go
  metadata.go
  base.go
  bitreader.go
  huffman.go
  reconstruct.go
  ipe.go
  color.go
  tables.go
  README.md
  AGENTS.md
  LICENSE
  NOTICE
  .gitignore
```

One production package. Files are responsibilities, not mandatory abstraction boundaries. Merge trivial files when appropriate; split large immutable reference tables if useful. No exported internal state or mutable lookup tables.

## 3. Public contract

```go
package pcd

import (
    "context"
    "image"
    "io"
    "io/fs"
    "time"
)

type Resolution uint8
const (
    Auto Resolution = iota
    Base16 // Base/16
    Base4  // Base/4
    Base
    FourBase
    SixteenBase
    SixtyFourBase
)

type ColorSpace uint8
const (
    SRGB ColorSpace = iota
    LinearRGB
    RawRGB
)

type BitDepth uint8
const (
    DepthDefault BitDepth = 0
    Depth8 BitDepth = 8
    Depth16 BitDepth = 16
)

type WhiteBalance uint8
const (
    D65 WhiteBalance = iota
    D50
)

type Options struct {
    Resolution Resolution
    ColorSpace ColorSpace
    BitDepth BitDepth
    WhiteBalance WhiteBalance
    Monochrome bool
    Strict bool
}

type Source struct {
    Image io.ReaderAt
    IPE fs.FS // optional FS rooted at the directory containing INFO.IC
}

type Metadata struct {
    SpecificationVersion string
    AuthoringVersion string
    ScanTime time.Time
    ModificationTime time.Time
    Medium string
    Film string
    FilmTermNumber int
    ProductCode int
    GenerationCode int
    ScannerVendor string
    ScannerProduct string
    ScannerSerial string
    ScannerFirmware string
    ScannerPixelSize float64 // micrometers
    PhotoFinisher string
    CopyrightStatus uint8
    CopyrightFile string
    CompressionClass int
    Orientation int // original orientation code 0..3, counterclockwise
    Width int // header-indicated maximum internal image, oriented
    Height int
    MaxResolution Resolution // advertised internal resolution, not verified IPE
}

type Result struct {
    Image image.Image
    Metadata Metadata
    Resolution Resolution // actual decoded level
    ColorSpace ColorSpace
    BitDepth BitDepth // resolved, never DepthDefault
    WhiteBalance WhiteBalance
    Warnings []string
}

func Decode(ctx context.Context, source Source, opts Options) (*Result, error)
func DecodeFile(ctx context.Context, path string, opts Options) (*Result, error)
func ReadMetadata(r io.ReaderAt) (Metadata, error)
func DecodeConfig(r io.ReaderAt) (image.Config, error)
```

### Semantics

- Zero options: highest available native resolution, sRGB D65, 16-bit, automatic media detection and recovery with warnings. `Monochrome=true` forces grayscale processing in addition to automatic detection; it never disables media detection. Reject invalid enum values, nil inputs and RawRGB+D50 (white balance is not applied to raw reference output).
- An explicit resolution is a maximum, not a request to invent missing pixels. Missing higher levels are normal; in strict mode an explicitly requested unavailable level is an error. Auto+strict accepts ordinary discs without IPE but rejects corruption of detected levels. A corrupt higher level in recovery mode returns the last complete lower level with warning. Recoverable zeroed delta sequences are permitted only with an explicit warning; otherwise reject the entire level.
- Return non-nil result with nil error for successful or documented degraded decode. Return nil result for fatal failures or cancellation, even when a lower resolution was already available. Check cancellation between reads, rows and stages. A blocking ReaderAt call itself cannot be forcibly cancelled.
- `DecodeFile` opens and closes all its own handles. `Decode` never closes caller-owned Image or FS; it closes handles it opens within the FS. No requirement that caller-provided IPE files implement ReaderAt: use bounded reads for INFO.IC and sequential discard or Seek/ReaderAt for extension data.
- Metadata and config are header-only, do not decode pixels or inspect external IPE. Config describes advertised internal resolution and default output model (NRGBA64); actual output bounds are authoritative in Result.Image. Custom DecodeConfig signature deliberately does not implement image.RegisterFormat registration. Do not register globally.
- Unknown strings empty, absent dates zero time, absent FTN/PC/GC use documented reference conventions (GC -1 when not specified for known film). Preserve original orientation; never rotate twice. Metadata dimensions describe header declaration, not fallback output. CLI uses actual image bounds.
- Return *image.NRGBA or *image.NRGBA64; origin (0,0), alpha opaque, actual native dimensions after rotation. RawRGB and LinearRGB are sample containers, not display-ready sRGB. No YCC-as-RGB or float image API in v1.1; these are deliberate deltas to original C++ public API.

## 4. Format layout and header parsing

All sectors are 2048 bytes. Multi-byte fields use big-endian parsing; never map file bytes directly to structs. Reference: pcdDecode.cpp lines 202–367, 3372–3560.

| Level | Luma dimensions | Data sector | Huffman table sector |
|---|---|---|---|
| Base/16 | 192×128 | 4 | none |
| Base/4 | 384×256 | 23 | none |
| Base | 768×512 | 96 | none |
| 4Base | 1536×1024 | 389 | 388 |
| 16Base | 3072×2048 | base4Stop+14 | base4Stop+12 |
| 64Base | 6144×4096 | external IPE | INFO.IC |

Read the packed reference header: sector-zero signature area (2048 bytes), IPI metadata (1536 bytes), five 512-byte component attribute records. Validate `PCD_IPI` at sector one; recognize `PCD_OPA` overview separately and reject as unsupported for ordinary single-image decoding (reference recognizes it but this library does not promise overview extraction). Reject interleave ratio other than one (interleaved audio). Parse first component's attribute byte: bits 0–1 orientation, 2–3 internal resolution, 4 IPE flag, 5–6 compression class. Reference code masks class with `& 0x02`, whereas its comments specify two bits: deliberately investigate and validate correction to `& 0x03` using samples rather than silently copying the bug. Reject reserved resolution encodings unless evidence establishes valid semantics. Treat IPE flag as advisory because actual companion files determine availability.

Parse sectorStop4Base and sectorStop16Base, validate monotonic offsets where applicable; check arithmetic overflow, exact read lengths, and region boundaries. Do not assume file length is obtainable from every ReaderAt; enforce fixed format caps and validate each required read. Do not trust arbitrary dimensions from file data to allocate memory. The header-only API must not imply that compressed payloads were verified.

## 5. Metadata mapping

Reference IPIHeader (lines 273–320), metadata lookup tables and getMetadata (2695 onward). Extract version bytes, scan/modification Unix timestamps in UTC, media enumeration, product identity, scanner vendor/product/firmware/date/serial, scanner pixel size BCD, imaging workstation, photo finisher, SBA signature/revision/command, FTN, copyright and compression class. Public v1.1 struct exposes the fields listed in section 3; extend only if a real required field is otherwise lost, documenting compatibility before release. Keep raw codes internally for interpreting metadata and monochrome decisions. Version encoding and BCD must be decoded according to source; do not confuse scan time with capture time. Trim blank padded fields, handle NUL, convert known ISO-8859-1 explicitly; for unsupported character sets use valid UTF-8 replacement with warning rather than guessing. Do not infer film from filename. Preserve reference lookup attribution and verify actual populated table length; do not treat zero-filled table slots as valid codes.

## 6. Base image reader

Source: readBaseImage, lines 2441–2497. For every two luma rows, read exactly W bytes for Y row 2r, W bytes for Y row 2r+1, W/2 bytes for C1 row r, W/2 bytes for C2 row r. Internal plane dimensions W×H for Y and W/2×H/2 for chroma. Allocate bounded slices with exact lengths. Read with SectionReader or explicit offset helpers; handle partial reads without using uninitialized bytes. Select largest base level at or below requested maximum; if a level is truncated, discard all its partial data and attempt next lower level in recovery mode. Failure of Base/16 is fatal. If selected base is below Base, no enhancement stage can be applied.

## 7. Huffman decoding

Reference lines 1648–1960. PCD tables are explicit prefix codewords, not canonical DEFLATE/JPEG tables. Each table begins with entry count minus one; each entry is four bytes: code length minus one, big-endian left-aligned 16-bit codeword and 8-bit delta key. Validate count 1–256, length 1–16, aligned suffix bits and prefix conflicts. Expand each code into a bounded 65536-entry lookup table with invalid sentinel and bit length. For subsequent chroma tables with fewer than four entries the reference reuses the preceding table; implement this compatibility rule with explicit bounds and validate real fixtures. One table for 4Base, one or three for 16Base depending on media, one or three IPE layers.

Bit reader: MSB-first, buffered sequential reads from a bounded offset range; peek 16 bits, consume code length, distinguish EOF from invalid code. The reference shift-register synchronizer searches for 24-bit marker `0xfffffe` using byte then bit stepping; reproduce marker alignment and following header extraction against source rather than treating it as arbitrary byte delimiter. Bound resynchronization by stream region and context. No infinite loops on malformed codes. Decode into int8 deltas (two's complement), add in wider integer arithmetic and saturate to 0..255. Do not apply delta to uninitialized plane data.

| Level | Row shift/mask | Sequence shift/mask | Plane shift/mask | Header bytes |
|---|---|---|---|---|
| 4Base | 9 / 0x1fff | 0 / 0 | 22 / 3 | 3 |
| 16Base | 9 / 0x1fff | 0 / 0 | 22 / 3 | 3 |
| 64Base | 6 / 0x3fff | 1 / 0xf | 19 / 6 | 4 |

These constants describe the reference shift-register state after its initial 16-bit consumption, not a standalone header word layout. Port extraction with explicit comments and compare to reference. IPE chroma row subsample factor is 2, other levels 1; chroma destination row uses row>>1. Confirm the special IPE plane encoding in the complete readPCDDeltas switch. Validate plane availability, row, sequence, destination range, expected sample count and coverage. Treat end markers separately from image rows. Track complete sequences, not just presence of an allocated buffer. For invalid codeword in permissive mode, zero the whole affected sequence and resynchronize; warn with level/plane/row/sequence. In strict mode fail. Never silently consider incomplete data a successful full level; C++ paths that ignore boolean return values are not correctness requirements.

## 8. Reconstruction and interpolation

Source: upResInterpolate/upResBuffer (1970 onward), postParse (3071 onward), interpolateBuffers (2879 onward). Implement exact reference rounding and edge extension, including last-row/last-column behavior. At every enhancement level predict samples from the immediately preceding reconstructed level using 2x interpolation, then add signed deltas and clamp. 4Base stores luma residuals only; chroma at this stage is derived from Base. 16Base stores luma and chroma residuals (where present); 64Base uses external residuals. Preserve chroma's actual sampling resolution separately from allocated/interpolated plane size; do not conflate 4Base stored chroma dimensions with its reconstructed chroma dimensions. At final RGB conversion expand chroma per reference interpolation settings. Never use a generic resize package for the reference algorithm. A genuine enhancement is not an artificial upscale. Zero delta can occur in real data and does not imply absence; use explicit presence/coverage tracking.

Implement stage-local allocations; commit a level only after validation and successful reconstruction. Retain previous committed planes until then to enable fallback. Avoid full copies and reuse residual buffers when demonstrably safe. Preserve reference rounding of four-neighbor interpolation; compare borders as well as interior. No restricted AHD code, enhancement filters, sharpening or noise reduction.

## 9. Professional 64Base IPE

Reference: pcdDecode.cpp lines 3120–3370; main.cpp lines 720–750. DecodeFile searches only the companion directory for the single image: sibling `IPE/<image-stem>/64BASE/INFO.IC` relative to IMAGES directory parent; resolve each component case-insensitively, prefer exact match, reject ambiguity. If no companion exists, normal Auto chooses internal maximum; if a companion directory is present but malformed/missing required files, warn or fail under strict mode. Decode with Source uses only its explicit IPE FS. No scanning for unrelated pictures.

INFO.IC header: 40-byte name, two 2-byte values and four 32-bit offsets (description, filenames, pointers, Huffman). Layer descriptor: length u16, color/fill bytes, width/height/offset u16, sequence length u32, pointer and Huffman offsets u32, six trailing bytes. Filename record: 12-byte name + size u32. Pointer record: file index u16 + byte offset u32. Counts are big-endian. Reference accepts 1 or 3 layers, 1–10 files, at least as many files as layers; monochrome may restrict processing to one layer. Validate descriptor lengths and all ranges before access. Limit INFO.IC allocation (proposed 16 MiB cap; raise only with documented valid sample). Validate sequence size >0, integral sample count and safe multiplication. Filenames must be single safe components; reject traversal, absolute paths, separators, NUL except padding, and ambiguous case matches. Avoid following external symlink paths in OS-backed discovery where possible; document FS trust boundary.

Read layer descriptors, file list and Huffman tables. Follow pointer records and file offsets, grouping consecutive sequences in the same file where safe. Handle split luma, long sequences, non-native aspect ratio, one-layer and T-Max variants. Use row/sequence/plane coordinates encoded in compressed stream with layer offset; do not assume file boundary equals row boundary. Validate final sequence and final row; reference's sequence-1 grouping and last-file handling require particular scrutiny, including one-sequence groups. Missing companion data must not lead to fabricated 64Base. If chroma layers legitimately absent, follow reference monochrome/derived chroma rules and document result. Preserve lower-level data until 64Base committed.

## 10. Color and orientation

Reference convertToRGB (2324–2435), transfer/output lookup tables, populateBuffers (2946 onward). Do not use Go JPEG YCbCrToRGB: PhotoYCC has different offsets, scaling and extended highlights. Preserve reference integer arithmetic including rounding and signed divisions:

```text
L = Y * 5573
C1 = (C1sample - 156) * 9085
C2 = (C2sample - 137) * 7461
R = clamp((L+C2)>>10, 0, 1388)
G = clamp((L>>10)-C1/5278-C2/2012, 0, 1388)
B = clamp((L+C1)>>10, 0, 1388)
```

For monochrome ignore chroma terms. RawRGB uses reference output lookup without linearization. LinearRGB and SRGB first use `toLinearLight`; D50 uses reference integer matrix (coefficients 5930,-143,393; -176,6268,131; 76,-128,8256; shift 13). SRGB then uses CCIR709tosRGB after clamping. Final conversion uses uint8Output or uint16Output tables. Port immutable reference tables exactly first; any formula-based replacement requires equivalence evidence. Do not claim all source gamut/dynamic range survives sRGB conversion; reference clipping and tone mapping remain. Sixteen-bit output avoids extra 8-bit quantization, not new scanner detail.

Orientation mapping from source coordinates (x,y), width W, height H:

| Code | Destination | Dimensions |
|---|---|---|
| 0 | x,y | W,H |
| 1 | y,W-1-x | H,W |
| 2 | W-1-x,H-1-y | W,H |
| 3 | H-1-y,x | H,W |

Write directly to final oriented image; no secondary rotated image. NRGBA64 Pix is big-endian per Go image contract. Alpha always max. D50 output is explicitly identified as D50-adapted reference RGB; it must not be silently tagged conventional D65 sRGB by callers.

## 11. Error model and resource limits

Use wrapped errors with stage, level, byte offset and cause; errors.Is must preserve context cancellation and I/O errors where possible. Define only useful sentinels (invalid format, unsupported feature, corrupt data, unavailable resolution). Warning messages include source stage and specific degradation; never emit per-pixel warning floods. Header invalid, no base, invalid options and cancelled decode are fatal. Missing optional higher level is not corruption. No blanket recover() to mask programmer defects. Bound all allocations and range calculations before slicing. Reject malformed tables/offsets/sequence lengths; ensure loops consume input or terminate. Cap warnings (e.g. 100 plus aggregate count). Do not use global mutable caches.

Memory: 16Base NRGBA64 alone is 48 MiB; 64Base is 192 MiB. YCC planes, residuals and temporary reconstruction buffers add overhead; target peak roughly 60–120 MiB / 250–450 MiB respectively, to be measured rather than promised. Stream compressed input; do not load entire PCD. Retain only necessary planes and small IPE index. Caller owns scheduling; no goroutine pool inside decoder v1.1.

## 12. Implementation phases and acceptance gates

1. Foundation: module, GPL notices, API types, error rules, README/AGENTS. Build independent package. No CLI.
2. Header and metadata: checked binary reads, attributes, typed metadata and config. Validate against real headers and overview/audio rejection.
3. Base levels: exact plane reader and native geometry; compare all three levels against reference.
4. Huffman: bitreader, explicit tables, synchronization and signed deltas; validate count-minus-one and truncated data handling.
5. Reconstruction: 4Base/16Base prediction and deltas, edge and chroma behavior, stage fallback. Compare dimensions and planes.
6. RGB: reference tables, white balance, monochrome, orientation, 8/16-bit output. Compare raw RGB buffers rather than JPEG.
7. IPE: FS abstraction, companion discovery, INFO.IC validation, multi-file sequences, professional edge cases. Validate genuine 64Base fixtures.
8. Robustness: cancellation, range checks, warning aggregation, independent calls, memory measurement and idiomatic refactoring. No unrelated redesign.
9. Release: document options and unsupported cases, verify license/provenance, gofmt, `go build ./...` with CGO disabled, cross-build Windows/Linux/macOS, tag v1.0.0 only after acceptance. Version is planned, not published.

### Reference validation matrix (manual acceptance; not a request to implement tests)

- All six levels, orientations 0–3, 8/16 bit, SRGB/LinearRGB/RawRGB, D65/D50 applicable combinations, color negatives/reversal and B&W, each Huffman class.
- 64Base single/multi-file, split luma, T-Max, one/three layers, long sequences and last-row cases.
- Truncation at base/table/sequence boundaries, invalid offsets, invalid codes, missing IPE, overview/audio, cancellation, concurrent calls.
- Compare uncompressed uint8/uint16 buffers from `populateUInt8Buffers`/`populateUInt16Buffers` on same source and settings. Aim for exact sample equality; investigate every difference, record max/mean channel deviation and affected coordinates; only accept intentional documented fixes. C++ is a reference, not infallible oracle. JPEG comparison cannot establish pixel equality.
- Record fixture provenance and checksum; do not distribute copyrighted photographs without permission. No genuine fixtures were supplied with the source, so parity and memory claims remain unverified.

## 13. Codex implementation rules

Implement one phase at a time. Inspect relevant C++ functions before coding; preserve algorithm behavior, not structure. Keep functions cohesive, simple and idiomatic, avoid unnecessary helpers and abstraction. Do not add automated tests or dependencies without explicit approval. Use gofmt/build and authorized manual reference checks; report exact commands, gaps and deviations. Do not declare unsupported stages successful. No work in the companion CLI repository during library implementation. Estimated effort 23–42 engineering hours, not a measured duration; 64Base fixture availability dominates uncertainty. Prior estimate of 1200–1800 LOC excluding tables is a target, not a hard cap or quality criterion.
