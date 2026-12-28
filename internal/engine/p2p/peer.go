package p2p

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"gotorrent/internal/engine/bitfield"
	"net"
	"strconv"
)

type Peer struct {
	ID         [20]byte
	Choked     bool
	Interested bool
	Bitfield   bitfield.Bitfield
}

// 4 bytes for IP, 2 bytes for Port
type Addr struct {
	IP   net.IP
	Port uint16
}

const IDLen = 20
const idPrefix = "-TC0001-"

func GenerateID() [IDLen]byte {
	var id [IDLen]byte
	n := copy(id[:], idPrefix)

	b := make([]byte, (IDLen-n)/2)
	rand.Read(b)
	hex.Encode(id[n:], b)

	return id
}

func Unmarshal(peersBin []byte) ([]Addr, error) {
	const peerSize = 6
	numPeers := len(peersBin) / peerSize

	if len(peersBin)%peerSize != 0 {
		return nil, fmt.Errorf("Received malformed peers")
	}

	peers := make([]Addr, numPeers)
	for i := range peersBin {
		offset := i * peerSize
		peers[i].IP = net.IP(peersBin[offset : offset+4])
		peers[i].Port = binary.BigEndian.Uint16(peersBin[offset+4 : offset+6])
	}

	return peers, nil
}

func (adr Addr) StringifyAddress() string {
	return net.JoinHostPort(adr.IP.String(), strconv.Itoa(int(adr.Port)))
}
