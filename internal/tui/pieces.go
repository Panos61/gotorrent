package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

type pieceState int

const (
	pieceMissing pieceState = iota
	pieceInProgress
	pieceVerified
)

const pieceCell = "#"

// mockPieceMap is placeholder piece data for the download screen until the
// engine reports real piece states: v = verified, p = in progress, . = missing.
var mockPieceMap = []string{
	"vvv..vvvvvvvvvvvvv.vvvvvvvvvvvpvvvvpvvvvvvvvvvvv",
	"vvvpvvvvvvvvpvvvvvvvpp...p......................",
}

func mockPieceStates() [][]pieceState {
	rows := make([][]pieceState, len(mockPieceMap))
	for i, line := range mockPieceMap {
		row := make([]pieceState, len(line))
		for j, c := range line {
			switch c {
			case 'v':
				row[j] = pieceVerified
			case 'p':
				row[j] = pieceInProgress
			default:
				row[j] = pieceMissing
			}
		}
		rows[i] = row
	}
	return rows
}

// pieceStyles maps each piece state onto its theme role. In-flight pieces take
// the paused color while the transfer is paused, matching the progress bar.
func (m Model) pieceStyles() map[pieceState]lipgloss.Style {
	inProgress := m.theme.LiveStyle
	if m.torrentState() == TorrentPaused {
		inProgress = m.theme.WarnStyle
	}

	// Missing pieces are an empty track: the dim color pushed toward the
	// background so the grid reads as scaffolding, not content.
	track := blendColor(m.theme.DimStyle.GetForeground(), color.Black, 0.55)

	return map[pieceState]lipgloss.Style{
		pieceVerified:   m.theme.DoneStyle,
		pieceInProgress: inProgress,
		pieceMissing:    lipgloss.NewStyle().Foreground(track),
	}
}

func (m Model) renderPieces(pieces [][]pieceState) string {
	styles := m.pieceStyles()
	var b strings.Builder

	b.WriteString(m.theme.DimStyle.Render("pieces"))
	b.WriteString("\n")

	for _, row := range mockPieceStates() {
		for _, s := range row {
			b.WriteString(styles[s].Render(pieceCell))
		}
		b.WriteString("\n")
	}

	legend := []struct {
		state pieceState
		label string
	}{
		{pieceVerified, "verified"},
		{pieceInProgress, "in progress"},
		{pieceMissing, "missing"},
	}
	parts := make([]string, len(legend))
	for i, l := range legend {
		parts[i] = styles[l.state].Render(pieceCell) + " " + m.theme.DimStyle.Render(l.label)
	}
	b.WriteString(strings.Join(parts, "  "))

	return b.String()
}
