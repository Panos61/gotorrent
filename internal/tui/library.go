package tui

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type libraryRow struct {
	state  TorrentState
	file   string
	info   string
	pct    float64
	detail string
}

// var mockLibrary = []libraryRow{
// 	{TorrentSeeding, "ubuntu-26.04-desktop-arm64.iso.torrent", "0.8 MB/s · ratio 1.4", 1, "3.1 GB"},
// 	{TorrentDownloading, "ubuntu-26.04-desktop-amd64.iso.torrent", "", 0.62, "1.9 / 3.1 GB · ~4 min"},
// 	{TorrentPaused, "debian-13.1-amd64-netinst.iso.torrent", "", 0.27, "0.2 / 0.7 GB"},
// }

func (m Model) selectLibraryFile(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	// While a command is being typed, every key belongs to the input.
	if m.input.Value() != "" {
		return m, nil, false
	}

	switch msg.String() {
	case "up":
		if m.library.cursor > 0 {
			m.library.cursor--
		}
		return m, nil, true

	case "down":
		if m.library.cursor < len(m.library.entries)-1 {
			m.library.cursor++
		}
		return m, nil, true

	case "space":
		return m.openLibraryRow(), nil, true
	}

	return m, nil, false
}

// openLibraryRow shows the download screen for the row under the cursor,
// filled from its mock data until rows come from real transfers.
func (m Model) openLibraryRow() Model {
	if m.library.cursor >= len(m.library.entries) {
		return m
	}
	row := m.library.entries[m.library.cursor]

	m.current = currentTorrent{path: row.path, meta: row.meta, saveDir: m.current.saveDir}
	m.library.open = m.library.cursor
	m.screen = Download
	return m
}

// openEntry is the library row the download screen is showing, or -1 when the
// screen is open on nothing.
func (m Model) openLibraryEntry() int {
	if m.library.open < 0 || m.library.open >= len(m.library.entries) {
		return -1
	}
	return m.library.open
}

func (m Model) torrentState() TorrentState {
	i := m.openLibraryEntry()
	if i < 0 {
		return TorrentIdle
	}
	return m.library.entries[i].state
}

func (m Model) setTorrentState(s TorrentState) Model {
	if i := m.openLibraryEntry(); i >= 0 {
		m.library.entries[i].state = s
	}
	return m
}

// failTorrent marks the entry with the given path as failed. It may not be the
// one currently open.
func (m Model) failTorrent(path string, err error) Model {
	for i := range m.library.entries {
		if m.library.entries[i].path == path {
			m.library.entries[i].state = TorrentFailed
			m.library.entries[i].err = err
		}
	}
	return m
}

func (m Model) renderStats() string {
	var active, completed int
	var rate int64
	for _, e := range m.library.entries {
		switch e.state {
		case TorrentDownloading, TorrentConnecting:
			active++
		case TorrentSeeding:
			completed++
		}
		rate += e.rate
	}

	var b strings.Builder
	b.WriteString(m.theme.KeyStyle.Render(fmt.Sprintf("%d", active)))
	b.WriteString(m.theme.DimStyle.Render(" active · "))
	b.WriteString(m.theme.KeyStyle.Render(fmt.Sprintf("%d", completed)))
	b.WriteString(m.theme.DimStyle.Render(" done · "))
	b.WriteString(m.theme.LiveStyle.Render(humanRate(rate)))
	b.WriteString(m.theme.DimStyle.Render(" down"))
	b.WriteString("\n\n")
	return b.String()
}

func (m Model) renderRow(row libraryRow, atCursor bool) string {
	var (
		b          strings.Builder
		glyph      string
		label      string
		style      lipgloss.Style
		pctStyle   lipgloss.Style
		start, end color.Color
	)

	switch row.state {
	case TorrentSeeding:
		glyph = m.pulseGlyph("↑", m.theme.DoneStyle)
		label, style, pctStyle = "seeding", m.theme.DoneStyle, m.theme.DoneStyle
		start, end = m.theme.DoneStyle.GetForeground(), m.theme.DoneStyle.GetForeground()
	case TorrentDownloading:
		glyph = m.pulseGlyph("●", m.theme.LiveStyle)
		label, style, pctStyle = "downloading", m.theme.LiveStyle, m.theme.KeyStyle
		start, end = lipgloss.Color(m.theme.GradientStart), lipgloss.Color(m.theme.GradientEnd)
	case TorrentPaused:
		glyph = m.theme.WarnStyle.Render("‖")
		label, style, pctStyle = "paused", m.theme.WarnStyle, m.theme.WarnStyle
		start, end = m.pausedColor(), m.pausedColor()
	}

	cursor := " "
	if atCursor {
		cursor = m.theme.InteractiveStyle.Render(">")
	}

	b.WriteString(cursor)
	b.WriteString(" ")
	b.WriteString(glyph)
	b.WriteString(style.Render(" " + label + " · " + row.file))
	if row.info != "" {
		b.WriteString(m.theme.DimStyle.Render(" · " + row.info))
	}

	b.WriteString("\n")
	b.WriteString("  ")
	b.WriteString(m.libraryProgress(row.pct, start, end, pctStyle, row.detail))
	b.WriteString("\n\n")
	return b.String()
}

func (m Model) renderLibrary() string {
	var b strings.Builder

	b.WriteString(m.renderStats())
	b.WriteString(m.theme.DimStyle.Render("──── library " + strings.Repeat("─", 28)))
	b.WriteString("\n")

	for i, entry := range m.library.entries {
		row := libraryRow{
			state: entry.state,
			file:  filepath.Base(entry.path),
		}
		if entry.transfer != nil {
			done, pct := entry.transfer.BytesDone(entry.meta.Info)
			row.pct = pct
			row.detail = humanBytes(int64(done)) + " / " + humanBytes(entry.meta.Info.Length)
		}
		b.WriteString(m.renderRow(row, m.library.cursor == i))
	}

	return b.String()
}

// libraryProgress renders the indented progress line under a library row:
// bar, percentage in pctStyle, then dimmed detail text.
func (m Model) libraryProgress(pct float64, start, end color.Color, pctStyle lipgloss.Style, detail string) string {
	bar := progress.New(
		progress.WithWidth(30),
		progress.WithColors(start, end),
		progress.WithFillCharacters('━', '━'),
		progress.WithoutPercentage(),
	)

	return "  " + bar.ViewAs(pct) +
		"  " + pctStyle.Bold(true).Render(fmt.Sprintf("%3d%%", int(pct*100))) +
		"  " + m.theme.DimStyle.Render(detail)
}
