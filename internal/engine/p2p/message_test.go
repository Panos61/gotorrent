package p2p

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestReadMessageRejectsOversizedLength(t *testing.T) {
	for _, length := range []uint32{MaxMessageLen + 1, 0xffffffff} {
		prefix := binary.BigEndian.AppendUint32(nil, length)

		var m Message
		_, err := m.ReadMessage(bytes.NewReader(prefix))
		if !errors.Is(err, ErrMessageTooLarge) {
			t.Errorf("length %d: got error %v, want ErrMessageTooLarge", length, err)
		}
	}
}

func TestReadMessageAcceptsFullBlock(t *testing.T) {
	// index (4 bytes) + begin (4 bytes) + a 16 KiB block
	want := &Message{ID: MsgPiece, Payload: make([]byte, 8+16384)}

	var m Message
	got, err := m.ReadMessage(bytes.NewReader(want.Serialize()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != want.ID || !bytes.Equal(got.Payload, want.Payload) {
		t.Errorf("message changed in the round trip")
	}
}
