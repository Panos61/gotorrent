package torrent

import (
	"testing"
	"time"
)

func TestReleaseBlocks(t *testing.T) {
	now := time.Now()
	tor := &Torrent{Pieces: []Piece{{Blocks: []Block{
		{State: BlockRequested, PeerAddr: "A", RequestedAt: now},
		{State: BlockRequested, PeerAddr: "B", RequestedAt: now},
		{State: BlockReceived, PeerAddr: "A", RequestedAt: now},
	}}}}

	tor.ReleaseBlocks("A")

	want := []BlockState{BlockMissing, BlockRequested, BlockReceived}
	for i, block := range tor.Pieces[0].Blocks {
		if block.State != want[i] {
			t.Errorf("block %d state = %v, want %v", i, block.State, want[i])
		}
	}
}

func TestOldestRequests(t *testing.T) {
	now := time.Now()
	tor := &Torrent{Pieces: []Piece{{Blocks: []Block{
		{State: BlockRequested, PeerAddr: "A", RequestedAt: now},
		{State: BlockRequested, PeerAddr: "A", RequestedAt: now.Add(-time.Minute)},
		{State: BlockReceived, PeerAddr: "B", RequestedAt: now},
	}}}}

	got := tor.OldestRequests()
	if len(got) != 1 || !got["A"].Equal(now.Add(-time.Minute)) {
		t.Errorf("got %v, want only A, one minute ago", got)
	}
}
