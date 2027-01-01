package tui

import (
	"context"
	"fmt"
	"gotorrent/internal/engine"
	"gotorrent/internal/engine/metainfo"
	"image/color"
	"log"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// downloadEndedMsg reports that a transfer stopped running. A nil err means it
// was cancelled, not that the download completed.
type downloadEndedMsg struct {
	path string
	err  error
}

// runTransferCmd runs a transfer off the update loop. path identifies the
// library entry the result belongs to.
func runTransferCmd(ctx context.Context, transfer *engine.Transfer, path string, meta metainfo.TorrentFile) tea.Cmd {
	return func() tea.Msg {
		return downloadEndedMsg{path: path, err: transfer.Start(meta, ctx)}
	}
}

// connectedMsg reports that a transfer has at least one connected peer.
type connectedMsg struct {
	path string
}

// waitConnectedCmd waits for a transfer to connect. If the transfer ends first
// the channel is closed and there is nothing to report: downloadEndedMsg
// already covers that.
func waitConnectedCmd(transfer *engine.Transfer, path string) tea.Cmd {
	return func() tea.Msg {
		if _, ok := <-transfer.Connected; !ok {
			return nil
		}
		return connectedMsg{path: path}
	}
}

// startDownload adds the current torrent to the library if needed and starts
// its transfer in the background.
func (m Model) startDownload() (Model, tea.Cmd) {
	idx := slices.IndexFunc(m.library.entries, func(e libraryEntry) bool {
		return e.path == m.current.path
	})
	if idx < 0 {
		m.library.entries = append(m.library.entries, libraryEntry{
			id:      len(m.library.entries) + 1,
			path:    m.current.path,
			meta:    m.current.meta,
			saveDir: m.current.saveDir,
		})
		idx = len(m.library.entries) - 1
	}
	m.library.open = idx
	m.screen = Download

	// Already running: a second transfer would write to the same file.
	switch m.library.entries[idx].state {
	case TorrentConnecting, TorrentDownloading, TorrentPaused, TorrentSeeding:
		return m, nil
	}

	m.library.entries[idx].err = nil
	m = m.setTorrentState(TorrentConnecting)

	ctx, cancel := context.WithCancel(m.ctx)
	transfer := engine.NewTransfer()
	transfer.Cancel = cancel
	m.library.entries[idx].transfer = transfer

	return m, tea.Batch(
		runTransferCmd(ctx, transfer, m.current.path, m.current.meta),
		waitConnectedCmd(transfer, m.current.path),
	)
}

// onConnected moves a torrent from connecting to downloading. Commands run
// concurrently, so this may arrive after the transfer has already failed; any
// state other than connecting is left alone.
func (m Model) onConnected(msg connectedMsg) (Model, tea.Cmd) {
	for i := range m.library.entries {
		entry := &m.library.entries[i]
		if entry.path == msg.path && entry.state == TorrentConnecting {
			entry.state = TorrentDownloading
		}
	}
	return m, nil
}

// onDownloadEnded applies the result of a transfer that stopped running.
func (m Model) onDownloadEnded(msg downloadEndedMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		m = m.failTorrent(msg.path, msg.err)
	}
	return m, nil
}

func (m Model) updateDownload(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	if msg.String() != "space" {
		return m, nil, false
	}
	if m.torrentState() != TorrentDownloading && m.torrentState() != TorrentPaused {
		return m, nil, true
	}

	var cmd tea.Cmd
	if m.torrentState() == TorrentDownloading {
		m, cmd = m.runPause()
	} else {
		m, cmd = m.runContinue()
	}
	return m, cmd, true
}

func (m Model) runContinue() (Model, tea.Cmd) {
	return m.setTorrentState(TorrentDownloading), nil
}

func (m Model) runPause() (Model, tea.Cmd) {
	return m.setTorrentState(TorrentPaused), nil
}

func (m Model) pausedColor() color.Color {
	return m.theme.WarnStyle.GetForeground()
}

// pulseTickMsg drives the "breathing" animation on the live status dot.
type pulseTickMsg struct{}

func pulseTickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
		return pulseTickMsg{}
	})
}

// onPulseTick advances the breathing animation. The tick loop is started once
// in Init; starting another would double the pulse speed.
func (m Model) onPulseTick() (Model, tea.Cmd) {
	m.pulseFrame++
	return m, pulseTickCmd()
}

// pulseBrightness maps the current pulse frame onto a 0-1 blip: a near-instant
// rise, an eased decay, then a rest at 0 until the next beat.
func (m Model) pulseBrightness() float64 {
	const (
		period = 25 // frames per beat, ~2s at 80ms
		rise   = 0.05
		decay  = 0.25
	)
	p := float64(m.pulseFrame%period) / period

	switch {
	case p < rise:
		return p / rise
	case p < rise+decay:
		return math.Pow(1-(p-rise)/decay, 2)
	}
	return 0
}

func (m Model) pulseDot(style lipgloss.Style) string {
	return m.pulseGlyph("●", style)
}

// pulseGlyph renders glyph in the given style's color, glinting toward the
// theme's bright content color on each beat so it never fades out.
func (m Model) pulseGlyph(glyph string, style lipgloss.Style) string {
	const maxGlint = 0.7

	base := style.GetForeground()
	highlight := m.theme.KeyStyle.GetForeground()
	glyphColor := blendColor(base, highlight, maxGlint*m.pulseBrightness())

	return lipgloss.NewStyle().Foreground(glyphColor).Render(glyph)
}

