package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/atotto/clipboard"
)

// Position represents a cursor or selection point in the text buffer.
type Position struct {
	Row int // 0-based line index
	Col int // 0-based rune offset within the line
}

// Editor holds the full state of the text editor.
type Editor struct {
	lines        []string
	cursorRow    int
	cursorCol    int
	selAnchor    *Position // nil means no active selection
	scrollRow    int
	scrollCol    int
	filename     string
	modified     bool
	clipboard    string
	markdownMode bool
	showLineNums bool
	escPressed   bool
	exitPrompt   bool
	openPrompt   bool
	openInput    string
	width        int
	height       int
	statusMsg    string       // transient message shown in status bar
	menuBar      MenuBarState // top menu bar state
	filePicker   FilePicker   // file browser dialog
}

// NewEditor creates an empty editor.
func NewEditor() *Editor {
	return &Editor{
		lines:        []string{""},
		cursorRow:    0,
		cursorCol:    0,
		showLineNums: true,
		menuBar:      MenuBarState{ActiveMenu: -1, ActiveItem: -1},
		filePicker:   InitFilePicker(),
	}
}

// LoadFile reads a file into the editor buffer.
func (e *Editor) LoadFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			e.filename = path
			e.lines = []string{""}
			e.cursorRow = 0
			e.cursorCol = 0
			e.modified = false
			e.scrollRow = 0
			e.scrollCol = 0
			e.ClearSelection()
			return nil
		}
		return err
	}
	e.filename = path
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	if content == "" {
		e.lines = []string{""}
	} else {
		e.lines = strings.Split(content, "\n")
	}
	e.cursorRow = 0
	e.cursorCol = 0
	e.modified = false
	e.scrollRow = 0
	e.scrollCol = 0
	e.ClearSelection()
	return nil
}

// SaveFile writes the editor buffer to the current filename.
func (e *Editor) SaveFile() error {
	if e.filename == "" {
		return fmt.Errorf("no filename set")
	}
	content := strings.Join(e.lines, "\n")
	err := os.WriteFile(e.filename, []byte(content), 0644)
	if err == nil {
		e.modified = false
	}
	return err
}

// SaveFileAs writes the buffer to a new path and updates the filename.
func (e *Editor) SaveFileAs(path string) error {
	e.filename = path
	return e.SaveFile()
}

// TotalLines returns the number of lines in the buffer.
func (e *Editor) TotalLines() int {
	return len(e.lines)
}

// CurrentLine returns the text of the line the cursor is on.
func (e *Editor) CurrentLine() string {
	if e.cursorRow >= 0 && e.cursorRow < len(e.lines) {
		return e.lines[e.cursorRow]
	}
	return ""
}

func (e *Editor) lineLen(row int) int {
	if row >= 0 && row < len(e.lines) {
		return utf8.RuneCountInString(e.lines[row])
	}
	return 0
}

// clampCursor ensures the cursor is within valid bounds.
func (e *Editor) clampCursor() {
	if e.cursorRow < 0 {
		e.cursorRow = 0
	}
	if e.cursorRow >= len(e.lines) {
		e.cursorRow = len(e.lines) - 1
	}
	if e.cursorCol < 0 {
		e.cursorCol = 0
	}
	lineLen := e.lineLen(e.cursorRow)
	if e.cursorCol > lineLen {
		e.cursorCol = lineLen
	}
}

// MoveCursor moves the cursor by relative offsets.
func (e *Editor) MoveCursor(dRow, dCol int) {
	e.cursorRow += dRow
	e.cursorCol += dCol
	e.clampCursor()
}

