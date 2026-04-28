package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// FileEntry represents a single item in the file picker.
type FileEntry struct {
	Name  string
	IsDir bool
}

// FilePicker holds state for the terminal file browser dialog.
type FilePicker struct {
	Active      bool
	CurrentPath string
	Entries     []FileEntry
	Cursor      int
	Scroll      int
}

// InitFilePicker creates a new file picker starting at the current working directory.
func InitFilePicker() FilePicker {
	fp := FilePicker{}
	fp.CurrentPath, _ = os.Getwd()
	fp.loadEntries()
	return fp
}

// Show activates the file picker dialog.
func (fp *FilePicker) Show() {
	fp.Active = true
	fp.CurrentPath, _ = os.Getwd()
	fp.loadEntries()
	fp.Cursor = 0
	fp.Scroll = 0
}

// loadEntries reads the current directory and populates entries.
func (fp *FilePicker) loadEntries() {
	entries, err := os.ReadDir(fp.CurrentPath)
	if err != nil {
		fp.Entries = []FileEntry{{Name: "..", IsDir: true}}
		return
	}

	var dirs []FileEntry
	var files []FileEntry

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			dirs = append(dirs, FileEntry{Name: name, IsDir: true})
		} else {
			files = append(files, FileEntry{Name: name, IsDir: false})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	// Build final list: parent dir (..), then dirs, then files
	fp.Entries = make([]FileEntry, 0, len(dirs)+len(files)+1)
	fp.Entries = append(fp.Entries, FileEntry{Name: "..", IsDir: true})
	for _, d := range dirs {
		fp.Entries = append(fp.Entries, FileEntry{Name: d.Name + "/", IsDir: true})
	}
	fp.Entries = append(fp.Entries, files...)
}

// MoveCursor moves the highlight by delta; clamped to valid range.
func (fp *FilePicker) MoveCursor(delta int) {
	fp.Cursor += delta
	max := len(fp.Entries) - 1
	if max < 0 {
		max = 0
	}
	if fp.Cursor < 0 {
		fp.Cursor = 0
	}
	if fp.Cursor > max {
		fp.Cursor = max
	}
}

// Enter handles selection: open directory or return the selected file path.
// Returns empty string if a directory was entered (caller should refresh).
func (fp *FilePicker) Enter() string {
	if len(fp.Entries) == 0 {
		return ""
	}
	sel := fp.Entries[fp.Cursor]
	if sel.IsDir {
		name := strings.TrimSuffix(sel.Name, "/")
		if name == ".." {
			fp.CurrentPath = filepath.Dir(fp.CurrentPath)
		} else {
			fp.CurrentPath = filepath.Join(fp.CurrentPath, name)
		}
		fp.loadEntries()
		fp.Cursor = 0
		fp.Scroll = 0
		return "" // navigated, no file selected
	}
	// File selected
	fp.Active = false
	return filepath.Join(fp.CurrentPath, sel.Name)
}

// GoToParent moves up one directory level.
func (fp *FilePicker) GoToParent() {
	fp.CurrentPath = filepath.Dir(fp.CurrentPath)
	fp.loadEntries()
	fp.Cursor = 0
	fp.Scroll = 0
}

// Cancel closes the file picker without selecting.
func (fp *FilePicker) Cancel() {
	fp.Active = false
}

// --- Rendering ---

var (
	pickerBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("11")).
				Background(lipgloss.Color("0")).
				Padding(0, 1)

	pickerTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("11")).
				Bold(true).
				Padding(0, 1)

	pickerPathStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("0")).
			Foreground(lipgloss.Color("8"))

	pickerEntryStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("0")).
			Foreground(lipgloss.Color("11"))

	pickerDirStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("0")).
			Foreground(lipgloss.Color("14")) // cyan for dirs

	pickerActiveStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("11")).
				Foreground(lipgloss.Color("0"))

	pickerHintStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("0")).
			Foreground(lipgloss.Color("8"))

	pickerSeparatorStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("0")).
				Foreground(lipgloss.Color("11"))
)

// RenderFilePicker returns the rendered file picker dialog.
func RenderFilePicker(fp *FilePicker, w, h int) string {
	if !fp.Active {
		return ""
	}

	dialogW := w - 4
	if dialogW > 72 {
		dialogW = 72
	}
	if dialogW < 30 {
		dialogW = 30
	}

	maxEntries := h - 6 // title + path + separator + hint + border padding
	if maxEntries < 3 {
		maxEntries = 3
	}

	// Ensure cursor is visible via scroll
	if fp.Cursor < fp.Scroll {
		fp.Scroll = fp.Cursor
	}
	if fp.Cursor >= fp.Scroll+maxEntries {
		fp.Scroll = fp.Cursor - maxEntries + 1
	}
	if fp.Scroll < 0 {
		fp.Scroll = 0
	}

	var sb strings.Builder

	// Title
	title := pickerTitleStyle.Render(" Open File ")
	sb.WriteString(title)
	sb.WriteString("\n")

	// Current path
	pathDisplay := truncatePath(fp.CurrentPath, dialogW-4)
	sb.WriteString(pickerPathStyle.Render("  " + pathDisplay))
	sb.WriteString("\n")

	// Separator
	sep := pickerSeparatorStyle.Render("  " + strings.Repeat("─", dialogW-4))
	sb.WriteString(sep)
	sb.WriteString("\n")

	// File entries
	for i := 0; i < maxEntries; i++ {
		idx := fp.Scroll + i
		if idx >= len(fp.Entries) {
			sb.WriteString(strings.Repeat(" ", dialogW))
			sb.WriteString("\n")
			continue
		}

		entry := fp.Entries[idx]
		isCursor := idx == fp.Cursor

		// Build entry line
		prefix := "  "
		cursor := "  "
		if isCursor {
			cursor = "▶ "
		}

		var content string
		label := entry.Name
		maxLabel := dialogW - 6
		if len(label) > maxLabel {
			label = label[:maxLabel-3] + "..."
		}

		if isCursor {
			content = pickerActiveStyle.Width(dialogW - 4).Render(cursor + label)
		} else if entry.IsDir {
			content = pickerDirStyle.Width(dialogW - 4).Render(prefix + label)
		} else {
			content = pickerEntryStyle.Width(dialogW - 4).Render(prefix + label)
		}

		sb.WriteString(content)
		sb.WriteString("\n")
	}

	// Separator
	sb.WriteString(sep)
	sb.WriteString("\n")

	// Hint line
	hint := pickerHintStyle.Render("  Enter:Open  Esc:Cancel  Backspace:Parent  Arrows:Navigate")
	sb.WriteString(hint)

	return pickerBorderStyle.Width(dialogW).Render(sb.String())
}

func truncatePath(path string, maxW int) string {
	if maxW < 10 {
		return "..."
	}
	runes := []rune(path)
	if len(runes) <= maxW {
		return path
	}
	head := maxW/2 - 2
	tail := maxW - head - 5
	return string(runes[:head]) + " ... " + string(runes[len(runes)-tail:])
}
