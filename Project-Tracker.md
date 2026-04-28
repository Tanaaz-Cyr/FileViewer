# Project Tracker — FileViewer

## Project Overview

| Field | Detail |
|---|---|
| **Name** | FileViewer (Terminal Text Editor) |
| **Description** | DOS Edit–style TUI text editor built in Go using the Charm stack |
| **Language** | Go 1.25.1 |
| **Module** | `fileviewer` |
| **Key Dependencies** | BubbleTea v1.3.10, Lipgloss v1.1.1, Glamour v1.0.0, clipboard v0.1.4 |

---

## Source Files

| File | Purpose |
|---|---|
| `main.go` | Entry point, model struct, BubbleTea Init/Update/View, key dispatch |
| `editor.go` | Editor struct, text buffer, cursor, selection, file I/O, text manipulation |
| `view.go` | All rendering — menu bar, editor lines, cursor/selection highlight, scrollbar, dropdowns |
| `menus.go` | Menu definitions (File, Edit, Search, View, Help) and action handlers |
| `filepicker.go` | Visual file browser dialog |
| `statusbar.go` | Bottom status bar (filename, line/col, modified indicator, help text) |
| `markdown.go` | Glamour markdown renderer setup and `RenderMarkdown()` |
| `test.md` | Sample markdown for testing preview mode |

---

## Feature Status

### Completed

- [x] Full-screen TUI editor (BubbleTea + Lipgloss)
- [x] File Open / Save / Save As with visual file picker
- [x] Text editing — insert, delete, backspace, newline, tab (4 spaces)
- [x] Cursor movement — arrows, Home/End, Page Up/Down, word jump
- [x] Text selection with visual highlighting
- [x] Copy / Cut / Paste (Ctrl+C / Ctrl+T / Ctrl+V) with system clipboard
- [x] Line numbers (toggleable)
- [x] Scrollbar
- [x] Dropdown menu bar (File, Edit, Search, View, Help) — Alt+letter, arrows, Enter
- [x] Markdown preview mode (Ctrl+P toggle)
- [x] Exit prompt with unsaved-changes confirmation
- [x] Double-Esc to quit

### Not Yet Implemented

- [ ] **Find** — search dialog and text search
- [ ] **Find Next** — repeat last search
- [ ] **Replace** — find-and-replace dialog
- [ ] **Go To Line** — jump to a specific line number

### No Infrastructure

- [ ] Version control (no `.git` initialized)
- [ ] Tests (`_test.go` files)
- [ ] README / documentation
- [ ] CI/CD pipeline
- [ ] Build scripts / Makefile

---

## Architecture Notes

- **Single Go package** — all source files live in the project root, no `internal/` or `pkg/` packages.
- **BubbleTea Elm pattern** — `model` struct holds all state, `Update()` handles messages/events, `View()` renders output.
- **Mode-driven interaction** — the `model` has mode fields (`showMenu`, `showFilePicker`, `markdownMode`, `showExitPrompt`, etc.) that control which key handlers and views are active.
- **Menu actions** dispatch through `menus.go` handlers which mutate model state or show status messages.
- **Search stubs** in `menus.go` currently display "(not yet implemented)" status messages and do nothing functional.

---

## Change Log

| Date | Change |
|---|---|
| 2026-04-28 | Project tracker created |