// MoveCursorWord moves the cursor one word left (-1) or right (+1).
func (e *Editor) MoveCursorWord(dir int) {
	if dir == -1 {
		// Move left by one word
		if e.cursorCol == 0 {
			if e.cursorRow > 0 {
				e.cursorRow--
				e.cursorCol = e.lineLen(e.cursorRow)
			}
			return
		}
		line := e.lines[e.cursorRow]
		runes := []rune(line)
		i := e.cursorCol - 1
		// Skip trailing whitespace / non-word chars
		for i > 0 && isWordBoundary(runes[i], runes[i-1]) {
			i--
		}
		// Skip word chars
		for i > 0 && !isWordBoundary(runes[i], runes[i-1]) {
			i--
		}
		e.cursorCol = i
	} else {
		line := e.lines[e.cursorRow]
		runes := []rune(line)
		i := e.cursorCol
		if i >= len(runes) {
			if e.cursorRow < len(e.lines)-1 {
				e.cursorRow++
				e.cursorCol = 0
			}
			return
		}
		// Skip word chars
		for i < len(runes) && !isWordSeparator(runes[i]) {
			i++
		}
		// Skip whitespace / punctuation
		for i < len(runes) && isWordSeparator(runes[i]) {
			i++
		}
		e.cursorCol = i
	}
	e.clampCursor()
}

func isWordBoundary(a, b rune) bool {
	return isWordSeparator(a) != isWordSeparator(b)
}

func isWordSeparator(r rune) bool {
	return r == ' ' || r == '\t' || r == '.' || r == ',' || r == ';' || r == ':' ||
		r == '(' || r == ')' || r == '[' || r == ']' || r == '{' || r == '}' ||
		r == '"' || r == '\'' || r == '!' || r == '?' || r == '-' || r == '_' ||
		r == '=' || r == '+' || r == '*' || r == '/' || r == '\\' || r == '|' ||
		r == '&' || r == '^' || r == '%' || r == '$' || r == '#' || r == '@' ||
		r == '`' || r == '~' || r == '<' || r == '>'
}

// StartSelection begins a selection at the current cursor position.
func (e *Editor) StartSelection() {
	e.selAnchor = &Position{Row: e.cursorRow, Col: e.cursorCol}
}

// ClearSelection removes the active selection.
func (e *Editor) ClearSelection() {
	e.selAnchor = nil
}

// HasSelection returns true if text is currently selected.
func (e *Editor) HasSelection() bool {
	if e.selAnchor == nil {
		return false
	}
	return e.selAnchor.Row != e.cursorRow || e.selAnchor.Col != e.cursorCol
}

// getSelectionRange returns normalized start and end positions.
func (e *Editor) getSelectionRange() (start, end Position) {
	if e.selAnchor == nil {
		return Position{e.cursorRow, e.cursorCol}, Position{e.cursorRow, e.cursorCol}
	}
	anchor := *e.selAnchor
	cursor := Position{e.cursorRow, e.cursorCol}

	if anchor.Row < cursor.Row || (anchor.Row == cursor.Row && anchor.Col <= cursor.Col) {
		return anchor, cursor
	}
	return cursor, anchor
}

// GetSelectedText returns the text within the current selection.
func (e *Editor) GetSelectedText() string {
	if !e.HasSelection() {
		return ""
	}
	start, end := e.getSelectionRange()

	if start.Row == end.Row {
		runes := []rune(e.lines[start.Row])
		return string(runes[start.Col:end.Col])
	}

	var sb strings.Builder
	// First line from start.Col to end
	firstRunes := []rune(e.lines[start.Row])
	sb.WriteString(string(firstRunes[start.Col:]))
	sb.WriteString("\n")

	// Middle lines
	for row := start.Row + 1; row < end.Row; row++ {
		sb.WriteString(e.lines[row])
		sb.WriteString("\n")
	}

	// Last line up to end.Col
	lastRunes := []rune(e.lines[end.Row])
	sb.WriteString(string(lastRunes[:end.Col]))

	return sb.String()
}

// DeleteSelection removes the selected text and returns it.
func (e *Editor) DeleteSelection() string {
	if !e.HasSelection() {
		return ""
	}
	text := e.GetSelectedText()
	start, end := e.getSelectionRange()

	if start.Row == end.Row {
		runes := []rune(e.lines[start.Row])
		e.lines[start.Row] = string(runes[:start.Col]) + string(runes[end.Col:])
	} else {
		// Part of first line before selection
		firstRunes := []rune(e.lines[start.Row])
		firstPart := string(firstRunes[:start.Col])

		// Part of last line after selection
		lastRunes := []rune(e.lines[end.Row])
		lastPart := string(lastRunes[end.Col:])

		// Merge first and last parts
		e.lines[start.Row] = firstPart + lastPart

		// Remove middle lines
		e.lines = append(e.lines[:start.Row+1], e.lines[end.Row+1:]...)
	}

	e.cursorRow = start.Row
	e.cursorCol = start.Col
	e.ClearSelection()
	e.modified = true
	e.clampCursor()
	return text
}

