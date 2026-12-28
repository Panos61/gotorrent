package metainfo

type TorrentFile struct {
	AnnounceURL string
	Comment     string
	Info        Info
	// Hash is the hex-encoded SHA-1 of the info dictionary, for display.
	Hash string
	// InfoHash is the same digest in raw form, as the tracker and the peer
	// handshake send it on the wire.
	InfoHash [20]byte
}

type Info struct {
	Name        string
	Length      int64
	PieceLength int64
	Pieces      string
}
