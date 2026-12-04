# Kodak Photo CD Image Pac — Open Format Reference v1.0

Date: 2026-12-04 | Target: `pcd_decode_go` | Status: reverse-engineered engineering reference, not an official Kodak standard.

## 1. Scope, provenance and reuse

This document describes still-image PCD decoding, including the professional 64Base IPE extension. It does not specify the optical disc filesystem, audio, authoring, overview albums, or every reserved field. It is based principally on the user-supplied pcdDecode v1.0.17 sources (Sandy McGuffog and contributors, copyright 2009–2022, GPL-2.0-or-later). Those sources allow commercial and non-commercial use under their license. Preserve copyright notices and provide corresponding source when distributing GPL-derived binaries as required by GPLv2. For incorporation into the GPL-2.0-only project, distribute this derived technical reference under GPL-2.0-only, subject to the original notices. No claim is made to ownership of Kodak's format or original specification.

Source labels: **P** = supplied `pcdDecode.cpp`; **H** = `pcdDecode.h`; **M** = `main.cpp`; **E** = ExifTool PhotoCD.pm 1.03, used only for factual metadata corroboration. **R** = recommended new implementation rule, not a documented format requirement. Line numbers refer to the supplied files. No restricted AHD code, noncommercial hpcdtoppm code, Kodak manual text, or unverified gopcd code is incorporated. ImageMagick is an additional commercially usable reference, not a source of copied implementation code; its license must be separately reviewed before any incorporation into GPLv2-only software. Public availability of the Beige Book does not establish reuse permission.

## 2. Data representation and resolution hierarchy

All multi-byte numbers decoded by P's getPCD16/getPCD32 are unsigned big-endian unless otherwise stated. The logical sector is 2048 bytes. Offsets in sector units are multiplied by 2048; IPE table offsets are byte offsets. Source planes are unsigned 8-bit samples; refinement symbols are signed two's-complement 8-bit differences. Dimensions below are before orientation correction.

| Level | Y width × height | Native chroma information | Storage |
|---|---|---|---|
| Base/16 | 192 × 128 | 96 × 64 each | absolute |
| Base/4 | 384 × 256 | 192 × 128 each | absolute |
| Base | 768 × 512 | 384 × 256 each | absolute |
| 4Base | 1536 × 1024 | no new chroma; Base chroma retained in information terms | Y refinement |
| 16Base | 3072 × 2048 | 1536 × 1024 each | Y and optional chroma refinement |
| 64Base | 6144 × 4096 | 3072 × 2048 each | external Y and optional chroma refinement |

P 245–259, 2441–2496, 3071–3114, 3372–3560; H 130–137. Intermediate buffers can be larger than native information: P expands chroma at 4Base despite the absence of chroma deltas. Do not equate stored information with reconstructed buffer dimensions.

## 3. Image Pac layout

| Component | Sector | Offset bytes | Length sectors |
|---|---:|---:|---:|
| IP-ICA | 0 | 0 | 1 |
| IPA | 1 | 2048 | 2 |
| Base/16 ICA | 3 | 6144 | 1 |
| Base/16 ICD | 4 | 8192 | 18 |
| Base/4 ICA | 22 | 45056 | 1 |
| Base/4 ICD | 23 | 47104 | 72 |
| Base ICA | 95 | 194560 | 1 |
| Base ICD | 96 | 196608 | 288 |
| 4Base ICA | 384 | 786432 | 1 |
| 4Base LPT-MRS | 385 | 788480 | 2 |
| 4Base LPT | 387 | 792576 | 1 |
| 4Base HCT | 388 | 794624 | 1 |
| 4Base ICD | 389 | 796672 | variable |
| 16Base ICA | S | S × 2048 | 1 |
| 16Base LPT-MRS | S+1 | (S+1) × 2048 | 9 |
| 16Base LPT | S+10 | (S+10) × 2048 | 2 |
| 16Base HCT | S+12 | (S+12) × 2048 | 2 |
| 16Base ICD | S+14 | (S+14) × 2048 | variable |

S is the raw big-endian sectorStop4Base field. P directly uses S+12 and S+14. The semantics of inclusive versus exclusive stop sectors outside this usage are not established. ICA = image component attributes, IPA = image pack attributes, ICD = image component data, LPT = line pointer table, HCT = Huffman code table. P does not interpret the regular LPT or LPT-MRS data. Do not infer their record formats. Source P 204–235, 3372–3435.

