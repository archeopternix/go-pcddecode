# 10. Professional IPE extension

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
