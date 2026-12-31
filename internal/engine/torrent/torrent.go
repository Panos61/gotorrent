package torrent

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"gotorrent/internal/engine/bitfield"
	"gotorrent/internal/engine/metainfo"
	"os"
	"sync"
	"time"
)

type Torrent struct {
	Index        int
	Bitfield     bitfield.Bitfield
	PieceLength  int
	Pieces       []Piece
	File         *os.File
	Name         string
	Progress     float64
	done         chan struct{}
	completeOnce sync.Once
	Mu           sync.Mutex
}

func (t *Torrent) Done() <-chan struct{} {
	return t.done
}

type Piece struct {
	Index  int
	Length int
	Hash   [20]byte
	// Buf assembles the piece in memory so it can be hashed before anything
	// touches the file -- an unverified block must never be written to disk.
	Buf    []byte
	Blocks []Block
}

type Block struct {
	Begin       int
	Length      int
	State       BlockState
	PeerAddr    string
	RequestedAt time.Time
}
type BlockState uint8

const (
	BlockMissing BlockState = iota
	BlockRequested
	BlockReceived
)

// SHA-1 piece hash size
const HashLen = 20

func NewTorrent(index int, info metainfo.Info) (*Torrent, error) {
	if info.PieceLength <= 0 {
		return nil, fmt.Errorf("piece length is %d, must be positive", info.PieceLength)
	}
	if len(info.Pieces)%HashLen != 0 {
		return nil, fmt.Errorf(
			"pieces is %d bytes, not a multiple of %d -- torrent is malformed",
			len(info.Pieces), HashLen,
		)
	}

	count := len(info.Pieces) / HashLen
	if count == 0 {
		return nil, fmt.Errorf("torrent describes no pieces")
	}

	// The count implied by the file size must agree with the hash list.
	want := int((info.Length + info.PieceLength - 1) / info.PieceLength)
	if want != count {
		return nil, fmt.Errorf(
			"%d piece hashes but length %d over piece length %d needs %d",
			count, info.Length, info.PieceLength, want,
		)
	}

	pieces := make([]Piece, count)
	for i := range pieces {
		// Every piece is PieceLength except the last, which is the remainder.
		length := info.PieceLength
		if i == count-1 {
			length = info.Length - int64(i)*info.PieceLength
		}

		p := Piece{Index: i, Length: int(length)}
		copy(p.Hash[:], info.Pieces[i*HashLen:(i+1)*HashLen])
		pieces[i] = p
	}

	for i := range pieces {
		blockCount := (pieces[i].Length + MaxBlockSize - 1) / MaxBlockSize
		pieces[i].Blocks = make([]Block, blockCount)
		for j := range pieces[i].Blocks {
			begin, end := pieces[i].calculateBlockBounds(j)
			pieces[i].Blocks[j] = Block{Begin: begin, Length: end - begin}
		}
	}

	file, err := os.OpenFile(info.Name, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", info.Name, err)
	}
	if err := file.Truncate(info.Length); err != nil {
		file.Close()
		return nil, fmt.Errorf("truncate %s to %d bytes: %w", info.Name, info.Length, err)
	}

	return &Torrent{
		Index:       index,
		PieceLength: int(info.PieceLength),
		Pieces:      pieces,
		Bitfield:    make([]byte, (len(pieces)+7)/8),
		Name:        info.Name,
		File:        file,
		Progress:    0,
		done:        make(chan struct{}),
	}, nil
}

func (t *Torrent) Close() error {
	if t == nil || t.File == nil {
		return nil
	}
	return t.File.Close()
}

// BitfieldByteLen is the only valid length, in bytes, for a bitfield describing
// this torrent: one bit per piece, rounded up to a whole byte.
func (t *Torrent) BitfieldByteLen() int {
	return (len(t.Pieces) + 7) / 8
}

const MaxBlockSize = 16384

func (pc *Piece) calculateBlockBounds(index int) (begin int, end int) {
	begin = index * MaxBlockSize
	end = min(begin+MaxBlockSize, pc.Length)
	return begin, end
}

