# FileViewer

A lightweight, terminal-based text editor inspired by classic DOS editors like Turbo Editor and MS-DOS Edit. Built with Go and the Charm ecosystem (BubbleTea, Lipgloss, Glamour).

## Features

- **Full-screen TUI** editor using BubbleTea
- **File operations** — Open, Save, Save As via a visual file picker
- **Text editing** — Insert, delete, backspace, newline, tab with full undo semantics
- **Cursor navigation** — Arrow keys, Home/End, Page Up/Down, word jump
- **Text selection** — Visual highlighting with Copy/Cut/Paste support
- **System clipboard** integration (Ctrl+C/T/V)
- **Menu bar** — File, Edit, Search, View, Help (Alt+letter or arrow keys)
- **Markdown preview** — Toggle live preview with Ctrl+P (uses Glamour renderer)
- **Line numbers** and **scrollbar**
- **Unsaved changes prompt** on exit
- **Double-Esc** to quick-quit

## Controls

| Key | Action |
|-----|--------|
| Arrow keys | Move cursor |
| Home / End | Line start / end |
| Page Up / Down | Scroll by page |
| Ctrl+Left/Right | Word jump |
| Ctrl+A | Select all |
| Ctrl+C | Copy selection |
| Ctrl+T | Cut selection |
| Ctrl+V | Paste |
| Ctrl+S | Save |
| Ctrl+O | Open file picker |
| Ctrl+P | Toggle Markdown preview |
| Ctrl+N | New file |
| Alt+letter | Open menu (F=File, E=Edit, S=Search, V=View, H=Help) |
| Esc | Close menu / Cancel |
| Double-Esc | Quit |

## Installation

### Prerequisites
- Go 1.21+

### Build from source

```bash
git clone https://github.com/tanaaz/FileViewer.git
cd FileViewer
go build -o fv .
```

### Run

```bash
./fv                    # open empty editor
./fv path/to/file.txt   # open specific file
```

## Architecture

FileViewer is a single Go package using the **BubbleTea Elm-pattern** architecture:

- `main.go` — Entry point, model struct, key event dispatch
- `editor.go` — Editor state, text buffer, cursor, selection, file I/O
- `view.go` — Rendering (menu bar, editor lines, cursor/selection highlight, overlays)
- `menus.go` — Menu definitions and action handlers
- `filepicker.go` — Visual file browser dialog
- `statusbar.go` — Bottom status bar (filename, line/col, modified indicator)
- `markdown.go` — Glamour markdown renderer setup

## Key Dependencies

- [BubbleTea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [Glamour](https://github.com/charmbracelet/glamour) — Markdown rendering
- [clipboard](https://github.com/atotto/clipboard) — System clipboard access

## License

MIT