// CopySelection copies selected text to internal and system clipboard.
func (e *Editor) CopySelection() {
	if !e.HasSelection() {
		return
	}
	text := e.GetSelectedText()
	e.clipboard = text
	clipboard.WriteAll(text) // ignore error; internal clipboard works regardless
	e.ClearSelection()
}

// CutSelection cuts selected text to internal and system clipboard.
func (e *Editor) CutSelection() {
	if !e.HasSelection() {
		return
	}
	text := e.DeleteSelection()
	e.clipboard = text
	clipboard.WriteAll(text)
	e.ClearSelection()
	e.modified = true
}

// Paste inserts clipboard content at cursor position.
func (e *Editor) Paste() {
	// Try system clipboard first
	if clip, err := clipboard.ReadAll(); err == nil && clip != "" {
		e.clipboard = clip
	}
	if e.clipboard == "" {
		return
	}
	e.DeleteSelection()
	e.insertText(e.clipboard)
}

func (e *Editor) insertText(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	pasteLines := strings.Split(text, "\n")

	if len(pasteLines) == 1 {
		runes := []rune(e.lines[e.cursorRow])
		insertRunes := []rune(pasteLines[0])
		e.lines[e.cursorRow] = string(runes[:e.cursorCol]) + string(insertRunes) + string(runes[e.cursorCol:])
		e.cursorCol += len(insertRunes)
	} else {
		runes := []rune(e.lines[e.cursorRow])
		before := string(runes[:e.cursorCol])
		after := string(runes[e.cursorCol:])

		// First line: before + first paste line
		e.lines[e.cursorRow] = before + pasteLines[0]

		// Insert middle lines
		middleLines := pasteLines[1 : len(pasteLines)-1]
		newLines := make([]string, 0, len(e.lines)+len(middleLines))
		newLines = append(newLines, e.lines[:e.cursorRow+1]...)
		newLines = append(newLines, middleLines...)
		newLines = append(newLines, e.lines[e.cursorRow+1:]...)
		e.lines = newLines

		// Last line: last paste line + after
		lastRow := e.cursorRow + 1 + len(middleLines)
		e.lines[lastRow] = pasteLines[len(pasteLines)-1] + after

		e.cursorRow = lastRow
		e.cursorCol = len([]rune(pasteLines[len(pasteLines)-1]))
	}

	e.ClearSelection()
	e.modified = true
	e.clampCursor()
}

// InsertRune inserts a single rune at cursor position.
func (e *Editor) InsertRune(r rune) {
	e.DeleteSelection()
	runes := []rune(e.lines[e.cursorRow])
	inserted := make([]rune, 0, len(runes)+1)
	inserted = append(inserted, runes[:e.cursorCol]...)
	inserted = append(inserted, r)
	inserted = append(inserted, runes[e.cursorCol:]...)
	e.lines[e.cursorRow] = string(inserted)
	e.cursorCol++
	e.modified = true
	e.clampCursor()
}

// InsertTab inserts spaces for a tab.
func (e *Editor) InsertTab() {
	e.DeleteSelection()
	e.insertText("    ")
}

// InsertNewline splits the current line at the cursor.
func (e *Editor) InsertNewline() {
	e.DeleteSelection()
	runes := []rune(e.lines[e.cursorRow])
	before := string(runes[:e.cursorCol])
	after := string(runes[e.cursorCol:])

	e.lines[e.cursorRow] = before
	e.lines = append(e.lines[:e.cursorRow+1], append([]string{after}, e.lines[e.cursorRow+1:]...)...)
	e.cursorRow++
	e.cursorCol = 0
	e.modified = true
	e.clampCursor()
}

