package p2p

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"gotorrent/internal/engine/metainfo"
	"gotorrent/internal/engine/torrent"
	"net"
	"path/filepath"
	"testing"
	"time"
)

const blockSize = torrent.MaxBlockSize

// newTestTorrent has two pieces of two blocks each, all zero bytes.
func newTestTorrent(t *testing.T) *torrent.Torrent {
	t.Helper()
	hash := sha1.Sum(make([]byte, 2*blockSize))
	tor, err := torrent.NewTorrent(1, metainfo.Info{
		Name:        filepath.Join(t.TempDir(), "out.bin"),
		Length:      4 * blockSize,
		PieceLength: 2 * blockSize,
		Pieces:      string(hash[:]) + string(hash[:]),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tor.Close() })
	return tor
}

// newTestConn is an unchoked peer that has every piece. It also returns the
// peer's end of the connection.
func newTestConn(t *testing.T) (*Conn, net.Conn) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ours, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ours.Close(); theirs.Close() })

	c := NewConn(ours, [20]byte{})
	c.AmChoked = false
	c.Peer.Bitfield = []byte{0b11000000}
	return c, theirs
}

func pieceMsg(idx, begin int, block []byte) *Message {
	payload := binary.BigEndian.AppendUint32(nil, uint32(idx))
	payload = binary.BigEndian.AppendUint32(payload, uint32(begin))
	return &Message{ID: MsgPiece, Payload: append(payload, block...)}
}

func TestChokeReleasesBlocks(t *testing.T) {
	tor := newTestTorrent(t)
	c, _ := newTestConn(t)
	if err := c.requestNext(tor); err != nil {
		t.Fatal(err)
	}

	if err := handleMessages(&Message{ID: MsgChoke}, tor, c); err != nil {
		t.Fatal(err)
	}
	if owed := tor.OldestRequests(); len(owed) != 0 {
		t.Errorf("still waiting for blocks after a choke: %v", owed)
	}
	if err := c.requestNext(tor); err != nil || len(tor.OldestRequests()) != 0 {
		t.Errorf("requested a block while choked (err %v)", err)
	}
}

func TestDisconnectHandsBlocksToIdlePeer(t *testing.T) {
	tor := newTestTorrent(t)
	leaving, theirs := newTestConn(t)
	idle, _ := newTestConn(t)
	if err := leaving.requestNext(tor); err != nil {
		t.Fatal(err)
	}

	theirs.Close()
	readLoop(leaving, tor) // returns because the peer is gone

	checkPeers([]*Conn{leaving, idle}, tor, time.Now())
	block := tor.Pieces[0].Blocks[0]
	if block.State != torrent.BlockRequested || block.PeerAddr != idle.addr() {
		t.Errorf("first block is %+v, want it requested from the idle peer", block)
	}
}

func TestSilentPeerIsDropped(t *testing.T) {
	tor := newTestTorrent(t)
	c, _ := newTestConn(t)
	if err := c.requestNext(tor); err != nil {
		t.Fatal(err)
	}

	checkPeers([]*Conn{c}, tor, time.Now())
	if _, err := c.Conn.Write(nil); err != nil {
		t.Fatalf("dropped before the timeout: %v", err)
	}

	checkPeers([]*Conn{c}, tor, time.Now().Add(blockTimeout+time.Second))
	if _, err := c.Conn.Write([]byte{0}); !errors.Is(err, net.ErrClosed) {
		t.Errorf("connection still open after the timeout (err %v)", err)
	}
}

func TestCorruptPiecesAreRetriedThenDropped(t *testing.T) {
	tor := newTestTorrent(t)
	c, _ := newTestConn(t)
	bad := bytes.Repeat([]byte{1}, blockSize)

	for attempt := 1; attempt <= maxBadPieces; attempt++ {
		if err := handleMessages(pieceMsg(0, 0, bad), tor, c); err != nil {
			t.Fatal(err)
		}
		err := handleMessages(pieceMsg(0, blockSize, bad), tor, c)
		if wantDrop := attempt == maxBadPieces; (err != nil) != wantDrop {
			t.Fatalf("attempt %d: err = %v, want an error: %v", attempt, err, wantDrop)
		}
	}
	if tor.Bitfield.HasPiece(0) {
		t.Error("a corrupt piece was marked as complete")
	}
}

func TestLateBlockKeepsFinishedPiece(t *testing.T) {
	tor := newTestTorrent(t)
	c, _ := newTestConn(t)
	good := make([]byte, blockSize)

	for _, begin := range []int{0, blockSize, 0} { // the last one is late
		if err := handleMessages(pieceMsg(0, begin, good), tor, c); err != nil {
			t.Fatal(err)
		}
	}
	if !tor.Pieces[0].IsComplete() || c.badPieces != 0 {
		t.Error("a late block reset a finished piece")
	}
}
