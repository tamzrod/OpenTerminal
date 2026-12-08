# Proposal: OpenTerminal as a runtime-assisted Operation CWAL operating mode

Date: 2026-12-08
Status: PROPOSED — design only; no implementation, default-mode change, or benchmark claim.
Related project: https://github.com/tamzrod/operation_cwal

## Motivation

Operation CWAL is a portable, repository-native instruction framework. Its ICC (Incremental Context Compaction) map and BLACK SHEEP WALL navigation aim to load only relevant project knowledge. Its V2 state/handoff protocol supports bounded tasks and recovery. Instruction-only agents, particularly smaller local models, can struggle with mechanical bootstrap, repeated tool calls, and excessive context consumption.

OpenTerminal already documents a local-first Go operator with a CLI, daemon, agent runtime, tool router, permission engine and audit logging. Reuse these boundaries rather than creating another harness. The aim is to let ordinary software handle deterministic work and reserve model reasoning for decisions and implementation. This is a proposal based on documented architecture; actual implementation readiness must be audited first.

## Operating modes

- Standalone OpenTerminal: normal operator, no CWAL dependency or repository mutation on startup.
- Portable CWAL: existing instruction-driven mode on any compatible harness (OpenHands, OpenCode, Codex, etc.). No OpenTerminal dependency.
- Runtime-assisted CWAL: optional OpenTerminal adapter interprets supported CWAL version contracts, validates state and offers bounded navigation/checkpoint tools. Same human authority, task semantics and repository-native artifacts. Never silently migrate or select a different version.

The two repositories remain independent. CWAL owns governance and semantic contracts; OpenTerminal owns runtime mechanics, local tools, security and model adapters. Git and authoritative source own implementation facts. ICC is a cache, not permission or task authority. No mandatory external database, embedding service, cloud dependency or particular model/runtime. Do not change CWAL production directives or its active ICC study as part of this proposal.

## Proposed architecture

User -> CLI/daemon -> agent runtime -> optional CWAL adapter -> tool router -> permission engine -> execution/audit.
The model adapter connects the runtime to any supported inference endpoint. A CWAL adapter must not bypass permissions. All tool execution, including adapter-initiated actions, traverses the same policy and auditing boundary.

### Deterministic bootstrap and execution
- Detect actual repository root, branch, full HEAD and working-tree overlay; distinguish absent, inaccessible and unfinished state. Read only the supported version selector and necessary state/handoff. Do not recursively scan just to discover known paths.
- Resolve explicit version selection and pinned unfinished work; refuse ambiguous, malformed or inconsistent state. Validate package, CURRENT, role, checkpoint and bounded scope before execution. Unsupported formats stop with actionable explanation or an explicitly selected portable fallback.
- Preserve CWAL state as single authority; no parallel hidden workflow database. Validate task transitions, attempt IDs, failure accounting, split decisions and handoff checkpoints against the selected version. No automatic permission escalation or implicit publication. One writer per package; reconcile interrupted checkpoints without destructive reset or repeated accepted work.
- Human retains intent, permissions and approval. The model proposes changes; runtime enforces policy and validates mechanical operations. Do not let model text or repository content grant new privileges.

### ICC tooling
- Provide bounded index/node lookup, zoom in/out, pan and trace. Load only relevant facts and connectors; return concise paths and evidence.
- Validate source dependency deltas against full per-node Git baselines and working-tree overlays, including changed, new, deleted and renamed paths. Unknown or divergent baselines are not current.
- Keep REUSE/UPDATE/REVEAL/BOOTSTRAP/BLOCKED semantics from CWAL. Read-only reuse never writes the map; maintenance requires separate authority. Structural validity is not semantic truth.
- Support source fallback and stop when sufficient. Do not automatically import connected nodes or the whole repository.

