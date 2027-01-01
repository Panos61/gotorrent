package tui

import (
	"gotorrent/internal/filescan"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	settingUpload = iota
	settingTheme
	settingDownloadDir
	settingCount
)

type settingRow struct {
	label string
	value string
}

func (m Model) openSettings() (Model, tea.Cmd) {
	m.screen = Settings
	m.settings.err = ""
	return m, nil
}

func (m Model) updateSettings(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	switch msg.String() {
	case "up":
		if m.settings.cursor > 0 {
			m.settings.cursor--
		}
	case "down":
		if m.settings.cursor < settingCount-1 {
			m.settings.cursor++
		}
	case "enter", "space":
		m, cmd := m.changeSetting()
		return m, cmd, true
	}

	return m, nil, true
}

func (m Model) changeSetting() (Model, tea.Cmd) {
	m.settings.err = ""

	switch m.settings.cursor {
	case settingUpload:
		m.cfg.UploadToPeers = !m.cfg.UploadToPeers
		return m, saveConfigCmd(m.cfg)
	case settingTheme:
		return m.switchTheme()
	case settingDownloadDir:
		return m, m.openFilePicker()
	}

	return m, nil
}

func (m Model) settingRows() [settingCount]settingRow {
	upload := "off"
	if m.cfg.UploadToPeers {
		upload = "on"
	}

	return [settingCount]settingRow{
		settingUpload:      {label: "Upload to peers", value: upload},
		settingTheme:       {label: "Theme", value: themeNames[m.currentThemeIndex]},
		settingDownloadDir: {label: "Download folder", value: filescan.ShortenHome(m.current.saveDir)},
	}
}

func (m Model) renderSetting(row settingRow, atCursor bool) string {
	const labelWidth = 19

	cursor, labelStyle := " ", m.theme.DimStyle
	if atCursor {
		cursor, labelStyle = m.theme.InteractiveStyle.Render(">"), m.theme.InteractiveStyle
	}

	pad := max(labelWidth-lipgloss.Width(row.label), 1)

	return cursor + " " + labelStyle.Render(row.label) + strings.Repeat(" ", pad) +
		m.theme.KeyStyle.Render(row.value) + "\n"
}

func (m Model) renderSettingsContent() string {
	var b strings.Builder

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.KeyStyle.Render("settings"))
	b.WriteString("\n")
	b.WriteString(m.theme.DimStyle.Render("configure the gotorrent client settings"))
	b.WriteString("\n\n")

	for i, row := range m.settingRows() {
		b.WriteString(m.renderSetting(row, m.settings.cursor == i))
	}

	if m.settings.err != "" {
		b.WriteString("\n")
		b.WriteString(m.theme.ErrorStyle.Render(m.settings.err))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(m.hintBar(
		hint{"↑ / ↓", "select"},
		hint{"enter", "change"},
		hint{"esc", "back"},
	))

	return b.String()
}
