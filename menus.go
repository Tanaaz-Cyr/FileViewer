package main

// MenuItem is a single entry in a dropdown menu.
type MenuItem struct {
	Label   string // display text
	Key     string // shortcut shown on right, e.g. "Ctrl+S"
	Handler func(e *Editor) teaCmd
}

// Menu is a top-level dropdown menu.
type Menu struct {
	Label string
	Items []MenuItem
}

// teaCmd represents an optional bubbletea command returned from a menu action.
type teaCmd int

const (
	cmdNone teaCmd = iota
	cmdQuit
)

// Menu bar state.
type MenuBarState struct {
	Open       bool // dropdown visible
	ActiveMenu int  // which top-level menu (0..n-1)
	ActiveItem int  // highlighted item in dropdown
}

func (m *MenuBarState) Close() {
	m.Open = false
	m.ActiveMenu = -1
	m.ActiveItem = -1
}

func (m *MenuBarState) OpenMenu(idx int) {
	m.Open = true
	m.ActiveMenu = idx
	m.ActiveItem = 0
}

// Define all menus.
var Menus = []Menu{
	{
		Label: " File ",
		Items: []MenuItem{
			{Label: "New", Key: "Ctrl+N", Handler: actionNew},
			{Label: "Open...", Key: "Ctrl+O", Handler: actionOpen},
			{Label: "Save", Key: "Ctrl+S", Handler: actionSave},
			{Label: "Save As...", Key: "", Handler: actionSaveAs},
			{Label: "────────────────────", Key: "", Handler: nil}, // separator
			{Label: "Exit", Key: "Esc x2", Handler: actionExit},
		},
	},
	{
		Label: " Edit ",
		Items: []MenuItem{
			{Label: "Cut", Key: "Ctrl+T", Handler: actionCut},
			{Label: "Copy", Key: "Ctrl+C", Handler: actionCopy},
			{Label: "Paste", Key: "Ctrl+V", Handler: actionPaste},
			{Label: "Select All", Key: "", Handler: actionSelectAll},
		},
	},
	{
		Label: " Search ",
		Items: []MenuItem{
			{Label: "Find...", Key: "", Handler: actionFind},
			{Label: "Find Next", Key: "", Handler: actionFindNext},
			{Label: "Replace...", Key: "", Handler: actionReplace},
			{Label: "Go To Line...", Key: "", Handler: actionGoToLine},
		},
	},
	{
		Label: " View ",
		Items: []MenuItem{
			{Label: "Markdown Preview", Key: "Ctrl+P", Handler: actionTogglePreview},
			{Label: "Toggle Line Numbers", Key: "", Handler: actionToggleLineNums},
		},
	},
	{
		Label: " Help ",
		Items: []MenuItem{
			{Label: "Shortcuts", Key: "", Handler: actionShortcuts},
			{Label: "About", Key: "", Handler: actionAbout},
		},
	},
}

// --- Menu action handlers ---

func actionNew(e *Editor) teaCmd {
	e.lines = []string{""}
	e.cursorRow = 0
	e.cursorCol = 0
	e.filename = ""
	e.modified = false
	e.scrollRow = 0
	e.scrollCol = 0
	e.ClearSelection()
	e.markdownMode = false
	return cmdNone
}

func actionOpen(e *Editor) teaCmd {
	e.openPrompt = true
	e.openInput = ""
	e.markdownMode = false
	return cmdNone
}

func actionSave(e *Editor) teaCmd {
	if e.filename == "" {
		e.openPrompt = true
		e.openInput = ""
		e.statusMsg = "Enter filename to save"
		return cmdNone
	}
	if err := e.SaveFile(); err != nil {
		e.statusMsg = "Save error: " + err.Error()
	}
	return cmdNone
}

func actionSaveAs(e *Editor) teaCmd {
	e.openPrompt = true
	e.openInput = ""
	e.statusMsg = "Save as: enter filename"
	return cmdNone
}

func actionExit(e *Editor) teaCmd {
	if e.modified {
		e.exitPrompt = true
		return cmdNone
	}
	return cmdQuit
}

func actionCut(e *Editor) teaCmd {
	if e.HasSelection() {
		e.CutSelection()
	}
	return cmdNone
}

func actionCopy(e *Editor) teaCmd {
	if e.HasSelection() {
		e.CopySelection()
	}
	return cmdNone
}

func actionPaste(e *Editor) teaCmd {
	e.Paste()
	return cmdNone
}

func actionSelectAll(e *Editor) teaCmd {
	e.selAnchor = &Position{Row: 0, Col: 0}
	e.cursorRow = len(e.lines) - 1
	e.cursorCol = e.lineLen(e.cursorRow)
	return cmdNone
}

func actionFind(e *Editor) teaCmd {
	e.statusMsg = "Find: (not yet implemented)"
	return cmdNone
}

func actionFindNext(e *Editor) teaCmd {
	e.statusMsg = "Find Next: (not yet implemented)"
	return cmdNone
}

func actionReplace(e *Editor) teaCmd {
	e.statusMsg = "Replace: (not yet implemented)"
	return cmdNone
}

func actionGoToLine(e *Editor) teaCmd {
	e.statusMsg = "Go To Line: (not yet implemented)"
	return cmdNone
}

func actionTogglePreview(e *Editor) teaCmd {
	e.markdownMode = !e.markdownMode
	e.ClearSelection()
	return cmdNone
}

func actionToggleLineNums(e *Editor) teaCmd {
	e.showLineNums = !e.showLineNums
	return cmdNone
}

func actionShortcuts(e *Editor) teaCmd {
	e.statusMsg = "Alt+F=File  Alt+E=Edit  Alt+S=Search  Alt+V=View  Alt+H=Help  F10=Menu  Esc=Exit"
	return cmdNone
}

func actionAbout(e *Editor) teaCmd {
	e.statusMsg = "Terminal Text Editor v1.0 — DOS Edit style TUI in Go"
	return cmdNone
}