// DeleteBefore deletes the character before the cursor (backspace).
func (e *Editor) DeleteBefore() {
	if e.HasSelection() {
		e.DeleteSelection()
		return
	}
	if e.cursorCol > 0 {
		runes := []rune(e.lines[e.cursorRow])
		e.lines[e.cursorRow] = string(runes[:e.cursorCol-1]) + string(runes[e.cursorCol:])
		e.cursorCol--
		e.modified = true
	} else if e.cursorRow > 0 {
		// Join with previous line
		prevLen := e.lineLen(e.cursorRow - 1)
		e.lines[e.cursorRow-1] = e.lines[e.cursorRow-1] + e.lines[e.cursorRow]
		e.lines = append(e.lines[:e.cursorRow], e.lines[e.cursorRow+1:]...)
		e.cursorRow--
		e.cursorCol = prevLen
		e.modified = true
	}
	e.clampCursor()
}

// DeleteAt deletes the character at the cursor (delete key).
func (e *Editor) DeleteAt() {
	if e.HasSelection() {
		e.DeleteSelection()
		return
	}
	if e.cursorCol < e.lineLen(e.cursorRow) {
		runes := []rune(e.lines[e.cursorRow])
		e.lines[e.cursorRow] = string(runes[:e.cursorCol]) + string(runes[e.cursorCol+1:])
		e.modified = true
	} else if e.cursorRow < len(e.lines)-1 {
		// Join with next line
		e.lines[e.cursorRow] = e.lines[e.cursorRow] + e.lines[e.cursorRow+1]
		e.lines = append(e.lines[:e.cursorRow+1], e.lines[e.cursorRow+2:]...)
		e.modified = true
	}
	e.clampCursor()
}

// GoToLineStart moves cursor to the start of the current line.
func (e *Editor) GoToLineStart() {
	e.cursorCol = 0
}

// GoToLineEnd moves cursor to the end of the current line.
func (e *Editor) GoToLineEnd() {
	e.cursorCol = e.lineLen(e.cursorRow)
}

// GoToStart moves cursor to the beginning of the file.
func (e *Editor) GoToStart() {
	e.cursorRow = 0
	e.cursorCol = 0
}

// GoToEnd moves cursor to the end of the file.
func (e *Editor) GoToEnd() {
	e.cursorRow = len(e.lines) - 1
	e.cursorCol = e.lineLen(e.cursorRow)
}

// ensureCursorVisible scrolls the view if the cursor is outside the visible area.
func (e *Editor) ensureCursorVisible() {
	editorHeight := e.editorAreaHeight()
	if editorHeight < 1 {
		editorHeight = 1
	}

	if e.cursorRow < e.scrollRow {
		e.scrollRow = e.cursorRow
	}
	if e.cursorRow >= e.scrollRow+editorHeight {
		e.scrollRow = e.cursorRow - editorHeight + 1
	}
	if e.scrollRow < 0 {
		e.scrollRow = 0
	}

	editorWidth := e.editorAreaWidth()
	if editorWidth < 1 {
		editorWidth = 1
	}
	if e.cursorCol < e.scrollCol {
		e.scrollCol = e.cursorCol
	}
	if e.cursorCol >= e.scrollCol+editorWidth {
		e.scrollCol = e.cursorCol - editorWidth + 1
	}
	if e.scrollCol < 0 {
		e.scrollCol = 0
	}
}

// editorAreaHeight returns available rows for text (minus menu, status bar).
func (e *Editor) editorAreaHeight() int {
	return e.height - 2 // menu bar (1) + status bar (1)
}

// editorAreaWidth returns available columns for text (minus line numbers, scrollbar).
func (e *Editor) editorAreaWidth() int {
	w := e.width - 2 // scrollbar + margin
	if e.showLineNums {
		w -= 5 // line number gutter
	}
	if w < 1 {
		w = 1
	}
	return w
}

// ScrollBy adjusts the scroll position by the given delta.
func (e *Editor) ScrollBy(delta int) {
	e.scrollRow += delta
	if e.scrollRow < 0 {
		e.scrollRow = 0
	}
	maxScroll := len(e.lines) - e.editorAreaHeight()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if e.scrollRow > maxScroll {
		e.scrollRow = maxScroll
	}
}
