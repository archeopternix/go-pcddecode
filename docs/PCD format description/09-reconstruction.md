# 9. Reconstruction

P 1970–2033, 3071–3114. Each refinement doubles both axes. With neighboring base samples a,b,c,d, produce 2×2 predictions `[a,(a+b+1)>>1; (a+c+1)>>1,(a+b+c+d+2)>>2]`. Repeat nearest boundary sample for b/c/d outside the base plane. Add the signed delta at each output position, saturate to 0..255. With no delta use prediction only. The GPL build uses four-pixel diagonal interpolation; non-GPL adaptive interpolation is excluded.

Order: Base → 4Base Y, chroma 2× prediction only → 16Base Y and chroma 2× with available deltas → 64Base Y and chroma 2× with IPE deltas. Then interpolate chroma to output Y dimensions. A missing chroma refinement is not automatically a monochrome image; lower-resolution chroma may still be valid. True monochrome neutralizes C1/C2 contributions. No generic image resize substitutes for signed-delta reconstruction. R: keep last fully valid level until next level has passed coverage checks.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
