# 13. Implementation safeguards and unresolved issues

R: use bounded ReaderAt sections, checked uint64/int64 arithmetic, exact reads, context cancellation, explicit allocation limits, deterministic warning codes, and per-call state. Validate dimensions before allocation; avoid unsafe structs and trust no embedded file path. Do not reuse stale bytes from short reads. Ensure error recovery cannot loop indefinitely. Reject unsupported audio/overview forms. No PNG or disc-discovery code belongs in decoder core.

Known source review issues to investigate: two-bit compression class mask; first header checks versus overview support; short sector reads; return values of readPCDDeltas ignored by some callers; missing chroma and malformed plane index cases; IPE group boundary and partial final sector handling; no independent verification of line pointer tables or EPT. These are inspection findings, not demonstrated failures on real discs. Do not blindly replicate them. Original C++ LUT values are exact reference inputs, not verified Kodak normative values.

---
Part of Kodak Photo CD Open Format Reference v1.0. Derived from pcdDecode v1.0.17, copyright 2009–2022 Sandy McGuffog and contributors. SPDX-License-Identifier: GPL-2.0-only. See [source ledger](15-source-ledger.md) and [license](LICENSE). Section numbers refer to the full reference.
