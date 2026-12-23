# Kodak Photo CD colour development plan

**Status** — Decoder features implemented. [Validation results](colour-validation.md)
cover the standard and experimental renderers. ICC and RawStudio checks remain open.

## Goal

Use film metadata to select a suitable PhotoYCC source profile and preserve detail above reference white through RGB conversion. Keep the decoder pure Go and dependency-free. Preserve existing output for callers using default options.

## 1. Identify the film

Review the format references in [PCD format description](PCD%20format%20description/) and the provenance in [NOTICE](../NOTICE). Trace how header and SBA data populate Metadata in header.go, metadata.go and film.go. Use Medium, Film, FilmTermNumber, ProductCode and GenerationCode where reliable. Treat missing or ambiguous identifiers as unknown.

| Source | Preferred ICC profile | Alternative |
| --- | --- | --- |
| Colour negative | pcdcnycc (Kodak PhotoCD Color Negative 3.0) | Standard conversion |
| Ektachrome slide | pcd4050e | pcdekycc |
| Kodachrome slide | pcd4050k | pcdkoycc |
| Unknown or ambiguous | Standard PhotoYCC conversion | Manual override |

Confirm profile compatibility with the scanner and input encoding before use. A generic slide label alone cannot distinguish Ektachrome from Kodachrome. Preserve the existing monochrome path.

## 2. Add an optional source transform

- Resolve an explicit caller selection first, then automatic selection when enabled. Allow callers to request the existing conversion explicitly.
- In color.go, provide a caller-supplied transform access to reconstructed PhotoYCC rows after chroma interpolation and before RGB conversion or clipping. RawRGB already contains RGB samples.
- Document component order, offsets, numerical range, row lifetime, output colour space, white point and precision. Preserve orientation, native resolution, cancellation and 64Base companion handling.
- Let RawStudio supply the ICC engine and profile files. Interpret the samples with the source profile as part of conversion to working RGB. Avoid applying the existing RGB conversion again.
- Report detected film, selected profile, effective transform and fallback reason in the result. If no compatible profile is available, warn and use the standard conversion. Never mix transforms across rows after a failure.
- Verify profile redistribution rights before bundling any files.

## 3. Preserve highlights

Inspect color.go and tables.go for existing range limits and tone mapping. Locate the Kodak highlight lookup table or documented transfer function in the format references. Record its source, input domain, reference white and interpolation rules before implementation.

1. Retain values above 100% white through the relevant stage of conversion. Use sufficient intermediate range and precision for 16-bit output.
2. Apply the highlight LUT in its documented domain before any operation that clips extended values. If the ICC transform already compresses highlights, skip the separate LUT.
3. Quantize only at final output. Verify smooth neutral ramps, highlight separation and colour stability in bright saturated regions.

If the Kodak table cannot be verified, document that limitation and keep any experimental curve explicitly opt-in.

## 4. Integrate with RawStudio

Show detected film, effective profile and warnings in Image Info. Persist overrides, profile identity and highlight settings with the project. Use the same conversion for previews and exports. Keep older projects on their original rendering path.

Apply the following editable restoration preset in RawStudio after conversion to working RGB. Values use an 8-bit display scale. Keep processing at full precision.

| Levels control | Starting value |
| --- | ---: |
| Input black | 11 |
| Input gamma | 1.0 |
| Input white | 159 |
| Output black | 0 |
| Output white | 255 |

Compare this full-range stretch with a linear mapping of 11 to 1 and 159 to 207. The latter has an estimated mean brightness of 103 for the example image. The full-range stretch can clip both tails. Offer image-specific percentile levels separately.

If the stone still looks flat, try a gentle S-curve that deepens shadows and lifts highlights. To warm midtones, slightly increase red or reduce blue. Check neutral areas and highlight clipping after each change.

## 5. Validate against the reference

Use the same crop, orientation, colour space, brightness definition and pixel selection for each measurement. Record the original, profile-only, highlight-corrected and final results. Compare histograms, mean RGB values and clipped pixel counts.

| Metric | Edited sample | Reference |
| --- | ---: | ---: |
| 1st percentile | 11 | 1 |
| 99th percentile | 159 | 207 |
| Mean brightness | Unknown | 105 |
| Mean red / mean blue | 1.61 | 1.77 |

These approximate targets describe one image. Recompute them from the paired files before tuning the preset.

## Completion checklist

- [x] Verify metadata selection on a K-14 scan and header variants for negatives, E-6, K-14, ambiguous, unknown and monochrome sources.
- [x] Confirm automatic and manual selection report fallback when no provider is available.
- [ ] Confirm successful and incompatible profiles, row failures and automatic alternatives with an ICC provider.
- [x] Verify extended raw values and highlight separation on synthetic bright patches.
- [ ] Verify single compression with actual ICC output and a bright scanner-authored image.
- [x] Compare default decoder output with the previous version at both output depths across five internal levels and four orientations.
- [ ] Confirm matching preview and export rendering, including reopened projects and rotated 64Base sources.
- [x] Record paired sample measurements, table provenance and remaining limitations.
- [ ] Record ICC profile identities, profile-only and final RawStudio measurements.
