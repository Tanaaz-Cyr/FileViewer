package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	editor         *Editor
	lastEscAt      time.Time
	doubleEscTimer *time.Timer
}

func (m model) Init() tea.Cmd {
	return tea.EnterAltScreen
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.editor.width = msg.Width
		m.editor.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case clearEscMsg:
		m.editor.escPressed = false
		return m, nil
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor
	if e.exitPrompt {
		return m.handleExitPrompt(msg)
	}
	if e.openPrompt {
		return m.handleOpenPrompt(msg)
	}
	if e.filePicker.Active {
		return m.handleFilePickerKeys(msg)
	}
	if e.menuBar.Open {
		return m.handleMenuKeys(msg)
	}
	if e.markdownMode {
		return m.handleMarkdownKeys(msg)
	}
	return m.handleEditKeys(msg)
}

// --- Exit prompt ---

func (m model) handleExitPrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor
	switch msg.String() {
	case "y", "Y":
		if e.modified {
			if e.filename == "" {
				e.exitPrompt = false
				e.openPrompt = true
				e.openInput = ""
				e.statusMsg = "Enter filename to save before exit"
				return m, nil
			}
			if err := e.SaveFile(); err != nil {
				e.statusMsg = "Save failed: " + err.Error()
				e.exitPrompt = false
				return m, nil
			}
		}
		return m, tea.Quit
	case "n", "N":
		return m, tea.Quit
	case "esc":
		e.exitPrompt = false
		e.escPressed = false
	}
	return m, nil
}

// --- Open prompt (text input) ---

func (m model) handleOpenPrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor
	switch msg.Type {
	case tea.KeyEnter:
		path := e.openInput
		e.openPrompt = false
		e.openInput = ""
		if path != "" {
			saveAs := e.statusMsg != "" && len(e.statusMsg) >= 4 && e.statusMsg[:4] == "Save"
			if saveAs {
				if err := e.SaveFileAs(path); err != nil {
					e.statusMsg = "Error: " + err.Error()
				} else {
					e.statusMsg = ""
				}
			} else {
				if err := e.LoadFile(path); err != nil {
					e.statusMsg = "Error: " + err.Error()
				} else {
					e.statusMsg = ""
				}
			}
		}
		return m, nil
	case tea.KeyEsc:
		e.openPrompt = false
		e.openInput = ""
		return m, nil
	case tea.KeyBackspace:
		runes := []rune(e.openInput)
		if len(runes) > 0 {
			e.openInput = string(runes[:len(runes)-1])
		}
		return m, nil
	case tea.KeyRunes:
		e.openInput += string(msg.Runes)
	}
	return m, nil
}

// --- File picker keys ---

func (m model) handleFilePickerKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor
	fp := &e.filePicker

	switch msg.Type {
	case tea.KeyEsc:
		fp.Cancel()
		return m, nil

	case tea.KeyUp:
		fp.MoveCursor(-1)
		return m, nil
	case tea.KeyDown:
		fp.MoveCursor(1)
		return m, nil

	case tea.KeyEnter:
		selected := fp.Enter()
		if selected != "" {
			// Load the selected file
			if err := e.LoadFile(selected); err != nil {
				e.statusMsg = "Error: " + err.Error()
			}
		}
		return m, nil

	case tea.KeyBackspace:
		fp.GoToParent()
		return m, nil

	case tea.KeyRunes:
		// Allow typing to filter or for jumping to entries by first letter
		if len(msg.Runes) == 1 {
			r := msg.Runes[0]
			// Skip control characters
			if r >= 32 {
				// Jump to next entry starting with this letter
				for i := fp.Cursor + 1; i < len(fp.Entries); i++ {
					name := strings.TrimSuffix(fp.Entries[i].Name, "/")
					entryRunes := []rune(strings.ToLower(name))
					if len(entryRunes) > 0 && entryRunes[0] == r || entryRunes[0] == r-32 {
						fp.Cursor = i
						return m, nil
					}
				}
				// Wrap around
				for i := 0; i < fp.Cursor; i++ {
					name := strings.TrimSuffix(fp.Entries[i].Name, "/")
					entryRunes := []rune(strings.ToLower(name))
					if len(entryRunes) > 0 && entryRunes[0] == r || entryRunes[0] == r-32 {
						fp.Cursor = i
						return m, nil
					}
				}
			}
		}
	}

	// Check for global Ctrl combos in file picker
	s := msg.String()
	switch s {
	case "ctrl+s":
		if e.filename != "" {
			e.SaveFile()
		}
		return m, nil
	}

	return m, nil
}

// --- Menu navigation ---

