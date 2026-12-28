package tui

import "charm.land/lipgloss/v2"

// Tokyo Night palette
var (
	tokyoNightBrand = lipgloss.NewStyle().Foreground(lipgloss.Color("#7aa2f7"))
	tokyoNightCmd   = lipgloss.NewStyle().Foreground(lipgloss.Color("#7dcfff"))
	tokyoNightDim   = lipgloss.NewStyle().Foreground(lipgloss.Color("#737aa2"))
	tokyoNightKey   = lipgloss.NewStyle().Foreground(lipgloss.Color("#c0caf5"))
	tokyoNightError = lipgloss.NewStyle().Foreground(lipgloss.Color("#f7768e"))
	tokyoNightLive  = lipgloss.NewStyle().Foreground(lipgloss.Color("#bb9af7"))
	tokyoNightWarn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#e0af68"))
	tokyoNightDone  = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ece6a"))

	tokyoNightGradientStart = "#7dcfff"
	tokyoNightGradientEnd   = "#9ece6a"
)

// Dracula palette
var (
	draculaBrand = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff79c6"))
	draculaCmd   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8be9fd"))
	draculaDim   = lipgloss.NewStyle().Foreground(lipgloss.Color("#6272a4"))
	draculaKey   = lipgloss.NewStyle().Foreground(lipgloss.Color("#f8f8f2"))
	draculaError = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff5555"))
	draculaLive  = lipgloss.NewStyle().Foreground(lipgloss.Color("#bd93f9"))
	draculaWarn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#f1fa8c"))
	draculaDone  = lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b"))

	draculaGradientStart = "#8be9fd"
	draculaGradientEnd   = "#50fa7b"
)

// Solarized Dark palette
var (
	solarizedBrand = lipgloss.NewStyle().Foreground(lipgloss.Color("#2aa198"))
	solarizedCmd   = lipgloss.NewStyle().Foreground(lipgloss.Color("#268bd2"))
	solarizedDim   = lipgloss.NewStyle().Foreground(lipgloss.Color("#586e75"))
	solarizedKey   = lipgloss.NewStyle().Foreground(lipgloss.Color("#93a1a1"))
	solarizedError = lipgloss.NewStyle().Foreground(lipgloss.Color("#dc322f"))
	solarizedLive  = lipgloss.NewStyle().Foreground(lipgloss.Color("#6c71c4"))
	solarizedWarn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#b58900"))
	solarizedDone  = lipgloss.NewStyle().Foreground(lipgloss.Color("#859900"))

	solarizedGradientStart = "#268bd2"
	solarizedGradientEnd   = "#859900"
)

// Catppuccin Mocha palette
var (
	mochaBrandStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#f5c2e7"))
	mochaCmdStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#89dceb"))
	mochaDimStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#7f849c"))
	mochaKeyStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd6f4"))
	mochaErrorStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#f38ba8"))
	mochaInteractiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#cba6f7"))
	mochaWarnStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#f9e2af"))
	mochaDoneStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1"))

	mochaGradientStart = "#89dceb"
	mochaGradientEnd   = "#a6e3a1"
)

// Torrent palette
var (
	torrentBrand = lipgloss.NewStyle().Foreground(lipgloss.Color("#22d3ee"))
	torrentCmd   = lipgloss.NewStyle().Foreground(lipgloss.Color("#7c9cff"))
	torrentDim   = lipgloss.NewStyle().Foreground(lipgloss.Color("#55708c"))
	torrentKey   = lipgloss.NewStyle().Foreground(lipgloss.Color("#d8e6f2"))
	torrentError = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff5c7c"))
	torrentLive  = lipgloss.NewStyle().Foreground(lipgloss.Color("#c77dff"))
	torrentWarn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffb454"))
	torrentDone  = lipgloss.NewStyle().Foreground(lipgloss.Color("#3ddc84"))

	torrentGradientStart = "#7c9cff"
	torrentGradientEnd   = "#3ddc84"
)

func getTheme(index int) Theme {
	switch index % 5 {
	case int(Dracula): // Dracula
		return Theme{
			BrandStyle:       draculaBrand,
			InteractiveStyle: draculaCmd,
			DimStyle:         draculaDim,
			KeyStyle:         draculaKey,
			ErrorStyle:       draculaError,
			LiveStyle:        draculaLive,
			WarnStyle:        draculaWarn,
			DoneStyle:        draculaDone,
			GradientStart:    draculaGradientStart,
			GradientEnd:      draculaGradientEnd,
		}
	case int(OneDark): // Solarized Dark
		return Theme{
			BrandStyle:       solarizedBrand,
			InteractiveStyle: solarizedCmd,
			DimStyle:         solarizedDim,
			KeyStyle:         solarizedKey,
			ErrorStyle:       solarizedError,
			LiveStyle:        solarizedLive,
			WarnStyle:        solarizedWarn,
			DoneStyle:        solarizedDone,
			GradientStart:    solarizedGradientStart,
			GradientEnd:      solarizedGradientEnd,
		}
	case int(Mocha): // Moc
		return Theme{
			BrandStyle:       mochaBrandStyle,
			InteractiveStyle: mochaCmdStyle,
			DimStyle:         mochaDimStyle,
			KeyStyle:         mochaKeyStyle,
			ErrorStyle:       mochaErrorStyle,
			LiveStyle:        mochaInteractiveStyle,
			WarnStyle:        mochaWarnStyle,
			DoneStyle:        mochaDoneStyle,
			GradientStart:    mochaGradientStart,
			GradientEnd:      mochaGradientEnd,
		}
	case int(Torrent): // Torrent
		return Theme{
			BrandStyle:       torrentBrand,
			InteractiveStyle: torrentCmd,
			DimStyle:         torrentDim,
			KeyStyle:         torrentKey,
			ErrorStyle:       torrentError,
			LiveStyle:        torrentLive,
			WarnStyle:        torrentWarn,
			DoneStyle:        torrentDone,
			GradientStart:    torrentGradientStart,
			GradientEnd:      torrentGradientEnd,
		}
	default: // TokyoNight
		return Theme{
			BrandStyle:       tokyoNightBrand,
			InteractiveStyle: tokyoNightCmd,
			DimStyle:         tokyoNightDim,
			KeyStyle:         tokyoNightKey,
			ErrorStyle:       tokyoNightError,
			LiveStyle:        tokyoNightLive,
			WarnStyle:        tokyoNightWarn,
			DoneStyle:        tokyoNightDone,
			GradientStart:    tokyoNightGradientStart,
			GradientEnd:      tokyoNightGradientEnd,
		}
	}
}
