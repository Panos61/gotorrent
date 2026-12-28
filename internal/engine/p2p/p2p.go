package p2p

import (
	"errors"
	"fmt"
	"gotorrent/internal/engine/torrent"
	"log"
)

// handleMessages applies one peer-wire message to the state of the connection
// it arrived on. An error means the peer broke the protocol and the caller
// should drop it -- anything the peer controls is validated against the
// torrent before it is used.
func handleMessages(msg *Message, t *torrent.Torrent, srcConn *Conn) error {
	t.Mu.Lock()
	defer t.Mu.Unlock()

	client := &srcConn.Client
	peer := &srcConn.Peer

	switch msg.ID {
	case MsgBitfield:
		if want := t.BitfieldByteLen(); len(msg.Payload) != want {
			return fmt.Errorf("bitfield is %d bytes, want %d", len(msg.Payload), want)
		}

		peer.Bitfield = msg.Payload
		if err := srcConn.UpdateInterest(t); err != nil {
			return err
		}
	case MsgHave:
		pcIdx, err := ParseHave(msg)
		if err != nil {
			return err
		}

		if pcIdx < 0 || pcIdx >= len(t.Pieces) {
			return fmt.Errorf("have for piece %d, torrent has %d", pcIdx, len(t.Pieces))
		}

		peer.Bitfield.SetPiece(pcIdx)
		if err := srcConn.UpdateInterest(t); err != nil {
			return err
		}
	case MsgChoke:
		// A choking peer drops our pending requests.
		client.AmChoked = true
		t.ReleaseBlocks(srcConn.addr())
	case MsgUnchoke:
		client.AmChoked = false
		return srcConn.requestNext(t)
	case MsgPiece:
		return srcConn.handleMsgPiece(msg, t)
	case MsgRequest:
		return srcConn.handleMsgRequest(msg, t)
	case MsgInterested:
		peer.Interested = true
	case MsgNotInterested:
		peer.Interested = false
	default:
		log.Printf("unhandled message %d from %s", msg.ID, srcConn.Conn.RemoteAddr())
	}

	return nil
}

// maxBadPieces is how many corrupt pieces we accept from a peer. It is more than
// one because a piece can hold blocks from several peers, so the one that
// finished it may be innocent.
const maxBadPieces = 3

func (c *Conn) handleMsgPiece(msg *Message, t *torrent.Torrent) error {
	idx, begin, block, err := ParsePiece(msg)
	if err != nil {
		return err
	}

	if idx < 0 || idx >= len(t.Pieces) {
		return fmt.Errorf("piece %d, torrent has %d", idx, len(t.Pieces))
	}

	// A late block for a piece another peer already finished is not stored: it
	// would start the piece over and fail its hash.
	if !t.Bitfield.HasPiece(idx) {
		if err := c.storeBlock(t, idx, begin, block); err != nil {
			return err
		}
	}

	// If torrent is complete, send not interested to peer and stop requesting pieces
	if t.IsComplete() {
		return c.SendNotInterested()
	}

	return c.requestNext(t)
}

// storeBlock saves a block and, if it was the last one, completes the piece. A
// corrupt piece is only an error once this peer has delivered too many.
func (c *Conn) storeBlock(t *torrent.Torrent, idx, begin int, block []byte) error {
	pc := &t.Pieces[idx]
	if err := pc.Store(begin, block); err != nil {
		return err
	}
	if !pc.IsComplete() {
		return nil
	}

	err := t.CompletePiece(idx)
	if !errors.Is(err, torrent.ErrBadPiece) {
		return err
	}

	c.badPieces++
	if c.badPieces >= maxBadPieces {
		return fmt.Errorf("too many corrupt pieces: %w", err)
	}
	log.Printf("%v, from %s: requesting it again", err, c.addr())
	return nil
}

// requestNext asks the peer for one missing block. It does nothing if the peer
// is choking us or has nothing we need.
func (c *Conn) requestNext(t *torrent.Torrent) error {
	if c.AmChoked {
		return nil
	}

	nextPc, nextBlk, ok := nextRequest(c, t)
	if !ok {
		return nil
	}
	return c.SendRequest(nextPc.Index, nextBlk)
}

func (c *Conn) handleMsgRequest(msg *Message, t *torrent.Torrent) error {
	idx, begin, length, err := ParseRequest(msg)
	if err != nil {
		return err
	}

	if idx < 0 || idx >= len(t.Pieces) {
		return fmt.Errorf("piece %d, torrent has %d", idx, len(t.Pieces))
	}

	pc := &t.Pieces[idx]
	if !pc.IsComplete() {
		return fmt.Errorf("peer requested incomplete piece %d", idx)
	}

	if begin < 0 || begin+length > pc.Length {
		return fmt.Errorf("peer requested invalid block %d-%d of piece %d", begin, begin+length, idx)
	}

	// continue with request
	c.SendPiece()
	return nil
}

func (c *Conn) UpdateInterest(t *torrent.Torrent) error {
	wantsPc, _ := hasPieceWeNeed(c, t)

	if !c.AmInterested {
		if wantsPc {
			if err := c.SendInterested(); err != nil {
				return err
			}
		}
	}

	return nil
}

func nextRequest(c *Conn, t *torrent.Torrent) (*torrent.Piece, *torrent.Block, bool) {
	for i := range t.Pieces {
		pc := &t.Pieces[i]
		if t.Bitfield.HasPiece(pc.Index) || !c.Peer.Bitfield.HasPiece(pc.Index) {
			continue
		}

		if j := pc.NextMissingBlock(); j >= 0 {
			return pc, &pc.Blocks[j], true
		}
	}

	return nil, nil, false
}

func hasPieceWeNeed(c *Conn, t *torrent.Torrent) (bool, int) {
	var wants bool
	var pc int

	for i := range t.Pieces {
		pcIdx := t.Pieces[i].Index
		peerHasPiece := c.Peer.Bitfield.HasPiece(pcIdx)
		hasPiece := t.Bitfield.HasPiece(pcIdx)

		if !peerHasPiece {
			wants = false
			continue
		}

		if peerHasPiece && !hasPiece {
			pc = pcIdx
			wants = true
			break
		}
	}

	return wants, pc
}
