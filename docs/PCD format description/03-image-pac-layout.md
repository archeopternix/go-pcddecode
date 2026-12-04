# 3. Image Pac layout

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
