# V0 pre-PR review — correction scope
Reviewed remote revision: 0fffaf674c5c453b66498d535e150c02d33b82f3
Disposition: conditional pass for preservation on working branch; production merge on hold. Remote review of evidence is not independent execution. Developer-reported build/test/coverage are not independently certified.

## Required corrections
- F01/F03: reconcile legacy governance, host execution rule, roadmap/role vocabulary and installation provenance (V0-C01). Do not alter upstream version bundles. Preserve project safety constraints.
- F02: correct README and label architecture/tools/security/testing/contracts as design versus observed implementation (V0-C02). Retain the internal/audit selection as a future implementation decision, not a live capability. No audit wiring in this package.
- F04/F05/F06/F08: reconcile test counts using reproducible uncached test JSON output, distinguish top-level tests/subtests/placeholders, correct arithmetic and cross-reference original evidence, qualify cache sequence and RSS measurement, distinguish build/test from runtime. Use separate empty caches for genuinely cold measurements if rerun; no invented values. Verify actual source counts and capability matrix, including contradictory component totals (V0-C03).
- F07: distinguish active task records from archived definitions; retain original evidence and make archival/discovery unambiguous under STATE.md. Do not delete historical records merely because duplicated (V0-C04).
- F09/F10: review evidence for sensitive data and portability; keep host paths only as provenance, record tracked binary and stale hash as deferred hygiene unless separately approved; binary-size difference alone does not prove staleness (V0-C04).
- Reuse assessment: reconcile per-row classifications with totals and treat replacements/removals as proposals requiring specific justification; preserve useful code and package boundaries (V0-C04).
- Independent verifier must reproduce baseline build/test/vet/coverage with installed tools in a disposable environment, compare source and CWAL integrity, and assess corrected evidence. Developer stops at this boundary; no self-certification.

## Authority
Human request: "make correction cwal" following pre-PR review. Authorizes bounded V0 correction work and publication of the arming checkpoint to the designated working branch. No product implementation, V1 activation or production publication. Standing autonomous commit/push policy amendment was deferred by the human; do not change it here.