## 4. Identification and attributes

Normal Image Pac has `PCD_IPI` at byte 2048 (7 ASCII bytes). `PCD_OPA` at offset zero identifies an overview; P accepts this signature at its initial check but this reference does not establish overview decoding. Reject/route separately in a still-image decoder (R).

The PCDFile struct starts with 2048-byte file header, 1536-byte IPI header, then five 512-byte component attribute blocks. The first attribute block is therefore at absolute byte 3584, not sector 3. Distinguish the IPA copies of attributes from the per-level ICA sector locations above. P reads 6144 bytes as its initial header structure.

| Offset in first attribute block | Size | Meaning |
|---:|---:|---|
| 0 | 2 | reserved |
| 2 | 1 | flags |
| 3 | 2 | stop sector 4Base |
| 5 | 2 | stop sector 16Base |
| 7 | 2 | stop sector IPE |
| 9 | 1 | interleave ratio (1 for still image supported by P) |
| 10 | 1 | ADPCM resolution |
| 11 | 2 | ADPCM magnification/panning |
| 13 | 1 | ADPCM magnification factor |
| 14 | 2 | ADPCM display offset |
| 16 | 1 | ADPCM transition descriptor |
| 17 | 495 | reserved |

Flags: bits 0–1 orientation (0, 90, 180, 270 degrees counterclockwise); bits 2–3 maximum main image level (0 Base, 1 4Base, 2 16Base; 3 not established); bit 4 IPE indicator (not reliable as sole discovery criterion); bits 5–6 compression class code; bit 7 reserved. P's executable mask `(flags >> 5) & 2` differs from the documented two-bit field; use `(flags >> 5) & 3` as a proposed correction, corroborate with E and fixtures. Raw class code 0–3 maps to labels 1–4. Class labels describe 35mm/pictorial, large-format, high-resolution graphics and high-dynamic-range graphics. Reject interleaved audio rather than decoding as a still file. Sources P 273–369, 423–428, 3372–3435.

## 5. Image metadata

Offsets below are relative to byte 2048. Add 2048 for absolute positions. P 273–320, 2695–2878; E cross-check. `u16/u32` = big-endian. Preserve raw values where semantics are not established.

| Offset | Bytes | Field / encoding |
|---:|---:|---|
| 0 | 7 | signature |
| 7 | 2 | specification version, major/minor bytes |
| 9 | 2 | authoring software version |
| 11 | 2 | image magnification, BCD according to P comment |
| 13 | 4 | scanning time, Unix UTC seconds |
| 17 | 4 | modification time, Unix UTC seconds |
| 21 | 1 | image medium |
| 22 | 20 | product type |
| 42 | 20 | scanner vendor |
| 62 | 16 | scanner product |
| 78 | 4 | firmware revision |
| 82 | 8 | firmware date |
| 90 | 20 | scanner serial |
| 110 | 2 | scanner pixel size, BCD micrometers |
| 112 | 20 | imaging workstation manufacturer |
| 132 | 1 | photofinisher charset |
| 133 | 32 | character escape sequence |
| 165 | 60 | photofinisher name |
| 225 | 3 | SBA signature |
| 228 | 2 | SBA revision |
| 230 | 1 | SBA command |
| 231 | 94 | opaque SBA data |
| 325 | 2 | film term number (FTN) |
| 327 | 4 | opaque SBA data |
| 331 | 1 | copyright status |
| 332 | 12 | copyright reference filename |
| 344 | 1192 | reserved |
| 1538 | 1 | first attribute flags (section 4) |

Medium codes: 0 color negative, 1 color reversal, 2 color hardcopy, 3 thermal hardcopy, 4 B&W negative, 5 B&W reversal, 6 B&W hardcopy, 7 internegative, 8 synthetic, 9 chromogenic (P lookup). P automatically identifies 4–6 as monochrome. SBA fields valid only with SBA signature; commands 0 both enabled, 1 both disabled, 2 neutral enabled only, 3 color enabled only. Copyright 1 indicates restrictions, 255 unspecified. No automatic inference about legal rights from absent tags. E treats all-ones timestamp as absent; preserve uncertainty. Scanning time is not exposure time. Charset codes 1–3 ISO 646 variants, 4 ISO 8859-1 per P, 5 ISO 2022, 6 additional unregistered characters. Trim padding without discarding unknown raw bytes. FTN lookup in P 431–875 includes product and generation codes; preserve unknown IDs and port table with notices. SBA private algorithm is not specified; do not reapply it as an invented color correction.