func (m Model) statusBadge() string {
	switch m.torrentState() {
	case TorrentConnecting:
		frame := spinnerFrames[m.pulseFrame%len(spinnerFrames)]
		return m.theme.WarnStyle.Render(string(frame) + " connecting to tracker")
	case TorrentSeeding:
		return m.pulseGlyph("↑", m.theme.DoneStyle) + m.theme.DoneStyle.Render(" seeding")
	case TorrentDownloading:
		return m.pulseDot(m.theme.LiveStyle) + m.theme.LiveStyle.Render(" downloading")
	case TorrentPaused:
		return m.theme.WarnStyle.Render("‖ paused")
	case TorrentFailed:
		return m.theme.ErrorStyle.Render("✗ error")
	}

	return ""
}

func (m Model) renderDownloadContent() string {
	var b strings.Builder

	state := m.torrentState()

	b.WriteString(m.theme.BrandStyle.Render("gotorrent"))
	b.WriteString(" ")
	b.WriteString(m.theme.DimStyle.Render("v0.1"))
	b.WriteString("\n\n")

	b.WriteString(m.theme.KeyStyle.Render(filepath.Base(m.current.path)))
	b.WriteString("\n")
	b.WriteString(m.statusBadge())
	b.WriteString("\n\n")

	info := m.current.meta.Info
	totalSize := humanBytes(info.Length)

	barStart := color.Color(lipgloss.Color(m.theme.GradientStart))
	barEnd := color.Color(lipgloss.Color(m.theme.GradientEnd))

	switch state {
	case TorrentSeeding:
		barStart = m.theme.DoneStyle.GetForeground()
		barEnd = m.theme.DoneStyle.GetForeground()
	case TorrentPaused:
		barStart = m.pausedColor()
		barEnd = m.pausedColor()
	}

	bar := progress.New(
		progress.WithWidth(40),
		progress.WithColors(barStart, barEnd),
		progress.WithFillCharacters('━', '━'),
		progress.WithoutPercentage(),
	)

	bytesDone, pct := 0, 0.0
	if i := m.openLibraryEntry(); i >= 0 && m.library.entries[i].transfer != nil {
		bytesDone, pct = m.library.entries[i].transfer.BytesDone(info)
		log.Println("bytes done", bytesDone)
	}

	if state == TorrentSeeding {
		pct = 1
	}

	pctStyle := m.theme.KeyStyle.Bold(true)
	switch {
	case pct >= 1:
		pctStyle = m.theme.DoneStyle.Bold(true)
	case state == TorrentPaused:
		pctStyle = m.theme.WarnStyle.Bold(true)
	}

	if state != TorrentConnecting {
		b.WriteString(bar.ViewAs(pct))
		b.WriteString("  ")
		b.WriteString(pctStyle.Render(
			fmt.Sprintf("%d%%", int(pct*100)),
		))
		b.WriteString("  ")

		b.WriteString(m.theme.KeyStyle.Render(humanBytes(int64(bytesDone))))
		b.WriteString(m.theme.DimStyle.Render(" / " + totalSize))
		b.WriteString("\n\n")
	} else {
		b.WriteString(m.theme.InteractiveStyle.Render(m.current.meta.AnnounceURL))
		b.WriteString("\n")
		b.WriteString(m.theme.DimStyle.Render("sent info_hash · awaiting peer list"))
		b.WriteString("\n\n")
	}

	writeField := func(
		label string,
		value string,
		secondary string,
		primary bool,
	) {
		b.WriteString(
			m.theme.DimStyle.Render(fmt.Sprintf("%-9s", label)),
		)

		valueStyle := m.theme.KeyStyle

		if state == TorrentPaused {
			valueStyle = m.theme.DimStyle
		} else if primary {
			valueStyle = m.theme.LiveStyle
		}

		b.WriteString(valueStyle.Render(value))

		if secondary != "" {
			b.WriteString("  ")
			b.WriteString(m.theme.KeyStyle.Render(secondary))
		}
		b.WriteString("\n")
	}

	switch state {
	case TorrentConnecting:
		writeField("event", "", "started", true)
		writeField("timeout", "", "15 sec", true)
		writeField("elapsed", "", "2 sec", true)
	case TorrentSeeding:
		writeField("speed", "↑ 0.8 MB/s", "", true)
		writeField("peers", "5 leeching", "· 38 found", true)
		writeField("ratio", "1.4", "", false)
	case TorrentPaused:
		writeField("speed", "-- paused --", "", false)
		writeField("peers", "12 connected", "· 38 found", false)
		writeField("eta", "--", "", false)
	default:
		writeField("speed", "↓ 4.2 MB/s", "↑ 0.8 MB/s", true)
		writeField("peers", "12 active", "· 38 found", true)
		writeField("eta", "~4 min 53 sec", "", false)
	}

	if state != TorrentConnecting {
		b.WriteString("\n")
		b.WriteString(m.renderPieces(mockPieceStates()))
		b.WriteString("\n")
	}

	// b.WriteString(m.theme.ErrorStyle.Render("✗ error   "))
	// b.WriteString(m.theme.DimStyle.Render("failed to reach tracker (F85149)"))

	b.WriteString("\n\n\n")

	switch state {
	case TorrentSeeding:
		b.WriteString(m.hintBar(
			hint{"ctrl+shift+t", "color theme"},
			hint{"esc", "back"},
		))
	case TorrentDownloading:
		b.WriteString(m.hintBar(
			hint{"space", "pause download"},
			hint{"ctrl+shift+t", "color theme"},
			hint{"esc", "cancel"},
		))
	default:
		b.WriteString(m.hintBar(
			hint{"space", "continue download"},
			hint{"ctrl+shift+t", "color theme"},
			hint{"esc", "cancel"},
		))
	}

	return b.String()
}
