# Proposal: TUI Optimization for Bubbletea v2

## Intent
Optimize the Gentle-AI TUI to fully leverage Bubbletea v2 features, including enhanced keyboard handling and improved Lipgloss rendering, while keeping configuration specs in sync with the current stack.

## Scope

### In Scope
- Enable `tea.WithKeyboardEnhancements()` in the main TUI program.
- Update `openspec/config.yaml` with correct versions of Bubbletea/Lipgloss.
- Refactor `Model.Update` in `internal/tui/model.go` to handle enhanced keyboard input (specifically for combinations like `Ctrl+Enter`).
- Polish `RenderABPreview` to ensure it looks premium with the new Lipgloss v2 improvements.

### Out of Scope
- Major architectural changes to the TUI state management (Signals/GPX-Store) beyond what's needed for the migration.
- Redesigning the entire UI from scratch.

## Approach
1.  **Enhancements**: Wrap `tea.NewProgram` with `tea.WithKeyboardEnhancements()`.
2.  **Config Sync**: Manually update `openspec/config.yaml`.
3.  **Input Handling**: Update `Model.Update` to use `KeyPressMsg.Code` for non-printable keys and combinations.
4.  **UI Polish**: Review rendering in `internal/tui/screens/` for alignment and spacing improvements.

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `internal/app/app.go` | Modified | Enable keyboard enhancements in NewProgram |
| `internal/tui/model.go` | Modified | Update keyboard input logic and view rendering |
| `openspec/config.yaml` | Modified | Update tech stack versions |
| `internal/tui/screens/` | Modified | Minor polish for premium look |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Keyboard breaking changes in some terminals | Low | `KeyPressMsg` fallback is robust in v2 |
| Test failures due to rendering changes | Med | Already updated golden files; will re-verify |

## Rollback Plan
Revert changes using `git checkout` for affected files. Re-run `go test -update` to restore old golden files if necessary.

## Dependencies
- `charm.land/bubbletea/v2`
- `charm.land/lipgloss/v2`

## Success Criteria
- [ ] Program runs with keyboard enhancements enabled.
- [ ] `Ctrl+Enter` works as expected in the Agent Builder prompt.
- [ ] All TUI tests pass.
- [ ] Config file accurately reflects the stack.