## 6. Absolute image data

At each uncompressed ICD offset read H/2 groups. Each group consists of W bytes Y row 2r, W bytes Y row 2r+1, W/2 bytes C1 row r, W/2 bytes C2 row r. No extra padding within this group. Allocate Y=W×H, each chroma=W×H/4. Total bytes = 3WH/2: 36864, 147456, 589824 respectively. Check all reads exactly; no silent zero filling. P 2441–2496.

## 7. Huffman code tables

P 1590–1830. HCT entry count byte encodes N−1, N=1..256. Immediately following are N entries of four bytes: bit length minus one (0..15), two-byte big-endian left-aligned codeword, decoded symbol byte. A table occupies 1+4N bytes. 4Base reads one table in one sector; 16Base and IPE color streams use three tables in two sectors; monochrome uses one table. Tables are sequential. P copies the preceding table when a subsequent table has fewer than four entries; this is a compatibility heuristic, not a proven format rule. EPT descriptor follows the entries; semantics beyond P's comment are unverified.

Build a 65536-entry prefix lookup per plane: each valid length L expands to 2^(16−L) entries sharing its prefix. Keep symbol and consumed bit length, mark gaps invalid. R: validate alignment, prefix conflicts, bounds, truncation and table count. Read MSB-first; never consume nonexistent bytes at EOF. Symbols remain bytes until interpreted as signed deltas.

## 8. Compressed refinement streams

P 1681–1951. Maintain a 32-bit MSB-first lookahead. Synchronization recognizes a 24-bit prefix 0xFFFFFE. The reference first searches a coarse mask then advances bitwise. At sync, consume 16 bits, leaving the final 8 sync bits in the high byte of the lookahead window. Extract header fields using the following shifts/masks from that window. Then consume 24 bits (4Base/16Base) or 32 bits (64Base) from that same window before decoding symbols. This precisely describes the reference reader cursor; do not additionally skip a complete marker and then use the same shifts.

| Parameter | 4Base / 16Base | 64Base |
|---|---:|---:|
| row shift | 9 | 6 |
| row mask | 0x1fff | 0x3fff |
| plane shift | 22 | 19 |
| plane mask | 0x3 | 0x6 |
| sequence shift | 0 | 1 |
| sequence mask | 0 | 0xf |
| chroma row multiplier | 1 | 2 |
| header consume bytes | 3 | 4 |

Plane 0 Y, plane 2 C1, plane 3 or 4 C2 depending on stream type. In regular refinements the sequence index is zero and the symbol count is the respective plane width. In IPE it is the descriptor sequence length. Let r be the extracted row multiplied by the chroma row multiplier for non-Y planes. Destinations: Y offset=r×Ywidth+sequence×sequenceSize+columnOffset; chroma offset=(r>>1)×Cwidth+sequence×sequenceSize+(columnOffset>>1). P does not decode absent chroma planes. Use checked row and column arithmetic; validate the full segment stays within its intended row. P treats some out-of-range rows as non-image/end data; exact termination grammar is not established. Do not infer that every sync marker is valid.

Recovery in P clears a damaged sequence and seeks the next synchronization marker. R: report damage, ensure bounded resync, distinguish missing data from true zero differences; strict mode rejects incomplete coverage. Track row/segment coverage instead of assuming successful return proves a complete image.

## 9. Reconstruction

P 1970–2033, 3071–3114. Each refinement doubles both axes. With neighboring base samples a,b,c,d, produce 2×2 predictions `[a,(a+b+1)>>1; (a+c+1)>>1,(a+b+c+d+2)>>2]`. Repeat nearest boundary sample for b/c/d outside the base plane. Add the signed delta at each output position, saturate to 0..255. With no delta use prediction only. The GPL build uses four-pixel diagonal interpolation; non-GPL adaptive interpolation is excluded.

Order: Base → 4Base Y, chroma 2× prediction only → 16Base Y and chroma 2× with available deltas → 64Base Y and chroma 2× with IPE deltas. Then interpolate chroma to output Y dimensions. A missing chroma refinement is not automatically a monochrome image; lower-resolution chroma may still be valid. True monochrome neutralizes C1/C2 contributions. No generic image resize substitutes for signed-delta reconstruction. R: keep last fully valid level until next level has passed coverage checks.

