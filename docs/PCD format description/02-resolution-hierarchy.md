# 2. Data representation and resolution hierarchy

All multi-byte numbers decoded by P's getPCD16/getPCD32 are unsigned big-endian unless otherwise stated. The logical sector is 2048 bytes. Offsets in sector units are multiplied by 2048; IPE table offsets are byte offsets. Source planes are unsigned 8-bit samples; refinement symbols are signed two's-complement 8-bit differences. Dimensions below are before orientation correction.

| Level | Y width × height | Native chroma information | Storage |
|---|---|---|---|
| Base/16 | 192 × 128 | 96 × 64 each | absolute |
| Base/4 | 384 × 256 | 192 × 128 each | absolute |
| Base | 768 × 512 | 384 × 256 each | absolute |
| 4Base | 1536 × 1024 | no new chroma; Base chroma retained in information terms | Y refinement |
| 16Base | 3072 × 2048 | 1536 × 1024 each | Y and optional chroma refinement |
| 64Base | 6144 × 4096 | 3072 × 2048 each | external Y and optional chroma refinement |

P 245–259, 2441–2496, 3071–3114, 3372–3560; H 130–137. Intermediate buffers can be larger than native information: P expands chroma at 4Base despite the absence of chroma deltas. Do not equate stored information with reconstructed buffer dimensions.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