func (m model) handleMenuKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor
	mb := &e.menuBar

	s := msg.String()

	switch msg.Type {
	case tea.KeyEsc:
		mb.Close()
		return m, nil

	case tea.KeyUp:
		mb.ActiveItem--
		if mb.ActiveItem < 0 {
			mb.ActiveItem = len(Menus[mb.ActiveMenu].Items) - 1
		}
		mb.ActiveItem = skipSeparator(mb.ActiveMenu, mb.ActiveItem, -1)
		return m, nil

	case tea.KeyDown:
		mb.ActiveItem++
		if mb.ActiveItem >= len(Menus[mb.ActiveMenu].Items) {
			mb.ActiveItem = 0
		}
		mb.ActiveItem = skipSeparator(mb.ActiveMenu, mb.ActiveItem, 1)
		return m, nil

	case tea.KeyLeft:
		mb.ActiveMenu--
		if mb.ActiveMenu < 0 {
			mb.ActiveMenu = len(Menus) - 1
		}
		mb.ActiveItem = 0
		mb.ActiveItem = skipSeparator(mb.ActiveMenu, mb.ActiveItem, 1)
		return m, nil

	case tea.KeyRight:
		mb.ActiveMenu++
		if mb.ActiveMenu >= len(Menus) {
			mb.ActiveMenu = 0
		}
		mb.ActiveItem = 0
		mb.ActiveItem = skipSeparator(mb.ActiveMenu, mb.ActiveItem, 1)
		return m, nil

	case tea.KeyEnter:
		return m.executeMenuItem()

	case tea.KeyRunes:
		if len(msg.Runes) == 1 {
			r := msg.Runes[0]
			if idx := menuByAlt(r); idx >= 0 {
				mb.ActiveMenu = idx
				mb.ActiveItem = 0
				mb.ActiveItem = skipSeparator(mb.ActiveMenu, mb.ActiveItem, 1)
				return m, nil
			}
			if idx := findItemByShortcut(mb.ActiveMenu, r); idx >= 0 {
				mb.ActiveItem = idx
				return m.executeMenuItem()
			}
		}
	}

	_ = s
	return m, nil
}

func (m model) executeMenuItem() (tea.Model, tea.Cmd) {
	e := m.editor
	mb := &e.menuBar
	menu := Menus[mb.ActiveMenu]
	if mb.ActiveItem < 0 || mb.ActiveItem >= len(menu.Items) {
		mb.Close()
		return m, nil
	}
	item := menu.Items[mb.ActiveItem]
	if item.Handler == nil {
		mb.Close()
		return m, nil
	}
	cmd := item.Handler(e)
	mb.Close()
	if cmd == cmdQuit {
		return m, tea.Quit
	}
	return m, nil
}

func skipSeparator(menuIdx, itemIdx, dir int) int {
	menu := Menus[menuIdx]
	for i := 0; i < 50; i++ {
		if itemIdx < 0 || itemIdx >= len(menu.Items) || menu.Items[itemIdx].Handler != nil {
			break
		}
		itemIdx += dir
		if itemIdx < 0 {
			itemIdx = len(menu.Items) - 1
		}
		if itemIdx >= len(menu.Items) {
			itemIdx = 0
		}
	}
	return itemIdx
}

func menuByAlt(r rune) int {
	for i, menu := range Menus {
		for _, lr := range menu.Label {
			if lr >= 'A' && lr <= 'Z' && lr+32 == r {
				return i
			}
			if lr == r {
				return i
			}
		}
	}
	return -1
}

func findItemByShortcut(menuIdx int, r rune) int {
	for i, item := range Menus[menuIdx].Items {
		for _, ir := range item.Label {
			if ir >= 'A' && ir <= 'Z' && ir+32 == r {
				return i
			}
			if ir == r {
				return i
			}
		}
	}
	return -1
}

// --- Markdown preview keys ---

func (m model) handleMarkdownKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor

	switch msg.Type {
	case tea.KeyEsc:
		m.stopTimer()
		if e.escPressed && time.Since(m.lastEscAt) < 800*time.Millisecond {
			e.escPressed = false
			if e.modified {
				e.exitPrompt = true
				return m, nil
			}
			return m, tea.Quit
		}
		e.escPressed = true
		m.lastEscAt = time.Now()
		m.doubleEscTimer = time.AfterFunc(800*time.Millisecond, func() {
			e.escPressed = false
		})
		return m, nil

	case tea.KeyUp:
		e.MoveCursor(-1, 0)
	case tea.KeyDown:
		e.MoveCursor(1, 0)
	case tea.KeyPgUp:
		dh := e.editorAreaHeight()
		e.ScrollBy(-dh)
		e.MoveCursor(-dh, 0)
	case tea.KeyPgDown:
		dh := e.editorAreaHeight()
		e.ScrollBy(dh)
		e.MoveCursor(dh, 0)
	case tea.KeyHome:
		e.GoToStart()
	case tea.KeyEnd:
		e.GoToEnd()
	}

	// Handle Ctrl combos via String()
	s := msg.String()
	switch s {
	case "ctrl+p":
		e.markdownMode = false
		e.escPressed = false
		return m, nil
	case "ctrl+s":
		if e.filename == "" {
			e.openPrompt = true
			e.openInput = ""
			e.statusMsg = "Enter filename to save"
			e.markdownMode = false
		} else {
			e.SaveFile()
		}
		return m, nil
	case "ctrl+o":
		e.markdownMode = false
		e.filePicker.Show()
		return m, nil
	}

	return m, nil
}

