# 4. Identification and attributes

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
