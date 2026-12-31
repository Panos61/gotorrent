package tui

import (
	"context"
	"errors"
	"gotorrent/internal/config"
	"gotorrent/internal/engine"
	"gotorrent/internal/engine/metainfo"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	cfg := config.Config{DownloadDir: t.TempDir()}
	m := InitialModel(context.Background(), cfg, engine.NewTransfer())
	m.current.path = "a.torrent"
	return m
}

func TestStartDownloadReportsFailure(t *testing.T) {
	m := newTestModel(t)
	// No piece length: Start fails before it touches the network or the disk.
	m.current.meta = metainfo.TorrentFile{}

	m, cmd := m.startDownload()
	if cmd == nil {
		t.Fatal("want a command that runs the transfer, got nil")
	}
	if got := m.torrentState(); got != TorrentConnecting {
		t.Errorf("state before the transfer runs = %v, want connecting", got)
	}

	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatal("want a batch: run the transfer and wait for it to connect")
	}
	for _, c := range batch {
		next, _ := m.Update(c())
		m = next.(Model)
	}
	if got := m.torrentState(); got != TorrentFailed {
		t.Errorf("state after failure = %v, want failed", got)
	}
}

func TestStartDownloadTwiceRunsOneTransfer(t *testing.T) {
	m := newTestModel(t)

	m, _ = m.startDownload()
	first := m.library.entries[0].transfer
	m, cmd := m.startDownload()

	if cmd != nil || m.library.entries[0].transfer != first {
		t.Error("second start of a running torrent must not create a transfer")
	}
}

func TestDownloadEndedMarksItsOwnEntry(t *testing.T) {
	m := newTestModel(t)
	m.library.entries = []libraryEntry{
		{path: "a.torrent", state: TorrentConnecting},
		{path: "b.torrent", state: TorrentConnecting},
	}
	m.library.open = 1

	m, _ = m.onDownloadEnded(downloadEndedMsg{path: "a.torrent", err: errors.New("boom")})

	if m.library.entries[0].state != TorrentFailed {
		t.Error("the entry that failed was not marked")
	}
	if m.library.entries[1].state != TorrentConnecting {
		t.Error("the open entry was marked, but it did not fail")
	}
}

func TestWaitConnected(t *testing.T) {
	transfer := engine.NewTransfer()
	transfer.Connected <- struct{}{}
	if got, want := waitConnectedCmd(transfer, "a.torrent")(), (connectedMsg{path: "a.torrent"}); got != want {
		t.Errorf("after an event: got %v, want %v", got, want)
	}

	close(transfer.Connected)
	if got := waitConnectedCmd(transfer, "a.torrent")(); got != nil {
		t.Errorf("after close: got %v, want nil", got)
	}
}

func TestOnConnected(t *testing.T) {
	m := newTestModel(t)
	m.library.entries = []libraryEntry{
		{path: "a.torrent", state: TorrentConnecting},
		{path: "b.torrent", state: TorrentConnecting},
		{path: "c.torrent", state: TorrentFailed},
	}
	m.library.open = 1

	m, _ = m.onConnected(connectedMsg{path: "a.torrent"})
	m, _ = m.onConnected(connectedMsg{path: "c.torrent"})

	want := []TorrentState{TorrentDownloading, TorrentConnecting, TorrentFailed}
	for i, e := range m.library.entries {
		if e.state != want[i] {
			t.Errorf("%s state = %v, want %v", e.path, e.state, want[i])
		}
	}
}