## 10. Professional IPE extension

P 3122–3370; M 710–751. The reference locates `IPE/<image stem>/64BASE/INFO.IC` relative to the PCD file's parent directory; a real disc layout may require searching the enclosing Photo CD directory as well (R). Resolve case-insensitively and accept explicit paths. Do not discard companion files during archival.

### INFO.IC header

All offsets relative to INFO.IC start unless explicitly noted. Header size 60 bytes.

| Offset | Bytes | Meaning |
|---:|---:|---|
| 0 | 40 | name field; exact accepted signature not established |
| 40 | 2 | unknown value 1 |
| 42 | 2 | unknown value 2 |
| 44 | 4 | descriptor table offset |
| 48 | 4 | filename table offset |
| 52 | 4 | pointer table offset (header field) |
| 56 | 4 | Huffman table offset |

Descriptor table starts with u16 layer count (P accepts 1 or 3). Each variable-size descriptor starts at previous descriptor + its declared length. Minimum known record size 28 bytes.

| Offset within descriptor | Bytes | Field |
|---:|---:|---|
| 0 | 2 | record length |
| 2 | 1 | color field |
| 3 | 1 | unknown |
| 4 | 2 | layer width |
| 6 | 2 | layer height |
| 8 | 2 | column offset |
| 10 | 4 | sequence length in samples |
| 14 | 4 | pointer table offset |
| 18 | 4 | layer Huffman offset |
| 22 | 6 | unknown |

Filename table starts with u16 count followed by 16-byte entries: 12-byte filename, u32 size. P permits 1–10 files and requires count >= layer count; these are observed implementation limits, not independently established format maxima. Pointer record is 6 bytes: u16 zero-based file index (as used by P), u32 byte offset in companion file. Reference reads Huffman tables from header offset and pointer tables from layer descriptors. Other offset fields are not used in that path.

### IPE decoding workflow

1. Validate header and all table ranges using actual file sizes.
2. Read layer descriptors and companion names; restrict names to local basenames, reject traversal and ambiguous case matches (R).
3. Load tables for required planes; monochrome can use one layer.
4. Sequence count computed by P as layerWidth×layerHeight/sequenceLength. R: reject zero length and handle nondivisible counts explicitly rather than silently dropping data.
5. Reference groups consecutive pointer records by file index, opens companion at first byte offset of group, and decodes that group's sequences. Validate last group and split-file cases independently; the final-pointer handling in P is subtle and is not a normative rule.
6. Place signed symbols using section 8, reconstruct as section 9.
7. Warn and fall back to 16Base if extension is missing or invalid; never report 64Base if only interpolated output exists (R).

The meanings of unknown fields, all legal sequence layouts, pointer-table sentinel conventions, exact IPE name grammar and non-native aspect-ratio rules remain open. P's changelog records split-luma, T-Max and final-row issues. Need actual color and monochrome Pro Photo CD fixtures before declaring complete interoperability.

## 11. PhotoYCC to RGB: reference numerical behavior

P 916–1507, 2324–2440. PhotoYCC is not JPEG YCbCr. The following integer transform documents P's implementation, not a claimed original Kodak equation. Set L=5573×Y; U=9085×(C1−156); V=7461×(C2−137). For monochrome set U=V=0. Calculate:

```
r = clamp((L+V)>>10, 0, 1388)
g = clamp((L>>10) - trunc(U/5278) - trunc(V/2012), 0, 1388)
b = clamp((L+U)>>10, 0, 1388)
```

Signed divisions truncate toward zero; signed right shifts need arithmetic behavior. Raw RGB is indexed in a 1389-element domain. For linear RGB and sRGB, map each channel through the original `toLinearLight` table. D65 is default; optional D50 branch then uses original linear-domain channel mixing (simultaneous old values R,G,B):

```
r=(5930*R-143*G+393*B)>>13
g=(-176*R+6268*G+131*B)>>13
b=(76*R-128*G+8256*B)>>13
```

