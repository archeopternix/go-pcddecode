# Photo CD colour measurements

## Rendering contract

The [format reference](PCD%20format%20description/11-photoycc-color.md)
and [table data](PCD%20format%20description/photocd_reference_color_tables.json)
describe pcdDecode 1.0.17. See [NOTICE](../NOTICE). They establish integer
indices 0 through 1388 and direct table lookup. They do not establish an
independent Kodak highlight LUT, calibrated reference white or interpolation
rule for fractional indices. The default conversion keeps those integer rules.

[Kodak PCD 042, pages 4–6](https://scarse.sourceforge.net/docs/kodak/pcd-042.pdf#page=4)
provides additional context. Table 3 gives representative points for one
PIW monitor setup. At 100% reflectance it lists Y 182, neutral RGB code 247
and mapped code 223. At 200% it lists Y 255, RGB 347 and mapped code 255.
These are Kodak video codes. The decoder uses a different index scale.
The paper does not supply a complete LUT or prescribe interpolation between
the examples. No Kodak monitor curve is installed by this package.

The experimental mode uses a common gain on RGB. For a peak p above 0.8,
let d = p - 0.8 and map the peak to 0.8 + 0.2 d / (d + 0.2). Below the knee
the gain is one. The slope is continuous and positive. For example, an input
triple (1.2, 0.6, 0.3) becomes approximately (0.9333, 0.4667, 0.2333).
Ratios are preserved at this step. Subsequent transfer functions, adaptation
and clipping of negative channels may change them.

Standard conversion uses fractional PhotoYCC matrix results divided by
1388. This normalization sets the table boundary, with no assumption about
scene white. Linear interpolation between adjacent toLinearLight and
CCIR709tosRGB samples is an experimental choice. D50 mixing uses the
reference coefficients without integer truncation. Raw output skips those
tables. Profile conversion instead takes the provider's RGB directly with
reference white 1, and requires explicit confirmation of uncompressed
highlights. Integer output rounds once at the requested depth.

A numerical evaluation using the JSON tables for neutral Y codes 0 through
255 with C1=156 and C2=137 gave nondecreasing experimental 16-bit sRGB D65
output, one repeated step and a maximum step of 614. Normalized peaks of
1.00, 1.05, 1.10 and 1.20 yielded 59510, 60200, 60715 and 61519 respectively.
These are equation checks. The original scan peaked at raw index 1186.88
at 16Base. No pixel exceeded 1388. A display endpoint count alone cannot
detect raw clipping because the standard tables can map the last index
slightly below full scale.

Manual Base/16 measurements used temporary uniform patches with C1 156,
C2 200 and varying Y. All 24576 pixels exceeded 1388 in red. The raw peaks
agreed with and without the experimental curve. Red values below are 16-bit
sRGB D65 samples expressed on the 0–255 scale.

| Y | Raw peak | Standard red | Experimental red |
| ---: | ---: | ---: | ---: |
| 200 | 1547.50 | 254.81 | 236.81 |
| 220 | 1656.35 | 254.81 | 239.18 |
| 240 | 1765.20 | 254.81 | 240.98 |
| 255 | 1846.83 | 254.81 | 242.14 |

This demonstrates separation after compression. It does not establish
colour accuracy on a real bright subject.

## Paired sample

Local RawStudio files, identified by SHA-256, are excluded from this package.

- IMG0001.PCD  ddec4ad76f5d585e737c5a3722bfb2d1e291a18477dfea68d51a796230d7099f
- IMG0001.jpg  b2bec1d231a23120a4cbcb68939a082f934f3093ab14cd32c4521abe6d8dfa79

The PCD reports colour reversal and KODAK UNIVERSAL K14. Automatic selection
recommended pcd4050k. Automatic and explicit manual requests without a provider
reported the missing provider and reverted to standard rendering.

Use the README commands with the JPEG as reference and measure the JPEG
separately without levels. Both full frames are 512 by 768 at native Base,
with stored JPEG orientation and oriented PCD output. All 393216 pixels
are included. Original brightness correlation is 0.99858. Assume display
sRGB D65. Scale 16-bit channels by 1/257. Brightness is 0.299 R + 0.587 G +
0.114 B. Percentiles use nearest ranks on 256 rounded bins. Histogram
distance is half the sum of absolute normalized bin differences. Endpoint
counts include any channel at 0 or 255, including existing endpoints.

| Stage | P01 / P99 | Mean brightness | Mean R / G / B | R:B | Any black / white | Histogram distance |
| --- | --- | ---: | --- | ---: | --- | ---: |
| Standard | 0 / 156 | 84.90 | 100.85 / 81.43 / 60.89 | 1.656 | 71401 / 0 | 0.4463 |
| Experimental | 0 / 157 | 84.98 | 100.93 / 81.52 / 60.98 | 1.655 | 70424 / 0 | 0.4461 |
| Experimental + full | 0 / 242 | 128.19 | 153.74 / 122.55 / 90.21 | 1.704 | 100519 / 63774 | 0.4930 |
| Experimental + limited | 0 / 204 | 105.01 | 126.90 / 99.95 / 73.62 | 1.724 | 100144 / 67 | 0.2727 |
| JPEG | 1 / 208 | 106.44 | 130.47 / 100.51 / 73.96 | 1.764 | 35243 / 331 | 0 |

Full maps 11 and 159 to 0 and 255. Limited maps them to 1 and 207,
extrapolating before clipping to the display range. Both use gamma 1.
Limited comes closer to the JPEG histogram and mean, but both increase
black endpoints. These simulations do not establish universal preset values.

## Compatibility and remaining coverage

All 40 default sRGB D65 pixel digests matched commit 847a02f. The comparison
used the same source with temporary orientation codes 0 through 3, five
internal levels from Base/16 through 16Base, and 8- and 16-bit output.
The original orientation is 3. Requesting 64Base without a companion gave
a warning and returned 16Base. The following SHA-256 values cover the original
2048 by 3072 opaque, oriented NRGBA or big-endian NRGBA64 pixel buffer.

- 8 bits  508547ede74721d74a156f6c3b52a2c3076e62f43da1b6b158d1258118ec0b5b
- 16 bits  72a312666cbb193ae3c0f6f7563f65fc4887269c2535d85e8f0a28ef303eae01

No ICC engine or source profile was supplied. Profile-only output, profile
versions, real provider compression and row failures remain unverified.
Temporary header variants selected pcdcnycc for negative term 55, pcd4050e
for reversal term 312 and pcd4050k for reversal term 333. Term 517, generic
reversal, unknown medium and a negative with term 333 used standard output
with a warning. Monochrome medium 4 with term 97 used standard output without
a warning. These manual changes check selection only. Genuine additional
film stocks, monochrome and rotated 64Base still need scanner-authored files.
Preview/export parity, project reopening and final edited output require
RawStudio integration.