// --- Edit mode keys ---

func (m model) handleEditKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	e := m.editor

	if msg.Type != tea.KeyEsc {
		m.stopTimer()
		e.escPressed = false
		e.statusMsg = ""
	}

	switch msg.Type {
	case tea.KeyEsc:
		m.stopTimer()
		if e.escPressed && time.Since(m.lastEscAt) < 800*time.Millisecond {
			e.escPressed = false
			e.ClearSelection()
			if e.modified {
				e.exitPrompt = true
				return m, nil
			}
			return m, tea.Quit
		}
		e.escPressed = true
		m.lastEscAt = time.Now()
		e.ClearSelection()
		m.doubleEscTimer = time.AfterFunc(800*time.Millisecond, func() {
			e.escPressed = false
		})
		return m, nil

	case tea.KeyEnter:
		e.InsertNewline()
	case tea.KeyBackspace:
		e.DeleteBefore()
	case tea.KeyDelete:
		e.DeleteAt()
	case tea.KeyTab:
		e.InsertTab()

	case tea.KeyUp:
		e.MoveCursor(-1, 0)
		e.ClearSelection()
	case tea.KeyDown:
		e.MoveCursor(1, 0)
		e.ClearSelection()
	case tea.KeyLeft:
		e.MoveCursor(0, -1)
		e.ClearSelection()
	case tea.KeyRight:
		e.MoveCursor(0, 1)
		e.ClearSelection()

	case tea.KeyPgUp:
		dh := e.editorAreaHeight()
		e.ScrollBy(-dh)
		e.MoveCursor(-dh, 0)
		e.ClearSelection()
	case tea.KeyPgDown:
		dh := e.editorAreaHeight()
		e.ScrollBy(dh)
		e.MoveCursor(dh, 0)
		e.ClearSelection()

	case tea.KeyHome:
		e.GoToLineStart()
		e.ClearSelection()
	case tea.KeyEnd:
		e.GoToLineEnd()
		e.ClearSelection()

	case tea.KeyF10:
		e.menuBar.OpenMenu(0)
	}

	// Ctrl key detection: use msg.String() which is cross-platform reliable.
	s := msg.String()
	switch s {
	case "ctrl+c":
		if e.HasSelection() {
			e.CopySelection()
		}
		return m, nil
	case "ctrl+t":
		if e.HasSelection() {
			e.CutSelection()
		}
		return m, nil
	case "ctrl+v":
		e.Paste()
		e.ClearSelection()
		return m, nil
	case "ctrl+s":
		if e.filename != "" {
			e.SaveFile()
		} else {
			e.openPrompt = true
			e.openInput = ""
			e.statusMsg = "Enter filename to save"
		}
		return m, nil
	case "ctrl+o":
		e.filePicker.Show()
		return m, nil
	case "ctrl+p":
		e.markdownMode = !e.markdownMode
		e.ClearSelection()
		e.escPressed = false
		return m, nil
	case "ctrl+n":
		e.lines = []string{""}
		e.cursorRow = 0
		e.cursorCol = 0
		e.filename = ""
		e.modified = false
		e.scrollRow = 0
		e.scrollCol = 0
		e.ClearSelection()
		e.markdownMode = false
		return m, nil
	}

	// Alt+letter → menu activation. msg.String() returns "alt+f", etc.
	// Also check msg.Alt flag for terminals that set it.
	if msg.Alt {
		if len(msg.Runes) == 1 {
			if idx := menuByAlt(msg.Runes[0]); idx >= 0 {
				e.menuBar.OpenMenu(idx)
				return m, nil
			}
		}
	}
	// Fallback Alt detection via String()
	if strings.HasPrefix(s, "alt+") && len(s) == 5 {
		r := rune(s[4])
		if idx := menuByAlt(r); idx >= 0 {
			e.menuBar.OpenMenu(idx)
			return m, nil
		}
	}

	// Regular text typing via KeyRunes
	if msg.Type == tea.KeyRunes {
		for _, r := range msg.Runes {
			if r >= 32 || r == '\n' || r == '\t' {
				e.InsertRune(r)
			}
		}
	}

	return m, nil
}

