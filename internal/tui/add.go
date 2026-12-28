package tui

import (
	"fmt"
	"gotorrent/internal/engine/metainfo"
	"gotorrent/internal/filescan"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

var spinnerFrames = []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}

type scanResultMsg struct {
	files []string
	err   error
}

type findResultMsg struct {
	path string
	meta *metainfo.TorrentFile
	err  error
}

type spinnerTickMsg struct{}

func scanTorrentFilesCmd() tea.Cmd {
	return func() tea.Msg {
		files, err := filescan.ScanTorrentFiles()
		return scanResultMsg{files: files, err: err}
	}
}

// findTorrentCmd locates and parses a torrent the user named on the command
// line. The lookup can walk the whole home directory, so it runs off the
// update loop.
func findTorrentCmd(target string) tea.Cmd {
	return func() tea.Msg {
		path, err := filescan.FindFilePath(target)
		if err != nil || path == "" {
			return findResultMsg{err: fmt.Errorf("file %s not found", target)}
		}

		meta, err := metainfo.Parse(path)
		if err != nil {
			return findResultMsg{err: fmt.Errorf("failed to parse %s", target)}
		}

		return findResultMsg{path: path, meta: meta}
	}
}

func spinnerTickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return spinnerTickMsg{}
	})
}

// updateAdd handles the key presses that belong to the add screen. The bool
// reports whether the key was consumed; anything it declines falls through to
// the command line.
func (m Model) updateAdd(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	switch msg.String() {
	case "up":
		if m.add.cursor > 0 {
			m.add.cursor--
		}
		return m, nil, true

	case "down":
		if m.add.cursor < len(m.add.results)-1 {
			m.add.cursor++
		}
		return m, nil, true

	case "space":
		if m.add.scanning {
			return m, nil, false
		}
		if m.add.picked == m.add.cursor {
			m.add.picked = -1
		} else {
			m.add.picked = m.add.cursor
		}
		return m, nil, true

	case "enter":
		var cmd tea.Cmd
		m, cmd = m.confirmSelection()
		return m, cmd, true
	}

	return m, nil, false
}

func (m Model) runAdd(args []string) (Model, tea.Cmd) {
	m.add = addState{query: strings.Join(args, " "), picked: -1}

	if len(m.add.query) > 0 {
		if !strings.HasSuffix(m.add.query, ".torrent") {
			m.add.err = fmt.Sprintf("%s is not a .torrent file", m.add.query)
			return m, nil
		}

		m.add.spinnerFrame = 0
		m.add.scanning = true
		return m, tea.Batch(findTorrentCmd(m.add.query), spinnerTickCmd())
	}

	m.add.spinnerFrame = 0
	m.add.scanning = true
	m.screen = Add
	return m, tea.Batch(scanTorrentFilesCmd(), spinnerTickCmd())
}

// onFindResult applies the finished lookup of a typed torrent name, moving on
// to the preview screen if it was found and parsed.
func (m Model) onFindResult(msg findResultMsg) (Model, tea.Cmd) {
	m.add.scanning = false
	if msg.err != nil {
		m.add.err = msg.err.Error()
		return m, nil
	}

	m.current.path = msg.path
	m.current.meta = *msg.meta
	m.screen = Preview
	return m, nil
}

// onScanResult applies the finished background scan to the model.
func (m Model) onScanResult(msg scanResultMsg) (Model, tea.Cmd) {
	m.add.scanning = false
	m.add.results = msg.files

	if msg.err != nil {
		m.add.err = msg.err.Error()
	}
	return m, nil
}

// onSpinnerTick advances the spinner while a scan is in flight, and stops
// ticking once it's done.
func (m Model) onSpinnerTick() (Model, tea.Cmd) {
	if !m.add.scanning {
		return m, nil
	}
	m.add.spinnerFrame++
	return m, spinnerTickCmd()
}

func (m Model) confirmSelection() (Model, tea.Cmd) {
	if m.add.picked < 0 || m.add.picked >= len(m.add.results) {
		return m, nil
	}

	selected := m.add.results[m.add.picked]
	m.current.path = selected

	meta, err := metainfo.Parse(m.current.path)
	if err != nil {
		m.add.err = fmt.Sprintf("failed to parse %s", filepath.Base(selected))
		return m, nil
	}

	m.current.meta = *meta
	m.screen = Preview
	return m, nil
}

func (m Model) renderAddContent() string {
	var b strings.Builder

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n")

	if m.add.query == "" {
		switch {
		case m.add.scanning:
			frame := spinnerFrames[m.add.spinnerFrame%len(spinnerFrames)]
			b.WriteString("\n")
			b.WriteString(m.theme.LiveStyle.Render(string(frame)))
			b.WriteString(" ")
			b.WriteString(m.theme.DimStyle.Render("scanning files..."))
		case len(m.add.err) > 0:
			b.WriteString("\n\n")
			b.WriteString(m.theme.ErrorStyle.Render(m.add.err))
		case len(m.add.results) > 0:
			b.WriteString("\n")
			b.WriteString(m.theme.KeyStyle.Render("select a torrent "))
			b.WriteString(m.theme.DimStyle.Render("· found " + fmt.Sprint(len(m.add.results)) + " torrent files"))
			b.WriteString("\n\n")
			for i, file := range m.add.results {
				b.WriteString(m.fileRow(file, m.add.cursor == i, m.isSelected(i)))
				b.WriteString("\n")
			}
		}
	}

	b.WriteString("\n\n")
	b.WriteString(m.hintBar(
		hint{"↑↓", "select"},
		hint{"space", "add"},
		hint{"enter", "proceed"},
		hint{"ctrl+shift+t", "color theme"},
		hint{"esc", "cancel"},
	))

	if m.add.picked >= 0 {
		b.WriteString("   ")
		b.WriteString(m.theme.DoneStyle.Render("1 selected"))
	}

	b.WriteString("\n")
	b.WriteString(m.input.View())
	return b.String()
}

func (m Model) isSelected(i int) bool {
	return m.add.picked == i
}

func (m Model) fileRow(file string, atCursor, selected bool) string {
	cursor := "  "
	if atCursor {
		cursor = m.theme.InteractiveStyle.Render("> ")
	}

	box := m.theme.DimStyle.Render("[ ]")
	if selected {
		box = m.theme.DoneStyle.Render("[x]")
	}

	base := filepath.Base(file)
	name, ext := base, ""
	if trimmed, ok := strings.CutSuffix(base, ".torrent"); ok {
		name = trimmed
		ext = ".torrent"
	}

	nameStyle := m.theme.KeyStyle
	if atCursor {
		nameStyle = m.theme.InteractiveStyle
	}

	return cursor + box + " " + nameStyle.Render(name) + m.theme.DimStyle.Render(ext)
}
