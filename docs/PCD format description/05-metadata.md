# 5. Image metadata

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
