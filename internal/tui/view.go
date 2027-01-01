package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type hint struct {
	key   string
	label string
}

func (m Model) hintBar(hints ...hint) string {
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = m.theme.KeyStyle.Render(h.key) + " " + m.theme.DimStyle.Render(h.label)
	}
	return strings.Join(parts, "   ")
}

func (m Model) navigatePrev() (Model, tea.Cmd) {
	// Settings is not a step in the add flow, so it has no previous screen.
	if m.screen > Home && m.screen != Settings {
		m.screen--
	}
	return m, nil
}

// todo: add a way to navigate directly to the download screen, without having to go through the add/preview screens. This is useful for resuming downloads.
func (m Model) navigateNext() (Model, tea.Cmd) {
	if m.add.results != nil && m.screen < Preview {
		m.screen++
		if m.screen == Preview && m.add.picked < 0 {
			m.screen--
		}
	}

	if i := m.openLibraryEntry(); m.screen < Download && i >= 0 && m.library.entries[i].path == m.current.path {
		m.screen++
	}

	return m, nil
}

func (m Model) View() tea.View {
	var content string
	switch m.screen {
	case Home:
		content = m.renderHomeContent()
	case Add:
		content = m.renderAddContent()
	case Preview:
		content = m.renderPreviewContent()
	case Download:
		content = m.renderDownloadContent()
	case Settings:
		content = m.renderSettingsContent()
	case Help:
		content = m.renderHelpContent()
	default:
		content = m.renderHomeContent()
	}

	v := tea.NewView(m.fitToWindow(content))
	v.AltScreen = true
	// Capturing the mouse stops the terminal from scrolling its own
	// scrollback on wheel events, so the app behaves like a fixed window.
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "gotorrent"
	return v
}

// fitToWindow clips content to the terminal size so it never overflows the
// screen. Before the first WindowSizeMsg arrives the content is returned as is.
func (m Model) fitToWindow(content string) string {
	if m.width <= 0 || m.height <= 0 {
		return content
	}
	return lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.height).
		Render(content)
}
