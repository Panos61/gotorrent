package p2p

import (
	"context"
	"fmt"
	"gotorrent/internal/engine/torrent"
	"log"
	"net"
	"sync"
	"time"
)

type Conn struct {
	Conn   net.Conn
	PeerID [20]byte
	Client
	Peer

	// Both are guarded by Torrent.Mu.
	closed    bool // readLoop has ended; never lend this peer a block again
	badPieces int  // pieces that failed their hash when this peer finished them
}

// addr identifies this connection as the owner of the blocks it was asked for.
func (c *Conn) addr() string {
	return c.Conn.RemoteAddr().String()
}

type Client struct {
	AmChoked     bool
	AmInterested bool
}

type DialResult struct {
	Addr string
	Conn net.Conn
	Err  error
}

type HandshakeResult struct {
	Addr   string
	Conn   net.Conn
	PeerID [20]byte
	Err    error
}

func NewConn(conn net.Conn, peerID [20]byte) *Conn {
	return &Conn{
		Conn:   conn,
		PeerID: peerID,
		Client: Client{AmChoked: true, AmInterested: false},
		Peer:   Peer{Choked: true, Interested: false},
	}
}

func dialPeers(ctx context.Context, addr []Addr, timeout time.Duration) []DialResult {
	var addresses []string
	for _, addrs := range addr {
		addresses = append(addresses, addrs.StringifyAddress())
	}

	var wg sync.WaitGroup
	results := make([]DialResult, len(addresses))
	dialer := net.Dialer{}

	for i, peerAddr := range addresses {
		wg.Add(1)
		go func(i int, peerAddr string) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			conn, err := dialer.DialContext(ctx, "tcp", peerAddr)
			results[i] = DialResult{Addr: peerAddr, Conn: conn, Err: err}
		}(i, peerAddr)
	}

	wg.Wait()
	return results
}

func handshakePeers(conns []net.Conn, myInfoHash, myPeerID [20]byte, timeout time.Duration) ([]HandshakeResult, error) {
	hsBytes := NewHandshake(myInfoHash, myPeerID).Serialize()

	var wg sync.WaitGroup
	results := make([]HandshakeResult, len(conns))

	for i, conn := range conns {
		wg.Add(1)
		go func(i int, conn net.Conn) {
			defer wg.Done()

			res := HandshakeResult{Addr: conn.RemoteAddr().String(), Conn: conn}
			fail := func(err error) {
				res.Err = err
				results[i] = res
			}

			if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
				fail(err)
				return
			}

			n, err := conn.Write(hsBytes)
			if err != nil {
				fail(err)
				return
			}

			if n != HandshakeLen {
				fail(fmt.Errorf("failed to write complete handshake: %d of %d bytes written", n, HandshakeLen))
				return
			}

			peerHs, err := ReadHandshake(conn)
			if err != nil {
				fail(err)
				return
			}

			if myInfoHash != peerHs.InfoHash {
				fail(fmt.Errorf("mismatched info hashes"))
				return
			}

			res.PeerID = peerHs.PeerID
			results[i] = res
		}(i, conn)
	}

	wg.Wait()
	return results, nil
}

func ConnListener(ctx context.Context, peers []Addr, t *torrent.Torrent, infoHash, peerID [20]byte, dialTimeout, hsTimeout time.Duration) []*Conn {
	var connected []net.Conn
	for _, r := range dialPeers(ctx, peers, dialTimeout) {
		if r.Err != nil {
			log.Printf("dial %s failed: %v", r.Addr, r.Err)
			continue
		}
		connected = append(connected, r.Conn)
	}

	results, err := handshakePeers(connected, infoHash, peerID, hsTimeout)
	if err != nil {
		log.Printf("handshake failed: %v", err)
		return nil
	}

	var liveConns []*Conn
	for _, r := range results {
		if r.Err != nil {
			log.Printf("handshake %s failed: %v", r.Addr, r.Err)
			r.Conn.Close()
			continue
		}
		log.Printf("handshake ok with %s", r.Addr)
		liveConns = append(liveConns, NewConn(r.Conn, r.PeerID))
	}

	for _, srcConn := range liveConns {
		go readLoop(srcConn, t)
	}
	go supervise(ctx, liveConns, t)

	return liveConns
}

const readTimeout = 2 * time.Minute

func readLoop(srcConn *Conn, t *torrent.Torrent) {
	// However this peer leaves us, the blocks it owes must become available.
	defer func() {
		srcConn.Conn.Close()

		t.Mu.Lock()
		defer t.Mu.Unlock()
		srcConn.closed = true
		t.ReleaseBlocks(srcConn.addr())
	}()

	if err := srcConn.Conn.SetDeadline(time.Time{}); err != nil {
		log.Printf("clearing deadline on %s failed: %v", srcConn.Conn.RemoteAddr(), err)
		return
	}

	var message Message
	for {
		if err := srcConn.Conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			log.Printf("setting read deadline on %s failed: %v", srcConn.Conn.RemoteAddr(), err)
			return
		}

		msg, err := message.ReadMessage(srcConn.Conn)
		if err != nil {
			log.Printf("read from %s failed: %v", srcConn.Conn.RemoteAddr(), err)
			return
		}
		if msg == nil {
			continue
		}

		// A protocol violation is not recoverable: the peer told us
		// something about this torrent that cannot be true.
		if err := handleMessages(msg, t, srcConn); err != nil {
			log.Printf("dropping %s: %v", srcConn.Conn.RemoteAddr(), err)
			return
		}
	}
}
