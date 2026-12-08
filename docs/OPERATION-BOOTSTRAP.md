# Operation Bootstrap — approved development roadmap

Human approval: conversation of 2026-12-08; designated working/testing branch operation-bootstrap.
Purpose: lightweight local-first cross-platform model-independent agentic coding harness, ultimately developing itself under optional runtime-assisted Operation CWAL V2. Portable CWAL remains independent. Preserve usable Go source, prefer deterministic operations, no mandatory cloud, human authority and evidence.
Research targets: configurable context, initially 20K total tokens, 8 GB VRAM-class inference hardware; not performance guarantees. No GPU requirement for harness itself.

## V0 — Verified foundation
- V0-01 verify actual checkout, branch, full HEAD, overlay and toolchain.
- V0-02 build existing source; V0-03 run tests, vet and coverage.
- V0-04 reconcile documentation; V0-05 identify reusable runtime; V0-06 choose single audit architecture; V0-07 reconcile governance; V0-08 measure baseline resources.
Gate: reproducible baseline, failures and environment recorded, no invented capability claims.

## V1 — Terminal execution engine
- V1-01 OS detection; 02 shell discovery; 03 PATH/executable discovery; 04 Linux shell; 05 PowerShell; 06 CMD; 07 working directory; 08 session environment.
- V1-09 structured executable/argv invocation; 10 stdout/stderr streaming; 11 exit/error capture; 12 timeout; 13 cancel/process-tree cleanup; 14 bounded output; 15 permission engine; 16 human approval; 17 persistent audit; 18 cross-platform regression.
Gate: real commands, exit codes, bounded output, cancellation, denied actions never execute. Shell strings not automatically safe; use explicit scoped approval or effective isolation. Common host tools include Git, grep/ripgrep, compilers, build systems and GRUB; sensitive system changes require separate authority.

## V2 — Text editing and deterministic utilities
- V2-01 evaluate proven editing engines; 02 patch benchmarks; 03 exact-match benchmarks; 04 select backend; 05 unified interface; 06 ambiguous-match rejection; 07 concurrent change detection; 08 encoding/newlines; 09 diff and safe rollback; 10 cross-platform tests.
- V2-11 identify recurring scripting; 12 bounded filesystem; 13 search; 14 JSON/CSV; 15 comparisons/hashes; 16 on-demand capability discovery; 17 benchmark against generated Python.
Gate: common read/search/edit/parse/compare operations succeed without temporary Python scripts; ambiguous edits do not mutate files; preserve human changes. Python remains supported. Avoid huge tool schemas.

## V3 — Standalone agentic coding
- V3-01 provider interface; 02 OpenAI-compatible adapter; 03 Ollama; 04 streaming; 05 tool-call parsing; 06 capabilities; 07 endpoint/model config; 08 errors/cancel.
- V3-09 sessions; 10 execution state machine; 11 routing; 12 tool result feedback; 13 multi-turn; 14 human intervention; 15 stop/completion; 16 end-to-end tests.
Gate: real local model fixes a reproducible bug with actual tool execution and independently verified acceptance, without CWAL. Basic bounds required before any agent loop.

## V4 — Efficiency, recovery and observability
- V4-01 repeated identical calls; 02 equivalent failures; 03 redundant verification; 04 configurable limits; 05 isolated counters; 06 explicit human recovery; 07 checkpointing; 08 regression.
- V4-09 capacity; 10 input/output accounting; 11 system/tool overhead; 12 dynamic tool definitions; 13 bounded results; 14 local artifact references; 15 fresh-session checkpoint; 16 benchmark.
- V4-17 event stream; 18 inference timing; 19 tokens/rate; 20 tool timing; 21 context telemetry; 22 guard telemetry; 23 CPU/RAM; 24 optional telemetry endpoint.
Gate: safe loop stop/recovery, actual budget enforcement and observed metrics; unavailable metrics not zero. 100 ms live consumer optional, never drives inference. 20K target measured, not assumed.

## V5 — Optional CWAL V2 runtime integration
- V5-01 authoritative contracts; 02 optional mode interface; 03 version detection; 04 bootstrap; 05 active work/handoff; 06 validation; 07 absent/malformed tests.
- V5-08 task transitions; 09 unique attempts; 10 failure accounting; 11 splitting; 12 checkpoints; 13 recovery; 14 single writer.
- V5-15 ICC discovery; 16 retrieval; 17 zoom/pan/trace; 18 Git baselines/overlay; 19 stale dependencies; 20 source fallback; 21 budget; 22 benchmark.
Gate: standalone remains independent; portable CWAL works elsewhere; no permission bypass, no implicit migration or competing state authority. Verify upstream contract before implementing adapter; optional extension interface considered during core work.

## V6 — Self-hosted development
- V6-01 disposable branch; 02 approved CWAL activation; 03 self-bootstrap; 04 docs task; 05 source task; 06 build/test; 07 independent verification; 08 authorized ICC/handoff; 09 interruption recovery; 10 multi-task mission.
Gate: OpenTerminal completes approved work on itself with independent evidence. Matched benchmark: OpenCode standalone / portable CWAL, OpenTerminal standalone / portable CWAL / assisted CWAL. Same model, starting source, settings and tasks; measure acceptance, tokens, reads, scripts, edit failures, time, memory, interventions; account for map maintenance.

## V7 — Distribution and optional expansion
- V7-01 Linux executable; 02 Windows executable; 03 config; 04 model selection; 05 permission profiles; 06 quick start; 07 optional daemon; 08 optional browser interface; 09 optional extensions; 10 release packaging.
Gate: portable tested artifacts; release/publication separately authorized. Optional UI, daemon, plugins and multi-agent features must not delay self-hosting.

## Governance
125 candidate objectives, not executable tasks until elaborated and promoted under CWAL V2. Only CURRENT executes. Significant progress handoff, unique attempts, default failure threshold 3 and max split depth 3, independent role gates. No automatic commit/push/merge, deployment, dependency install, destructive or privileged operations. Host capability and local overlay must be verified. All future versions are strategic backlog; current package limited to V0. Owner may authorize subsequent packages. Existing docs/roadmap.md is historical; this is the approved strategic roadmap.
