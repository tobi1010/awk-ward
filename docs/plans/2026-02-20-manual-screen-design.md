# Manual Screen Design

**Date:** 2026-02-20
**Feature:** Dedicated browsable/searchable manual screen in the Bubble Tea TUI

---

## Goal

Add a `screenManual` to the TUI that lets users browse and search reference documentation for all supported modes (jq, awk, sed, regex) without leaving the app.

---

## Entry / Exit

- **Open:** Press `m` from any screen (mode-select, challenge, summary)
- **Close:** Press `esc` or `m` again — returns to the previous screen
- **Quit:** `ctrl+c` always quits the app

---

## Layout

```
┌─ text-tool-quiz manual ─────────────────────────────────────────────────┐
│ Mode: [jq] awk  sed  regex          Filter: ___________________         │
├──────────────────┬──────────────────────────────────────────────────────┤
│ > Identity (.)   │  Identity (.)                                        │
│   Pipe (|)       │  ─────────────────────────────────────────────────   │
│   Object Index   │  The simplest filter is "." — the identity operator. │
│   Array Index    │  It returns the input unchanged.                     │
│   Array Slice    │                                                      │
│   Array Iterator │    echo '{"name":"Jo"}' | jq '.'                    │
│   …              │    => {"name":"Jo"}                                  │
│                  │                                                      │
├──────────────────┴──────────────────────────────────────────────────────┤
│  ↑/↓ topic   tab mode   type to filter   pgup/pgdn ctrl+u/d scroll  esc back │
└─────────────────────────────────────────────────────────────────────────┘
```

- Left pane: ~30% width, scrollable topic list filtered in real time
- Right pane: ~70% width, `viewport` showing selected topic's full content
- Header row: active mode tabs + live filter input

---

## State added to `tuiModel`

```go
manMode    string          // active mode in manual ("jq", "awk", etc.)
manFilter  string          // current filter text
manTopics  []manual.Section // filtered topic list for manMode
manCursor  int             // index of selected topic
manInput   textinput.Model // filter text input
prevScreen screen          // screen to return to on close
```

---

## Behaviour

### Opening
- Set `prevScreen = m.screen`, then `m.screen = screenManual`
- `manMode` defaults to `m.mode` (the last active training mode); falls back to `"jq"` if no mode selected yet
- `manTopics` = all sections for `manMode` (unfiltered)
- `manCursor` = 0, `manInput` cleared and focused

### Filtering
- Every keystroke (printable char, backspace) updates `manFilter` and recomputes `manTopics` by calling `manual.Search(manMode, manFilter)` (or `ListAllForMode` when filter is empty)
- `manCursor` resets to 0 on each filter change

### Mode switching (`tab` / `shift+tab`)
- Cycles manMode through `["jq", "awk", "sed", "regex"]`
- Clears filter, reloads topics, resets cursor

### Key bindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move cursor up in topic list |
| `↓` / `j` | Move cursor down in topic list |
| `tab` | Switch to next mode |
| `shift+tab` | Switch to previous mode |
| `pgup` / `ctrl+u` | Scroll content pane up (half-page) |
| `pgdn` / `ctrl+d` | Scroll content pane down (half-page) |
| `esc` / `m` | Return to `prevScreen` |
| `ctrl+c` | Quit app |
| printable / backspace | Routed to filter `textinput` |

---

## Implementation notes

- Add `manual.AllForMode(mode string) []Section` helper that returns all sections for a mode (used when filter is empty, avoiding the keyword-match logic of `Search`)
- The content viewport is re-populated (`vp.SetContent`) whenever `manCursor` changes or mode/filter changes
- The topic list pane is rendered as a plain `strings.Builder` (no separate list component needed)
- `ctrl+u` / `ctrl+d` scroll by `vp.Height / 2` lines

---

## Files changed

| File | Change |
|------|--------|
| `ui/tui.go` | Add `screenManual`, manual state fields, `updateManual()`, `viewManual()` |
| `manual/manual.go` | Add `AllForMode(mode string) []Section` helper |
| `ui/tui_test.go` | Tests for manual screen open/close, filter, mode switch, cursor bounds |