For sRGB apply `CCIR709tosRGB` after clipping each index to 0..1388; other output modes clip directly. Then apply corresponding `uint8Output`, `uint16Output` or `floatOutput` table. Port original GPL tables exactly; do not replace them with guessed transfer curves. Their complete numerical values are in the supplied source and in the accompanying machine-readable table file. This is decoder-specific highlight mapping, not proof of an absolute colorimetric standard. D50 output must not be tagged as standard D65 sRGB without appropriate color management. Preserve PCD originals to retain information lost by color rendering/clipping. Sixteen-bit output retains finer calculated values, not additional captured source bit depth. P's direct YCC output mode uses scaled component indices, not ordinary Go RGB semantics; expose it as explicitly typed planes if supported.

## 12. Orientation

P 2324–2353, 2557–2598. For source coordinate (x,y) in W×H, output coordinates:

| Flag | Output x,y | Output dimensions |
|---:|---|---|
| 0 | x,y | W,H |
| 1 | y,W−1−x | H,W |
| 2 | W−1−x,H−1−y | W,H |
| 3 | H−1−y,x | H,W |

Apply once. Preserve original orientation metadata separately from normalized output orientation.

## 13. Implementation safeguards and unresolved issues

R: use bounded ReaderAt sections, checked uint64/int64 arithmetic, exact reads, context cancellation, explicit allocation limits, deterministic warning codes, and per-call state. Validate dimensions before allocation; avoid unsafe structs and trust no embedded file path. Do not reuse stale bytes from short reads. Ensure error recovery cannot loop indefinitely. Reject unsupported audio/overview forms. No PNG or disc-discovery code belongs in decoder core.

Known source review issues to investigate: two-bit compression class mask; first header checks versus overview support; short sector reads; return values of readPCDDeltas ignored by some callers; missing chroma and malformed plane index cases; IPE group boundary and partial final sector handling; no independent verification of line pointer tables or EPT. These are inspection findings, not demonstrated failures on real discs. Do not blindly replicate them. Original C++ LUT values are exact reference inputs, not verified Kodak normative values.

## 14. Validation and acceptance

Compare decoded Y/C1/C2 planes and oriented RGB8/RGB16 values with pcdDecode using identical settings. Use uncompressed RGB buffers, not JPEG exports. Fixtures: every resolution; all four rotations; color and B&W; all four compression classes; saturated colors and highlights; corrupted/truncated HCT and ICD; missing/split IPE; last row, long sequences, T-Max; mixed case filenames and invalid paths. Record SHA-256 of fixture and decoder source, dimensions, chosen level, warnings, and max/mean channel difference. Require exact agreement for deterministic integer reconstruction on supported valid files; investigate color differences rather than adopting arbitrary tolerances. Synthetic fixtures may be built from sections 6–9, but actual scanner-authored files are essential. No real PCD images were supplied for this analysis; no pixel validation performed. Fixture redistribution rights must be separately checked.

## 15. Source ledger

- P: `pcdDecode.cpp`, v1.0.17, SHA256 `cc885f208f4b7612cfe311bba3bd3e4fe6c4a09df1ef42e5d9ebda9eb1f6e8e8`.
- H: `pcdDecode.h`, SHA256 `23481080d9e29a60fe86fb27af8b073c328be680db7df007692b29d0ad1cde6a`.
- M: `main.cpp`, SHA256 `5581b3b00453a4d90b88f25c6e580ba44320f52f87deb7cb261d720349138ccd`. Only IPE discovery examined; HP ICC payload not incorporated.
- Upstream: https://sourceforge.net/projects/pcdtojpeg/ ; https://pcdtojpeg.sourceforge.io/Library.html ; GPL terms https://www.gnu.org/licenses/old-licenses/gpl-2.0.en.html .
- E: https://raw.githubusercontent.com/exiftool/exiftool/master/lib/Image/ExifTool/PhotoCD.pm ; licensing https://metacpan.org/release/EXIFTOOL/Image-ExifTool-13.36/view/lib/Image/ExifTool/PhotoCD.pm . Metadata factual corroboration, not independent evidence for all fields (E references P).
- Additional reference, not incorporated: https://android.googlesource.com/platform/external/ImageMagick/+/refs/heads/android13-qpr2-s5-release/coders/pcd.c ; https://imagemagick.org/script/license.php .

Copyright notice: primary source copyright 2009–2022 Sandy McGuffog and contributors. This derived reference is provided without warranty. GPL-2.0-only for the derived material, retaining original source notices. Include the GPL text with redistribution. No certification of patent, trademark, image-content or other third-party rights is provided.
