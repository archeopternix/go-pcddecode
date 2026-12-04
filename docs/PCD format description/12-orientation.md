# 12. Orientation

P 2324–2353, 2557–2598. For source coordinate (x,y) in W×H, output coordinates:

| Flag | Output x,y | Output dimensions |
|---:|---|---|
| 0 | x,y | W,H |
| 1 | y,W−1−x | H,W |
| 2 | W−1−x,H−1−y | W,H |
| 3 | H−1−y,x | H,W |

Apply once. Preserve original orientation metadata separately from normalized output orientation.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
