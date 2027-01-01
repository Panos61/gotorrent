package tui

import (
	"context"
	"gotorrent/internal/config"
	"gotorrent/internal/engine"
	"gotorrent/internal/engine/metainfo"
	"gotorrent/internal/engine/torrent"
	"gotorrent/internal/filescan"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	input textinput.Model

	add      addState
	current  currentTorrent
	library  libraryState
	settings settingsState

	ctx context.Context

	pulseFrame int
	width      int
	height     int

	screen Screen

	cfg               config.Config
	currentThemeIndex int
	theme             Theme
}

type addState struct {
	query        string
	results      []string
	cursor       int
	picked       int // -1 when nothing is picked
	scanning     bool
	spinnerFrame int
	err          string
}

// currentTorrent is the torrent being previewed or downloaded.
type currentTorrent struct {
	path    string
	meta    metainfo.TorrentFile
	saveDir string
}

type libraryEntry struct {
	id      int
	path    string
	meta    metainfo.TorrentFile
	saveDir string
	state   TorrentState
	err     error
	rate    int64
	// transfer is nil until the entry has been started.
	transfer *engine.Transfer
}

type libraryState struct {
	entries []libraryEntry
	cursor  int
	open    int
}

type settingsState struct {
	cursor int
	err    string
}

type Library struct {
	Torrent []torrent.Torrent
}

type TorrentState int

const (
	TorrentIdle TorrentState = iota
	TorrentSeeding
	TorrentDownloading
	TorrentPaused
	TorrentConnecting
	TorrentFailed
)

type Screen int

const (
	Home Screen = iota
	Add
	Preview
	Download
	Help
	Settings
)

func InitialModel(ctx context.Context, cfg config.Config, t *engine.Transfer) Model {
	themeName := cfg.Theme
	themeIdx := themeIndex(themeName)
	theme := getTheme(themeIdx)

	ti := textinput.New()
	ti.Prompt = "gotorrent> "
	ti.SetSuggestions([]string{"add", "remove", "quit"})
	ti.ShowSuggestions = true
	ti.Focus()

	styles := ti.Styles()
	styles.Focused.Prompt = theme.InteractiveStyle
	styles.Blurred.Prompt = theme.InteractiveStyle
	styles.Focused.Suggestion = theme.DimStyle
	styles.Blurred.Suggestion = theme.DimStyle
	ti.SetStyles(styles)

	saveDir := cfg.DownloadDir
	if saveDir == "" {
		saveDir, _ = filescan.DownloadsDir()
	}

	return Model{
		ctx:               ctx,
		input:             ti,
		add:               addState{picked: -1},
		current:           currentTorrent{saveDir: saveDir},
		library:           libraryState{open: -1},
		cfg:               cfg,
		currentThemeIndex: themeIdx,
		theme:             theme,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.input.Focus(), pulseTickCmd())
}
