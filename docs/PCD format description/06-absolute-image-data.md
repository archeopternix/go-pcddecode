# 6. Absolute image data

At each uncompressed ICD offset read H/2 groups. Each group consists of W bytes Y row 2r, W bytes Y row 2r+1, W/2 bytes C1 row r, W/2 bytes C2 row r. No extra padding within this group. Allocate Y=W×H, each chroma=W×H/4. Total bytes = 3WH/2: 36864, 147456, 589824 respectively. Check all reads exactly; no silent zero filling. P 2441–2496.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
