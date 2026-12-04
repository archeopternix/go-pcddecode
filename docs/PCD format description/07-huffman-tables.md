# 7. Huffman code tables

P 1590–1830. HCT entry count byte encodes N−1, N=1..256. Immediately following are N entries of four bytes: bit length minus one (0..15), two-byte big-endian left-aligned codeword, decoded symbol byte. A table occupies 1+4N bytes. 4Base reads one table in one sector; 16Base and IPE color streams use three tables in two sectors; monochrome uses one table. Tables are sequential. P copies the preceding table when a subsequent table has fewer than four entries; this is a compatibility heuristic, not a proven format rule. EPT descriptor follows the entries; semantics beyond P's comment are unverified.

Build a 65536-entry prefix lookup per plane: each valid length L expands to 2^(16−L) entries sharing its prefix. Keep symbol and consumed bit length, mark gaps invalid. R: validate alignment, prefix conflicts, bounds, truncation and table count. Read MSB-first; never consume nonexistent bytes at EOF. Symbols remain bytes until interpreted as signed deltas.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
