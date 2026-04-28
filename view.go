package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Color scheme: yellow text on black background (DOS-like inverted).
var (
	menuBarBg    = lipgloss.Color("0")   // black
	menuBarFg    = lipgloss.Color("11")  // bright yellow
	menuActiveBg = lipgloss.Color("11")  // yellow bg for active
	menuActiveFg = lipgloss.Color("0")   // black text on yellow
	editorBg     = lipgloss.Color("0")   // black
	editorFg     = lipgloss.Color("11")  // bright yellow
	gutterFg     = lipgloss.Color("8")   // dim gray for line numbers
	selectBg     = lipgloss.Color("11")  // yellow selection bg
	selectFg     = lipgloss.Color("0")   // black text on selection

	menuBarStyle = lipgloss.NewStyle().
			Background(menuBarBg).
			Foreground(menuBarFg)

	menuActiveStyle = lipgloss.NewStyle().
			Background(menuActiveBg).
			Foreground(menuActiveFg)

	dropdownStyle = lipgloss.NewStyle().
			Background(menuBarBg).
			Foreground(menuBarFg).
			Padding(0, 1)

	dropdownActiveStyle = lipgloss.NewStyle().
				Background(menuActiveBg).
				Foreground(menuActiveFg).
				Padding(0, 1)

	dropdownKeyStyle = lipgloss.NewStyle().
				Background(menuBarBg).
				Foreground(lipgloss.Color("8")).
				Padding(0, 1)

	dropdownKeyActiveStyle = lipgloss.NewStyle().
				Background(menuActiveBg).
				Foreground(lipgloss.Color("0")).
				Padding(0, 1)

	editorLineStyle = lipgloss.NewStyle().
			Background(editorBg).
			Foreground(editorFg)

	editorGutterStyle = lipgloss.NewStyle().
				Background(editorBg).
				Foreground(gutterFg)

	editorSelectStyle = lipgloss.NewStyle().
				Background(selectBg).
				Foreground(selectFg)

	cursorStyle = lipgloss.NewStyle().
			Background(editorFg).
			Foreground(editorBg)

	scrollTrackStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("0"))

	scrollThumbStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("11"))

	modifiedColor = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11"))
)

// RenderEditor is no longer used; rendering happens via individual helpers in main.go.

// renderMenuBar returns the top menu bar string.
func renderMenuBar(e *Editor) string {
	width := e.width
	if width < 10 {
		width = 10
	}
	var parts []string
	for i, menu := range Menus {
		if e.menuBar.Open && e.menuBar.ActiveMenu == i {
			parts = append(parts, menuActiveStyle.Render(menu.Label))
		} else {
			parts = append(parts, menuBarStyle.Render(menu.Label))
		}
	}
	bar := strings.Join(parts, "")
	rlen := visualWidth(bar)
	if rlen < width {
		bar += menuBarStyle.Width(width - rlen).Render("")
	}
	return bar
}

// renderEditorLine renders one line of text with cursor, selection, scroll, and scrollbar.
// It returns a styled line of exactly `totalW` visual characters.
func renderEditorLine(e *Editor, lineIdx, totalW, visualRow, totalH int) string {
	runes := []rune(e.lines[lineIdx])

	textW := e.editorAreaWidth()
	if textW < 1 {
		textW = 1
	}

	var segments []string

	// Line number gutter
	if e.showLineNums {
		lnStr := fmt.Sprintf("%4d ", lineIdx+1)
		segments = append(segments, editorGutterStyle.Render(lnStr))
	}

	// Build styled text content segment-by-segment (avoid slicing through ANSI codes)
	textStart := e.scrollCol
	textEnd := textStart + textW
	var textSegments []string

	selStart, selEnd := Position{}, Position{}
	hasSel := e.HasSelection()
	if hasSel {
		selStart, selEnd = e.getSelectionRange()
	}

	for col := textStart; col < textEnd; col++ {
		inSel := hasSel && isInSelection(lineIdx, col, selStart, selEnd)
		isCursor := !e.markdownMode && lineIdx == e.cursorRow && col == e.cursorCol

		if col < len(runes) {
			r := runes[col]
			if isCursor && inSel {
				textSegments = append(textSegments, editorSelectStyle.Copy().Underline(true).Render(string(r)))
			} else if isCursor {
				textSegments = append(textSegments, cursorStyle.Render(string(r)))
			} else if inSel {
				textSegments = append(textSegments, editorSelectStyle.Render(string(r)))
			} else {
				textSegments = append(textSegments, editorLineStyle.Render(string(r)))
			}
		} else {
			// Past end of line — show cursor placeholder if needed
			if isCursor {
				textSegments = append(textSegments, cursorStyle.Render(" "))
			}
		}
	}

	textContent := strings.Join(textSegments, "")
	vw := visualWidth(textContent)
	// Pad the text area to the full width with unstyled spaces, then wrap in editor style
	var pad strings.Builder
	for i := vw; i < textW; i++ {
		pad.WriteString(" ")
	}
	textContent += editorLineStyle.Render(pad.String())

	segments = append(segments, textContent)

	// Scrollbar
	segments = append(segments, renderScrollbar(e, visualRow, totalH))

	result := strings.Join(segments, "")
	rw := visualWidth(result)
	if rw < totalW {
		result += editorLineStyle.Width(totalW - rw).Render("")
	}
	return result
}

