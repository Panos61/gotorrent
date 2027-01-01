package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) returnToHome() (Model, tea.Cmd) {
	m.screen = Home
	return m, nil
}

func (m Model) renderHomeContent() string {
	var b strings.Builder

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n")
	b.WriteString(m.theme.LiveStyle.Render("happy torrenting! :)"))
	b.WriteString("\n\n")

	// b.WriteString(m.theme.WarnStyle.Render("✨ v0.2.0 available — run gotorrent update to see what's new"))
	// b.WriteString("\n\n")

	b.WriteString(m.renderLibrary())
	b.WriteString(m.theme.DimStyle.Render("no torrents yet. add one to get started:"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("add", "[file-or-magnet]", "optional — omit to browse"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.DimStyle.Render("other commands"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("remove", "<id>", "stop and remove a torrent"))
	b.WriteString("\n")
	b.WriteString(m.commandRow("quit", "", "exit"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.DimStyle.Render("──── web dashboard " + strings.Repeat("─", 28)))
	b.WriteString("\n")
	b.WriteString(m.theme.DimStyle.Render("url  "))
	b.WriteString(m.theme.KeyStyle.Render("http://localhost:5173"))
	b.WriteString("\n")
	b.WriteString(m.theme.DimStyle.Render("key  "))
	b.WriteString(m.theme.InteractiveStyle.Render("7f3a-9c21-be40-15dd"))
	b.WriteString("\n")
	b.WriteString(m.theme.DimStyle.Render("     pairs any browser on your lan"))
	b.WriteString("\n\n")
	if len(m.library.entries) > 0 {
		b.WriteString(m.hintBar(
			hint{"?", "help"},
			hint{"↑ / ↓", "select"},
			hint{"space", "open"},
			hint{"ctrl+s", "settings"},
			hint{"ctrl+c", "exit"},
		))
	} else {
		b.WriteString(m.hintBar(
			hint{"?", "help"},
			hint{"ctrl+s", "settings"},
			hint{"ctrl+c", "exit"},
		))
	}
	b.WriteString("\n\n")

	if m.add.scanning {
		frame := spinnerFrames[m.add.spinnerFrame%len(spinnerFrames)]
		b.WriteString(m.theme.LiveStyle.Render(string(frame)))
		b.WriteString(" ")
		b.WriteString(m.theme.DimStyle.Render("searching for "))
		b.WriteString(m.theme.KeyStyle.Render(m.add.query))
		b.WriteString("\n\n")
	}

	if m.add.err != "" {
		b.WriteString(m.theme.ErrorStyle.Render(fmt.Sprintf("✗ error: %s", m.add.err)))
		b.WriteString("\n\n")
	}

	b.WriteString(m.input.View())
	return b.String()
}

// commandRow renders "  <name> <args>   <description>" with the name in the
// command color and the usage column padded to a fixed width for alignment.
func (m Model) commandRow(name, args, desc string) string {
	const usageWidth = 16

	usage := name
	if args != "" {
		usage += " " + args
	}

	styled := "  " + m.theme.InteractiveStyle.Render(name)
	if args != "" {
		styled += " " + m.theme.DimStyle.Render(args)
	}

	if desc == "" {
		return styled
	}

	pad := max(usageWidth-lipgloss.Width(usage), 1)
	return styled + strings.Repeat(" ", pad) + m.theme.DimStyle.Render(desc)
}
