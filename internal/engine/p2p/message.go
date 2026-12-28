package p2p

import (
	"encoding/binary"
	"errors"
	"fmt"
	t "gotorrent/internal/engine/torrent"
	"io"
	"time"
)

type messageID uint8

const (
	MsgChoke         messageID = 0
	MsgUnchoke       messageID = 1
	MsgInterested    messageID = 2
	MsgNotInterested messageID = 3
	MsgHave          messageID = 4
	MsgBitfield      messageID = 5
	MsgRequest       messageID = 6
	MsgPiece         messageID = 7
	MsgCancel        messageID = 8
)

// MaxMessageLen caps the length a peer may announce, since we allocate that much
// before reading. A piece message with a 16 KiB block is far smaller; the room
// is for bitfields, and 1 MiB covers about 8 million pieces.
const MaxMessageLen = 1 << 20

var ErrMessageTooLarge = errors.New("message too large")

type Message struct {
	ID      messageID
	Payload []byte
}

func (msg *Message) Serialize() []byte {
	if msg == nil {
		return make([]byte, 4)
	}

	length := uint32(len(msg.Payload) + 1)
	buf := make([]byte, 4+length)

	binary.BigEndian.PutUint32(buf[0:4], length)
	buf[4] = byte(msg.ID)
	copy(buf[5:], msg.Payload)
	return buf
}

func (msg *Message) ReadMessage(r io.Reader) (*Message, error) {
	lengthBuf := make([]byte, 4)
	_, err := io.ReadFull(r, lengthBuf)
	if err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	// keep-alive msg
	if length == 0 {
		return nil, nil
	}

	if length > MaxMessageLen {
		return nil, fmt.Errorf("%w: %d bytes, limit is %d", ErrMessageTooLarge, length, MaxMessageLen)
	}

	msgBuf := make([]byte, length)

	body, err := io.ReadFull(r, msgBuf)
	if err != nil {
		return nil, err
	}

	if body != int(length) {
		return nil, io.ErrUnexpectedEOF
	}

	msg = &Message{
		ID:      messageID(msgBuf[0]),
		Payload: msgBuf[1:],
	}

	return msg, nil
}

func FormatHave(idx int) *Message {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, uint32(idx))
	return &Message{ID: MsgHave, Payload: payload}
}

func ParseHave(msg *Message) (int, error) {
	if msg.ID != 4 {
		return 0, fmt.Errorf("message is not HAVE")
	}

	if len(msg.Payload) != 4 {
		return 0, fmt.Errorf("payload should be exactly 4 bytes")
	}

	pcIdx := int(binary.BigEndian.Uint32(msg.Payload))
	return pcIdx, nil
}

func ParsePiece(msg *Message) (int, int, []byte, error) {
	if msg.ID != 7 {
		return 0, 0, nil, fmt.Errorf("message is not PIECE")
	}

	if len(msg.Payload) < 8 {
		return 0, 0, nil, fmt.Errorf("payload should be equal or more than 8 bytes")
	}

	index := int(binary.BigEndian.Uint32(msg.Payload[0:4]))
	begin := int(binary.BigEndian.Uint32(msg.Payload[4:8]))
	block := msg.Payload[8:]
	return index, begin, block, nil
}

func ParseRequest(msg *Message) (int, int, int, error) {
	if msg.ID != 6 {
		return 0, 0, 0, fmt.Errorf("message is not REQUEST")
	}

	if len(msg.Payload) != 12 {
		return 0, 0, 0, fmt.Errorf("payload should be equal to 8 bytes")
	}

	index := int(binary.BigEndian.Uint32(msg.Payload[0:4]))
	begin := int(binary.BigEndian.Uint32(msg.Payload[4:8]))
	length := int(binary.BigEndian.Uint32(msg.Payload[8:12]))

	return index, begin, length, nil
}

func FormatRequest(pcIndex, begin, length int) *Message {
	payload := make([]byte, 12)
	binary.BigEndian.PutUint32(payload[0:4], uint32(pcIndex))
	binary.BigEndian.PutUint32(payload[4:8], uint32(begin))
	binary.BigEndian.PutUint32(payload[8:], uint32(length))
	return &Message{ID: MsgRequest, Payload: payload}
}

func (c *Conn) SendRequest(pcIdx int, blc *t.Block) error {
	req := FormatRequest(pcIdx, blc.Begin, blc.Length)
	if _, err := c.Conn.Write(req.Serialize()); err != nil {
		return err
	}

	blc.State = t.BlockRequested
	blc.PeerAddr = c.addr()
	blc.RequestedAt = time.Now()
	return nil
}

func (c *Conn) SendPiece() error {
	msg := &Message{
		ID: MsgPiece,
	}

	if _, err := c.Conn.Write(msg.Serialize()); err != nil {
		return err
	}

	return nil
}

func (c *Conn) SendChoked() error {
	msg := &Message{
		ID: MsgChoke,
	}

	if _, err := c.Conn.Write(msg.Serialize()); err != nil {
		return err
	}

	return nil
}

func (c *Conn) SendUnchoked() error {
	msg := &Message{
		ID: MsgUnchoke,
	}

	if _, err := c.Conn.Write(msg.Serialize()); err != nil {
		return err
	}

	return nil
}

func (c *Conn) SendInterested() error {
	msg := &Message{
		ID: MsgInterested,
	}

	if _, err := c.Conn.Write(msg.Serialize()); err != nil {
		return err
	}

	c.AmInterested = true
	return nil
}

func (c *Conn) SendNotInterested() error {
	msg := &Message{
		ID: MsgNotInterested,
	}

	if _, err := c.Conn.Write(msg.Serialize()); err != nil {
		return err
	}

	c.AmInterested = false
	return nil
}
