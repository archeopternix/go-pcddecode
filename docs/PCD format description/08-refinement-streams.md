# 8. Compressed refinement streams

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