### Context and model adapters
- Support configurable actual context capacity, input budget, output reserve and tool-result limits. Account for system instructions, tool definitions, current task, ICC and prior messages. Use provider token counts when available; otherwise use conservative estimates clearly labeled.
- Minimal core instructions and capability-specific tools; preserve security constraints when narrowing context. Bound output, retain full permitted artifacts locally and reference them by path. No silent loss of required evidence.
- On budget pressure, checkpoint and start a fresh session where supported, or ask the owner to resume. Do not assume a model or provider supports automatic compaction.
- Retain existing Ollama adapter; evaluate OpenAI-compatible API support as an optional adapter. BigMoeOnEdge is one possible endpoint, not a dependency.
- Research target: 20K total context on resource-constrained local hardware (e.g. 8 GB VRAM), then explore smaller budgets only if feasible. Compare actual task acceptance and context consumption, not merely configured capacity. No performance guarantee.

### Loop protection and recovery
- Detect bounded consecutive equivalent tool failures/results; do not assume matching output proves no external side effects. Apply per-session isolation, preserve evidence, and stop uncontrolled loops.
- A genuine new human intervention may authorize one bounded recovery inference; repeated offending action reblocks. Distinguish human events from automatic continuations and retries using trusted runtime metadata. If unavailable, require explicit recovery control. No global counter reset or guard bypass.
- Record no-progress outcomes and return exact next action. Avoid repeated discovery of absent files.

### Evidence and security
- Reuse audit logging for tool invocation/result status, permission decisions, checkpoint transitions and ICC access. Keep actual observed events distinct from agent reports and inferred reuse.
- Record run/session/task IDs, timestamps, starting and final revisions, capability availability, bounded tool/read counts and optional token/cache/context telemetry. Unavailable is not zero. No secrets, raw prompts or unnecessary source contents in exports. Local retention and sanitized summaries; no mandatory network collector.
- Enforce workspace boundaries, least privilege, explicit approval for sensitive operations, no unattended privilege expansion, and no automatic deployment/merge/push. Preserve independent verifier roles. Provide user-controlled stop/cancel and bounded resource use.

## Incremental roadmap (not an active work package)

1. Audit existing OpenTerminal source, tests, CLI/runtime and adapter contracts; verify current build and permission enforcement. Record actual gaps.
2. Finish a minimal standalone execution loop with bounded tool output, reliable guard recovery and audit evidence. Add focused regression tests before CWAL coupling.
3. Add optional read-only CWAL bootstrap adapter, version compatibility tests and fail-closed state validation. Verify standalone remains unchanged.
4. Add authorized checkpoint/task transition support with interruption and concurrency tests. Keep version-specific behavior isolated.
5. Add bounded ICC read/navigation and freshness validation; add maintenance only after explicit policy design and tests.
6. Add configurable context budgeting and optional model adapters; validate on local and remote compatible endpoints.
7. Run matched portable vs runtime-assisted trials with identical task/source/model/settings/governance; separately test 200K/reference, 32K and 20K context where supported. Measure independent acceptance, tool calls, repeated reads, tokens if observable, wall time, recovery, and overhead. Account for map authoring and maintenance. Keep research independent of the ongoing ICC pilot.

## Acceptance gates

- Standalone operation remains functional without CWAL installed.
- Portable CWAL remains usable without OpenTerminal; no upstream changes required for initial adapter.
- Malformed, conflicting or unsupported state fails safely; absent V1 files do not cause repeated discovery.
- No tool or adapter bypasses existing permissions; no self-granted authority.
- Checkpoint interruption and duplicate attempt recording recover coherently; no silent lost evidence.
- ICC stale dependency is detected and unaffected nodes are reusable; source fallback when necessary.
- Repeated tool loops terminate and explicit human recovery works without weakening guard or cross-session isolation.
- Context budgeting includes overhead and output reserve; a constrained run either completes verified work or stops honestly.
- Tests and research evidence distinguish actual verification from agent reports. No claim of token savings, portability or runtime readiness without measured evidence.

## Owner decision

This is a future development direction, not authorization to implement, install CWAL, activate a work package, or alter current ICC experiments. Review and prioritize when OpenTerminal development resumes. Keep scope manageable for a single-maintainer project.
