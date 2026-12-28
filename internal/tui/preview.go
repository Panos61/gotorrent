package tui

import (
	"errors"
	"fmt"
	"gotorrent/internal/filescan"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ncruces/zenity"
)

type fileSelectedMsg struct {
	path string
}

type filePickerCanceledMsg struct{}

type filePickerErrorMsg struct {
	err error
}

// updatePreview handles the key presses that belong to the preview screen. The
// bool reports whether the key was consumed; anything it declines falls
// through to the command line.
func (m Model) updatePreview(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	switch msg.String() {
	case "tab":
		return m, m.openFilePicker(), true

	case "enter":
		var cmd tea.Cmd
		m, cmd = m.startDownload()
		return m, cmd, true
	}

	return m, nil, false
}

func (m Model) openFilePicker() tea.Cmd {
	return func() tea.Msg {
		path, err := zenity.SelectFileSave(
			zenity.Title("Select folder"),
			zenity.Directory(),
		)

		if errors.Is(err, zenity.ErrCanceled) {
			return filePickerCanceledMsg{}
		}

		if err != nil {
			return filePickerErrorMsg{err: err}
		}

		return fileSelectedMsg{path: path}
	}
}

func (m Model) renderPreviewContent() string {
	var b strings.Builder

	info := m.current.meta.Info

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.KeyStyle.Render(filepath.Base(m.current.path)))
	b.WriteString("\n")

	pieces := len(info.Pieces) / 20
	summary := fmt.Sprintf("%s  ·  %d pieces  ·  %s each",
		humanBytes(info.Length), pieces, humanBytes(info.PieceLength))
	b.WriteString(m.theme.DimStyle.Render(summary))
	b.WriteString("\n\n")

	writeField := func(label string, style lipgloss.Style, value string) {
		if value == "" {
			return
		}
		b.WriteString(m.theme.DimStyle.Render(fmt.Sprintf("%-9s ", label)))
		b.WriteString(style.Render(value))
		b.WriteString("\n")
	}

	writeField("announce", m.theme.InteractiveStyle, m.current.meta.AnnounceURL)
	writeField("comment", m.theme.KeyStyle, m.current.meta.Comment)
	writeField("hash", m.theme.DimStyle, m.current.meta.Hash)
	b.WriteString("\n")

	b.WriteString(m.savePathBar(filescan.ShortenHome(m.current.saveDir)))
	b.WriteString("\n\n")

	b.WriteString(m.hintBar(
		hint{"enter", "start download"},
		hint{"tab", "edit save path"},
		hint{"ctrl+shift+t", "color theme"},
		hint{"esc", "cancel"},
	))

	return b.String()
}

const savePathBoxWidth = 64

func (m Model) savePathBar(path string) string {
	left := m.theme.DimStyle.Render("save to") + "   " + m.theme.WarnStyle.Render(path)
	edit := m.theme.DimStyle.Render("tab to edit")

	gap := max(savePathBoxWidth-lipgloss.Width(left)-lipgloss.Width(edit), 1)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.DimStyle.GetForeground()).
		Padding(0, 2).
		Render(left + strings.Repeat(" ", gap) + edit)
}