func (pc *Piece) Store(begin int, block []byte) error {
	if begin < 0 || begin >= pc.Length {
		return fmt.Errorf("block begins at %d, piece %d is %d bytes", begin, pc.Index, pc.Length)
	}

	if begin%MaxBlockSize != 0 {
		return fmt.Errorf("block begins at %d, not a multiple of %d", begin, MaxBlockSize)
	}

	blockIdx := begin / MaxBlockSize
	if want := pc.Blocks[blockIdx].Length; len(block) != want {
		return fmt.Errorf(
			"block %d of piece %d is %d bytes, want %d",
			blockIdx, pc.Index, len(block), want,
		)
	}

	if pc.Buf == nil {
		pc.Buf = make([]byte, pc.Length)
	}

	copy(pc.Buf[begin:], block)
	pc.Blocks[blockIdx].State = BlockReceived
	return nil
}

// ErrBadPiece means a piece did not match its hash. Its blocks are missing again
// and can be re-requested.
var ErrBadPiece = errors.New("piece failed verification")

func (t *Torrent) CompletePiece(idx int) error {
	pc := &t.Pieces[idx]
	if !pc.IsComplete() {
		return fmt.Errorf("piece %d is not complete", idx)
	}

	if !pc.Verify() {
		pc.Reset()
		return fmt.Errorf("%w: piece %d", ErrBadPiece, idx)
	}

	if _, err := t.File.WriteAt(pc.Buf, int64(idx)*int64(t.PieceLength)); err != nil {
		return fmt.Errorf("failed to write piece %d to file: %v", idx, err)
	}

	t.Bitfield.SetPiece(idx)
	pc.Buf = nil // free the buffer after writing to disk

	if t.IsComplete() {
		t.completeOnce.Do(func() { close(t.done) })
	}

	return nil
}

func (t *Torrent) IsComplete() bool {
	for i := range len(t.Pieces) {
		if !t.Bitfield.HasPiece(i) {
			return false
		}
	}

	return true
}

func (pc *Piece) NextMissingBlock() int {
	for i := range pc.Blocks {
		if pc.Blocks[i].State == BlockMissing {
			return i
		}
	}

	return -1
}

func (pc *Piece) IsComplete() bool {
	if len(pc.Blocks) == 0 {
		return false
	}

	for i := range pc.Blocks {
		if pc.Blocks[i].State != BlockReceived {
			return false
		}
	}

	return true
}

// ReleaseBlocks takes back every block requested from the peer at peerAddr, so
// that other peers can be asked for them. Received blocks are kept. The caller
// must hold t.Mu.
func (t *Torrent) ReleaseBlocks(peerAddr string) {
	for i := range t.Pieces {
		for j := range t.Pieces[i].Blocks {
			block := &t.Pieces[i].Blocks[j]
			if block.State == BlockRequested && block.PeerAddr == peerAddr {
				block.State = BlockMissing
				block.PeerAddr = ""
				block.RequestedAt = time.Time{}
			}
		}
	}
}

// OldestRequests returns, for each peer that owes us at least one block, when
// its oldest outstanding request was sent. The caller must hold t.Mu.
func (t *Torrent) OldestRequests() map[string]time.Time {
	oldest := make(map[string]time.Time)
	for i := range t.Pieces {
		for _, block := range t.Pieces[i].Blocks {
			if block.State != BlockRequested {
				continue
			}
			at, seen := oldest[block.PeerAddr]
			if !seen || block.RequestedAt.Before(at) {
				oldest[block.PeerAddr] = block.RequestedAt
			}
		}
	}
	return oldest
}

func (pc *Piece) Verify() bool {
	return sha1.Sum(pc.Buf) == pc.Hash
}

func (pc *Piece) Reset() {
	for i := range pc.Blocks {
		pc.Blocks[i].State = BlockMissing
		pc.Blocks[i].RequestedAt = time.Time{}
		pc.Blocks[i].PeerAddr = ""
	}
	pc.Buf = nil
}

// BytesDone returns the number of bytes done downloading in this torrent.
func (t *Torrent) BytesDone(info metainfo.Info) (int, float64) {
	t.Mu.Lock()
	bytesDone := 0
	for i, pc := range t.Pieces {
		hasPiece := t.Bitfield.HasPiece(i)
		if hasPiece {
			bytesDone += pc.Length
		}
	}
	t.Mu.Unlock()

	return bytesDone, float64(bytesDone) / float64(info.Length)
}