func (m *model) stopTimer() {
	if m.doubleEscTimer != nil {
		m.doubleEscTimer.Stop()
	}
}

// --- View ---

func (m model) View() string {
	e := m.editor

	var result string
	result += renderMenuBar(e) + "\n"

	if e.markdownMode {
		result += renderMarkdownLines(e)
	} else {
		content := renderEditorContentNoMenu(e)
		if e.menuBar.Open {
			content = overlayDropdown(e, content)
		}
		result += content
	}

	result += "\n" + RenderStatusBar(e)

	// --- File picker overlay ---
	if e.filePicker.Active {
		dialog := RenderFilePicker(&e.filePicker, e.width, e.height)
		// Center the dialog over the editor
		pickerLines := strings.Split(dialog, "\n")
		resultLines := strings.Split(result, "\n")

		// Calculate position: center of visible area
		startRow := 2 // below menu bar
		pickerW := 0
		for _, l := range pickerLines {
			w := lipglossWidth(l)
			if w > pickerW {
				pickerW = w
			}
		}

		leftPad := (e.width - pickerW) / 2
		if leftPad < 0 {
			leftPad = 0
		}

		for i, pl := range pickerLines {
			targetRow := startRow + i
			if targetRow < len(resultLines) {
				existing := []rune(resultLines[targetRow])
				padded := strings.Repeat(" ", leftPad) + pl
				padRunes := []rune(padded)

				// Extend line if needed
				if len(padRunes) > len(existing) {
					newLine := make([]rune, len(padRunes))
					copy(newLine, existing)
					existing = newLine
				}

				// Overlay
				for j, r := range padRunes {
					if j < len(existing) {
						existing[j] = r
					}
				}
				resultLines[targetRow] = string(existing)
			}
		}

		result = strings.Join(resultLines, "\n")
	}

	if e.statusMsg != "" && !e.exitPrompt && !e.openPrompt {
		result += "\n" + statusBarDimStyle.Width(e.width).Render("  "+e.statusMsg)
	}

	return result
}

func lipglossWidth(s string) int {
	max := 0
	for _, line := range strings.Split(s, "\n") {
		w := len([]rune(line))
		if w > max {
			max = w
		}
	}
	return max
}

func renderEditorContentNoMenu(e *Editor) string {
	e.ensureCursorVisible()
	areaH := e.editorAreaHeight()
	areaW := e.width
	if areaW < 10 {
		areaW = 10
	}
	var sb strings.Builder
	for i := 0; i < areaH; i++ {
		lineIdx := e.scrollRow + i
		if lineIdx >= len(e.lines) {
			sb.WriteString(renderEmptyEditorLine(e, areaW, i, areaH))
		} else {
			sb.WriteString(renderEditorLine(e, lineIdx, areaW, i, areaH))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func renderMarkdownLines(e *Editor) string {
	areaH := e.editorAreaHeight()
	width := e.width
	if width < 10 {
		width = 10
	}
	content := strings.Join(e.lines, "\n")
	rendered, err := glamourRenderer.Render(content)
	bgLine := editorLineStyle.Width(width).Render("")

	if err == nil {
		mdLines := strings.Split(rendered, "\n")
		var sb strings.Builder
		for i := 0; i < areaH; i++ {
			idx := e.scrollRow + i
			if idx < len(mdLines) {
				// glamour output already has its own ANSI styling — just pad to width.
				// Don't re-wrap with editorLineStyle, which would double-style and break ANSI.
				line := mdLines[idx]
				vw := visualWidth(line)
				if vw < width {
					line += bgLine[:lipglossWidthPad(width-vw)]
				}
				sb.WriteString(line)
			} else {
				sb.WriteString(bgLine)
			}
			sb.WriteString("\n")
		}
		return sb.String()
	}

	// Fallback: plain text
	var sb strings.Builder
	for i := 0; i < areaH; i++ {
		lineIdx := e.scrollRow + i
		if lineIdx < len(e.lines) {
			line := e.lines[lineIdx]
			vw := visualWidth(line)
			if vw < width {
				line += bgLine[:lipglossWidthPad(width-vw)]
			}
			sb.WriteString(editorLineStyle.Render(line))
		} else {
			sb.WriteString(bgLine)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func lipglossWidthPad(n int) int {
	if n <= 0 {
		return 0
	}
	return n
}

type clearEscMsg struct{}

func main() {
	editor := NewEditor()
	if len(os.Args) > 1 {
		path := os.Args[1]
		if err := editor.LoadFile(path); err != nil {
			fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", path, err)
			os.Exit(1)
		}
	}
	m := model{editor: editor}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
