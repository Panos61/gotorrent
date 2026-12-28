package metainfo

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"gotorrent/internal/bencode"
	"os"
)

// Parse reads a .torrent file and returns the metainfo it describes.
func Parse(path string) (*TorrentFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("metainfo: %s is empty", path)
	}

	infoStartIdx, infoEndIdx, err := bencode.ExtractRawValue(0, "info", data)
	if err != nil {
		return nil, fmt.Errorf("metainfo: extracting info dict: %w", err)
	}

	hexHash, rawHash := hashInfo(data[infoStartIdx:infoEndIdx])

	decoded, _, err := bencode.Decode(data, 0)
	if err != nil {
		return nil, fmt.Errorf("metainfo: decoding %s: %w", path, err)
	}

	return parseMeta(decoded, hexHash, rawHash)
}

// hashInfo SHA-1 hashes a .torrent's info section, returning the digest in hex
// form for display and raw form for the wire.
func hashInfo(infoBytes []byte) (string, [20]byte) {
	rawHash := sha1.Sum(infoBytes)
	return hex.EncodeToString(rawHash[:]), rawHash
}

// parseMeta builds a Torrent from a decoded .torrent file and its info hash in
// both hex and raw form.
func parseMeta(decoded any, hexHash string, rawHash [20]byte) (*TorrentFile, error) {
	root, ok := decoded.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("metainfo: root is not a dictionary")
	}

	announce, _ := root["announce"].(string)
	comment, _ := root["comment"].(string)

	infoDict, ok := root["info"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("metainfo: info is not a dictionary")
	}

	var meta Info
	if v, ok := infoDict["name"].(string); ok {
		meta.Name = v
	}
	if v, ok := infoDict["length"].(int64); ok {
		meta.Length = v
	}
	if v, ok := infoDict["piece length"].(int64); ok {
		meta.PieceLength = v
	}
	if pieces, ok := infoDict["pieces"].(string); ok {
		meta.Pieces = pieces
	}

	return &TorrentFile{
		AnnounceURL: announce,
		Comment:     comment,
		Info:        meta,
		Hash:        hexHash,
		InfoHash:    rawHash,
	}, nil
}
