package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) openHelp() (Model, tea.Cmd) {
	m.screen = Help
	return m, nil
}

// shortcutRow renders "  <key>   <description>" with the key column padded
// to a fixed width for alignment, mirroring commandRow's layout.
func (m Model) shortcutRow(key, desc string) string {
	const keyWidth = 16

	styled := "  " + m.theme.KeyStyle.Render(key)
	pad := max(keyWidth-lipgloss.Width(key), 1)
	return styled + strings.Repeat(" ", pad) + m.theme.DimStyle.Render(desc)
}

func (m Model) renderHelpContent() string {
	var b strings.Builder

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.KeyStyle.Render("help"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.DimStyle.Render("keyboard shortcuts"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("?", "show this help"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("esc", "return to home"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("ctrl+s", "settings"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("ctrl+shift+t", "cycle color theme"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("↑ / ↓", "move selection (add screen / dashboard)"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("← / →", "previous / next"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("space", "toggle file selection / pause download"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("enter", "confirm selection / start download"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("d", "open web dashboard"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("y", "copy dashboard pairing key"))
	b.WriteString("\n")
	b.WriteString(m.shortcutRow("ctrl+c", "quit"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.DimStyle.Render("commands"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("add", "[file-or-magnet]", "add a torrent, or browse if omitted"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("remove", "<id>", "stop and remove a torrent"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("quit", "", "exit"))
	b.WriteString("\n\n")

	b.WriteString(m.hintBar(
		hint{"esc", "back"},
	))

	return b.String()
}
