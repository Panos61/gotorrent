package p2p

import (
	"context"
	"gotorrent/internal/engine/torrent"
	"log"
	"time"
)

const (
	superviseInterval = time.Second
	// blockTimeout is how long a peer may take to deliver one 16 KiB block.
	blockTimeout = 30 * time.Second
)

// supervise covers what message handlers cannot: they only run when a peer
// sends something, so they never notice silence, and never wake an idle peer
// when another one gives its blocks back.
func supervise(ctx context.Context, conns []*Conn, t *torrent.Torrent) {
	ticker := time.NewTicker(superviseInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.Done():
			return
		case now := <-ticker.C:
			checkPeers(conns, t, now)
		}
	}
}

// checkPeers drops peers that owe us a block for too long and gives idle peers
// something to do. Closing a connection makes its readLoop end, which releases
// the blocks.
func checkPeers(conns []*Conn, t *torrent.Torrent, now time.Time) {
	t.Mu.Lock()
	defer t.Mu.Unlock()

	oldest := t.OldestRequests()
	for _, c := range conns {
		if c.closed {
			continue
		}

		if requestedAt, busy := oldest[c.addr()]; busy {
			if now.Sub(requestedAt) > blockTimeout {
				log.Printf("dropping %s: no block for %s", c.addr(), blockTimeout)
				c.Conn.Close()
			}
			continue
		}

		if err := c.requestNext(t); err != nil {
			log.Printf("dropping %s: %v", c.addr(), err)
			c.Conn.Close()
		}
	}
}
