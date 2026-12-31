package engine

import (
	"context"
	"gotorrent/internal/engine/metainfo"
	"gotorrent/internal/engine/p2p"
	"gotorrent/internal/engine/torrent"
	"gotorrent/internal/engine/tracker"
	"log"
	"sync"
	"time"
)

// Transfer coordinates one torrent's transfer: it announces to the tracker,
// connects to the returned peers, and moves pieces in both directions.
type Transfer struct {
	PeerID    [p2p.IDLen]byte
	Connected chan struct{}
	Err       error
	Cancel    context.CancelFunc

	mu      sync.Mutex // guards torrent
	torrent *torrent.Torrent
}

// BytesDone returns the number of verified bytes and the fraction, from 0 to 1,
// of the whole they make up. Both are zero until Start has created the torrent.
func (t *Transfer) BytesDone(info metainfo.Info) (int, float64) {
	t.mu.Lock()
	tor := t.torrent
	t.mu.Unlock()

	if tor == nil {
		return 0, 0
	}
	return tor.BytesDone(info)
}

func NewTransfer() *Transfer {
	return &Transfer{
		PeerID:    p2p.GenerateID(),
		Connected: make(chan struct{}, 1),
		Err:       nil,
	}
}

func appendUniquePeers(peers []p2p.Addr, peer p2p.Addr) []p2p.Addr {
	for _, p := range peers {
		if p.IP.Equal(peer.IP) && p.Port == peer.Port {
			return peers
		}
	}
	return append(peers, peer)
}

// Start runs the transfer and blocks until it fails or ctx is cancelled.
func (t *Transfer) Start(fileMetadata metainfo.TorrentFile, ctx context.Context) error {
	defer t.Stop()
	defer close(t.Connected)

	index := 0
	index++

	torrent, err := torrent.NewTorrent(index, fileMetadata.Info)
	if err != nil {
		return err
	}
	defer torrent.Close()

	t.mu.Lock()
	t.torrent = torrent
	t.mu.Unlock()

	td := tracker.NewClient(fileMetadata.AnnounceURL, fileMetadata.InfoHash, t.PeerID)
	var peers []p2p.Addr

	announceResp, err := td.Announce(ctx, tracker.Progress{
		Left:  int(fileMetadata.Info.Length),
		Event: tracker.EventStarted,
	})
	if err != nil {
		return err
	}

	for _, p := range announceResp.Peers {
		peers = appendUniquePeers(peers, p)
	}

	outCh := make(chan tracker.Response)
	forceCh := make(chan struct{})
	announceInterval := time.Duration(announceResp.Interval) * time.Second

	go td.RunAnnounceLoop(ctx, announceInterval, tracker.Progress{
		Left: int(fileMetadata.Info.Length),
	}, forceCh, outCh)

	dialTimout := 2 * time.Minute
	hsTimeout := 3 * time.Minute

	// The loop blocks on its send until someone receives
	go func() {
		for tr := range outCh {
			currentPeersLen := len(peers)
			for _, p := range tr.Peers {
				peers = appendUniquePeers(peers, p)
			}
			newPeers := peers[currentPeersLen:]
			if len(newPeers) > 0 {
				p2p.ConnListener(ctx, newPeers, torrent, fileMetadata.InfoHash, t.PeerID, dialTimout, hsTimeout)
			}
		}
	}()

	conns := p2p.ConnListener(ctx, peers, torrent, fileMetadata.InfoHash, t.PeerID, dialTimout, hsTimeout)
	if len(conns) != 0 {
		t.Connected <- struct{}{}
	}

	defer func() {
		for _, c := range conns {
			c.Conn.Close()
		}
	}()

	select {
	case <-torrent.Done():
		if _, err := td.Announce(ctx, tracker.Progress{
			Left:  0,
			Event: tracker.EventCompleted,
		}); err != nil {
			log.Printf("completed announce failed: %v", err)
		}
	case <-ctx.Done():
		return nil
	}

	<-ctx.Done()
	return nil
}

func (t *Transfer) Stop() {
	if t == nil || t.Cancel == nil {
		return
	}
	t.Cancel()
}
