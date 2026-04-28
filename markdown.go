package main

import (
	"strings"

	"github.com/charmbracelet/glamour"
)

var glamourRenderer *glamour.TermRenderer

func init() {
	var err error
	glamourRenderer, err = glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0),
	)
	if err != nil {
		glamourRenderer, _ = glamour.NewTermRenderer(
			glamour.WithWordWrap(0),
		)
	}
}

// RenderMarkdown converts editor text to styled markdown for preview.
// Used by main.go's renderMarkdownLines.
func RenderMarkdown(e *Editor) string {
	content := strings.Join(e.lines, "\n")
	rendered, err := glamourRenderer.Render(content)
	if err != nil {
		return content
	}
	return rendered
}