// renderEmptyEditorLine renders a blank editor row (no text content).
func renderEmptyEditorLine(e *Editor, totalW, visualRow, totalH int) string {
	var segments []string

	if e.showLineNums {
		segments = append(segments, editorGutterStyle.Render("  ~  "))
	}

	textW := e.editorAreaWidth()
	if textW < 1 {
		textW = 1
	}
	segments = append(segments, editorLineStyle.Width(textW).Render(""))

	// Scrollbar
	segments = append(segments, renderScrollbar(e, visualRow, totalH))

	result := strings.Join(segments, "")
	rw := visualWidth(result)
	if rw < totalW {
		result += editorLineStyle.Width(totalW - rw).Render("")
	}
	return result
}

func isInSelection(lineIdx, col int, start, end Position) bool {
	if lineIdx < start.Row || lineIdx > end.Row {
		return false
	}
	if lineIdx == start.Row && col < start.Col {
		return false
	}
	if lineIdx == end.Row && col >= end.Col {
		return false
	}
	return true
}

func renderScrollbar(e *Editor, visualRow, totalH int) string {
	if totalH < 1 {
		totalH = 1
	}
	totalLines := len(e.lines)
	if totalLines <= totalH {
		return scrollTrackStyle.Render(" ")
	}
	thumbSize := totalH * totalH / totalLines
	if thumbSize < 1 {
		thumbSize = 1
	}
	thumbStart := e.scrollRow * totalH / totalLines
	if thumbStart+thumbSize > totalH {
		thumbStart = totalH - thumbSize
	}
	if visualRow >= thumbStart && visualRow < thumbStart+thumbSize {
		return scrollThumbStyle.Render("█")
	}
	return scrollTrackStyle.Render(" ")
}

// overlayDropdown draws the dropdown menu on top of the editor content lines.
func overlayDropdown(e *Editor, content string) string {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		return content
	}
	menu := Menus[e.menuBar.ActiveMenu]
	if e.menuBar.ActiveItem < 0 || e.menuBar.ActiveItem >= len(menu.Items) {
		return content
	}

	maxLabel := 0
	maxKey := 0
	for _, item := range menu.Items {
		if item.Handler == nil && strings.Contains(item.Label, "─") {
			continue
		}
		l := visualWidth(item.Label)
		if l > maxLabel {
			maxLabel = l
		}
		k := visualWidth(item.Key)
		if k > maxKey {
			maxKey = k
		}
	}
	if maxKey > 0 {
		maxKey += 2
	}

	// Build dropdown lines segment by segment
	var dropLines []string
	for i, item := range menu.Items {
		if item.Handler == nil && strings.Contains(item.Label, "─") {
			sep := strings.Repeat("─", maxLabel+maxKey+2)
			dropLines = append(dropLines, dropdownStyle.Render(sep))
			continue
		}
		label := padVisual(item.Label, maxLabel)
		if i == e.menuBar.ActiveItem {
			l := dropdownActiveStyle.Render(label)
			if item.Key != "" {
				l += dropdownKeyActiveStyle.Render(item.Key)
			}
			dropLines = append(dropLines, l)
		} else {
			l := dropdownStyle.Render(label)
			if item.Key != "" {
				l += dropdownKeyStyle.Render(item.Key)
			}
			dropLines = append(dropLines, l)
		}
	}

	xPos := 0
	for i := 0; i < e.menuBar.ActiveMenu; i++ {
		xPos += visualWidth(Menus[i].Label)
	}

	for i, dropLine := range dropLines {
		targetRow := i
		if targetRow < len(lines) {
			existing := lines[targetRow]
			dWidth := visualWidth(dropLine)
			pos := xPos

			var sb strings.Builder
			erunes := []rune(existing)

			// Write before position
			for j := 0; j < pos && j < len(erunes); j++ {
				sb.WriteRune(erunes[j])
			}
			// Pad to position if existing is shorter
			for j := len(erunes); j < pos; j++ {
				sb.WriteRune(' ')
			}
			// Write dropdown content
			sb.WriteString(dropLine)
			// Write remaining existing (skip the overlapped part)
			remaining := pos + dWidth
			for j := remaining; j < len(erunes); j++ {
				sb.WriteRune(erunes[j])
			}
			lines[targetRow] = sb.String()
		}
	}

	return strings.Join(lines, "\n")
}

func padVisual(s string, width int) string {
	vw := visualWidth(s)
	if vw >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vw)
}

// visualWidth counts runes (approximates terminal cells — fine for ASCII-heavy content).
func visualWidth(s string) int {
	return len([]rune(s))
}
