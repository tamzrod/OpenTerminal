# Operation CWAL — version bootstrap

Default: **V2**. Explicit user selection `use CWAL v1` or `use CWAL v2` overrides the default for the session/package. A selection alone is not permission to implement. Unsupported or conflicting selections: stop and clarify. An existing unfinished package pins its version: resume that version unless the user authorizes a deliberate migration; never mix rules or overwrite unfinished work. Check relevant state before mutation or resume; ordinary read-only questions need no full state reconciliation. If both versions have unfinished work, resolve which package is intended before mutation.

Load only the selected router: [V1](versions/v1/AGENTS.md) or [V2](versions/v2/ROUTER.md). Resolve version-owned directives and templates within the selected version directory, not by searching for similarly named root files. For V1, existing target-repository runtime paths in its directives remain relative to the target repository root. V2 uses workflow/v2/ and the target ICC map. Project safety and explicit human restrictions always apply. Version selection changes workflow, not permissions. No automatic migration. Report selected version when initiating or resuming work.

When adopting in another repository, copy this selector and both version bundles, preserve the target project's authority rules, and configure host discovery of root AGENTS.md if necessary. This is an instruction framework, not a runtime enforcement engine.

## OpenTerminal adoption

On `operation-bootstrap`, the human-designated working and testing branch is `operation-bootstrap`, not the historical `openhands` branch. Preserve existing project safety restrictions; do not push, merge, or publish without explicit human authority. For CWAL work, the selected CWAL version's state and handoff are authoritative; legacy `.agent` task tracking is historical, not a competing active work package. Installation alone does not activate work. Production `main` remains human-controlled.
