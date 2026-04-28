package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	statusBarStyle2 = lipgloss.NewStyle().
			Background(lipgloss.Color("0")).
			Foreground(lipgloss.Color("11"))

	statusBarDimStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("0")).
				Foreground(lipgloss.Color("8"))
)

func RenderStatusBar(e *Editor) string {
	width := e.width
	if width < 20 {
		width = 20
	}
	switch {
	case e.exitPrompt:
		return renderBar(" File modified. Save before exit? (Y / N) ", width)
	case e.openPrompt:
		return renderBar(fmt.Sprintf(" Open: %s", e.openInput), width)
	case e.markdownMode:
		left := fmt.Sprintf(" PREVIEW  Line %d/%d  Col %d ", e.cursorRow+1, len(e.lines), e.cursorCol+1)
		right := " Alt:Menu  ^S:Save  ^O:Open  ^P:Edit "
		return renderSplit(left, right, width)
	default:
		var left string
		if e.modified {
			left = fmt.Sprintf(" %s [modified]  Line %d/%d  Col %d ", shortPath(e.filename), e.cursorRow+1, len(e.lines), e.cursorCol+1)
		} else {
			left = fmt.Sprintf(" %s  Line %d/%d  Col %d ", shortPath(e.filename), e.cursorRow+1, len(e.lines), e.cursorCol+1)
		}
		right := " F10:Menu  Alt:Menu  ^S:Save  ^O:Open  ^P:Preview "
		return renderSplit(left, right, width)
	}
}

func renderBar(content string, width int) string {
	runes := []rune(content)
	if len(runes) < width {
		content += strings.Repeat(" ", width-len(runes))
	}
	return statusBarStyle2.Width(width).Render(content)
}

func renderSplit(left, right string, width int) string {
	lw := len([]rune(left))
	rw := len([]rune(right))
	mid := width - lw - rw
	if mid < 1 {
		mid = 1
	}
	full := left + strings.Repeat(" ", mid) + right
	return statusBarStyle2.Width(width).Render(full)
}

func shortPath(path string) string {
	if path == "" {
		return "Untitled"
	}
	runes := []rune(path)
	if len(runes) > 40 {
		return "..." + string(runes[len(runes)-37:])
	}
	return path
}
