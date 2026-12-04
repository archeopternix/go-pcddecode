# 11. PhotoYCC to RGB: reference numerical behavior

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

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
