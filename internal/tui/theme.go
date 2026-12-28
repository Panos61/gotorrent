package tui

import (
	"gotorrent/internal/config"
	"image/color"
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Style roles. Each token carries exactly one meaning; a color that means two
// things means neither.
//
//   brandStyle       — app identity: the wordmark, nothing else
//   liveStyle        — activity in flight: in-progress states, rates, counts
//   dimStyle         — labels / scaffolding
//   keyStyle         — content and headings: filenames, secondary metrics
//   errorStyle       — errors
//   interactiveStyle — interactive: prompt, cursor, command names, links
//   warnStyle        — paused / waiting / warning
//   doneStyle        — completed
//
// State colors are drawn only from liveStyle (running), warnStyle (stalled),
// doneStyle (finished) and errorStyle (failed) — never from brandStyle, so
// rebranding can never silently change what a state means.

type ColorTheme int

const (
	TokyoNight ColorTheme = iota
	Dracula
	OneDark
	Mocha
	Torrent
)

type Theme struct {
	BrandStyle       lipgloss.Style // app identity: the wordmark
	LiveStyle        lipgloss.Style // activity in flight: in-progress, rates, counts
	DimStyle         lipgloss.Style // labels / scaffolding
	KeyStyle         lipgloss.Style // content and headings
	ErrorStyle       lipgloss.Style // errors
	InteractiveStyle lipgloss.Style // interactive: prompt, cursor, command names
	WarnStyle        lipgloss.Style // paused / waiting
	DoneStyle        lipgloss.Style // completed
	GradientStart    string
	GradientEnd      string
}

var themeNames = [...]string{
	TokyoNight: "tokyo-night",
	Dracula:    "dracula",
	OneDark:    "one-dark",
	Mocha:      "mocha",
	Torrent:    "torrent",
}

type configSavedMsg struct {
	err error
}

func (m Model) switchTheme() (Model, tea.Cmd) {
	m.currentThemeIndex = (m.currentThemeIndex + 1) % len(themeNames)
	m.theme = getTheme(m.currentThemeIndex)
	m.cfg.Theme = themeNames[m.currentThemeIndex]

	return m, saveConfigCmd(m.cfg)
}

func saveConfigCmd(cfg config.Config) tea.Cmd {
	return func() tea.Msg {
		return configSavedMsg{err: config.Save(cfg)}
	}
}

func themeIndex(name string) int {
	if i := slices.Index(themeNames[:], name); i >= 0 {
		return i
	}

	return int(TokyoNight)
}

// blendColor linearly interpolates between two colors; t=0 returns a, t=1
// returns b.
func blendColor(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()

	lerp := func(x, y uint32) uint8 {
		return uint8(float64(x>>8)*(1-t) + float64(y>>8)*t)
	}

	return color.RGBA{R: lerp(ar, br), G: lerp(ag, bg), B: lerp(ab, bb), A: 0xff}
}
