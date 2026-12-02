# PLAN

Prior completions: [log](docs/PLAN_LOG.md). Acceptance criteria, alternatives, and holds: [context](docs/plan_context/legacy-plan.md).

## Favorite authorization

- [ ] Reproduce the track-read 403 with a failing client fixture, make authenticated favorite mutation independent of that read, and verify confirmed Player feedback (context: docs/plan_context/legacy-plan.md).
- [ ] Resolve the visible-browser mutation adapter and DataDome challenge, or obtain an explicit decision to keep mutation browser-only; owner: project agent; next step: recover adapter requirements before implementation (context: docs/plan_context/legacy-plan.md).

## Held pending explicit reprioritization

- [ ] Resume reusable text input only after the recorded budget hold is lifted; choose the implementation and focus behavior, then satisfy the preserved editing/rendering criteria (context: docs/plan_context/legacy-plan.md).
- [ ] Resume deterministic virtual-terminal interaction tests with the held text-input work; compare supported APIs and implement the selected harness (context: docs/plan_context/legacy-plan.md).
- [ ] Resume the Bubble Tea capability audit with the held input work; retain the current pin until an upgrade has demonstrated benefit (context: docs/plan_context/legacy-plan.md).
- [ ] Implement personal-library filters after the input-control decision, preserving original collection indices, navigation, playback, and filter-clear behavior (context: docs/plan_context/legacy-plan.md).

## Recent completion

- [x] Correct the CI badge to sctui_go and verify exact equality with the canonical guide; publication and exact-commit CI results accompany the inbox reply (done 2026-12-02 17:49 EST).
- [x] Resolve the repository identity warning: both GitHub names resolve to fork ID 1292609519, and audited commit ace3fa6 is an ancestor of d7d484e (done 2026-12-02 17:47 EST).
- [x] Retire 141 completed entries, preserve all remaining acceptance criteria and holds, and remove the recurring test-before-commit rule from the feature backlog (done 2026-12-02 17:48 EST).
