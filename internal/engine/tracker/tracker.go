package tracker

import (
	"context"
	"encoding/binary"
	"fmt"
	"gotorrent/internal/bencode"
	"gotorrent/internal/engine/p2p"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const MockTrackerAddr = "127.0.0.1:8000"
const MockAnnounceURL = "http://" + MockTrackerAddr + "/announce"

type Client struct {
	announceURL string
	port        int
	peerID      [p2p.IDLen]byte
	infoHash    [20]byte
}

type Progress struct {
	Uploaded   int
	Downloaded int
	Left       int
	Event      Event
}

type Response struct {
	TrackerID   string
	Complete    int
	Incomplete  int
	Interval    int64
	MinInterval int64
	Peers       []p2p.Addr
}

type Event string

const (
	EventPeriodic  Event = ""
	EventStarted   Event = "started"
	EventCompleted Event = "completed"
	EventStopped   Event = "stopped"
)

const DefaultPort = 6881
const AnnounceTimeout = 15 * time.Second

func NewClient(announceURL string, infoHash [20]byte, peerID [p2p.IDLen]byte) *Client {
	return &Client{
		announceURL: announceURL,
		port:        DefaultPort,
		peerID:      peerID,
		infoHash:    infoHash,
	}
}

// BuildAnnounceURL renders the announce URL for this client reporting p.
func (c *Client) BuildAnnounceURL(p Progress) (string, error) {
	u, err := url.Parse(c.announceURL)
	if err != nil {
		return "", err
	}

	params := u.Query()
	params.Set("info_hash", string(c.infoHash[:]))
	params.Set("peer_id", string(c.peerID[:]))
	params.Set("port", strconv.Itoa(c.port))
	params.Set("uploaded", strconv.FormatInt(int64(p.Uploaded), 10))
	params.Set("downloaded", strconv.FormatInt(int64(p.Downloaded), 10))
	params.Set("left", strconv.FormatInt(int64(p.Left), 10))
	params.Set("numwant", "50")
	params.Set("compact", "1")
	if p.Event != EventPeriodic {
		params.Set("event", string(p.Event))
	}

	u.RawQuery = params.Encode()
	return u.String(), err
}

func parseResponse(body []byte) (Response, error) {
	decoded, _, err := bencode.Decode(body, 0)
	if err != nil {
		return Response{}, fmt.Errorf("decoding tracker response: %w", err)
	}

	root, ok := decoded.(map[string]any)
	if !ok {
		return Response{}, fmt.Errorf("tracker response is %T, want a dictionary", decoded)
	}

	// A rejected announce carries a single "failure reason" and none of the
	// fields below, so it has to be checked before any of them are read.
	if reason, ok := root["failure reason"].(string); ok {
		return Response{}, fmt.Errorf("tracker refused announce: %s", reason)
	}

	// We type assert as int64 since Decode function represents every bencode integer as an int64.
	trackerID, _ := root["tracker id"].(string)
	complete, _ := root["complete"].(int64)
	incomplete, _ := root["incomplete"].(int64)
	interval, _ := root["interval"].(int64)
	minInterval, _ := root["min interval"].(int64)

	peers, err := parsePeers(root["peers"])
	if err != nil {
		return Response{}, err
	}

	return Response{
		TrackerID:   trackerID,
		Complete:    int(complete),
		Incomplete:  int(incomplete),
		Interval:    interval,
		MinInterval: minInterval,
		Peers:       peers,
	}, nil
}

// parsePeers reads either shape a tracker may answer with: the compact form,
// where peers is a byte string of packed address records, or BEP 3's original
// list of dictionaries. Some trackers send the list even when compact=1 was
// requested, so both have to be handled.
func parsePeers(v any) ([]p2p.Addr, error) {
	switch raw := v.(type) {
	case nil:
		// Absent, not empty. A reply to event=stopped often carries no peers
		// at all, which is a valid response rather than a failure.
		return nil, nil
	case string:
		return parseCompactPeers(raw)
	case []any:
		return parsePeerList(raw)
	}

	return nil, fmt.Errorf("peers is %T, want a string or a list", v)
}

// parseCompactPeers splits the compact form into its fixed-width records: four
// bytes of IPv4 address followed by a big-endian port.
func parseCompactPeers(raw string) ([]p2p.Addr, error) {
	const recordLen = 6

	if len(raw)%recordLen != 0 {
		return nil, fmt.Errorf("compact peers is %d bytes, not a multiple of %d", len(raw), recordLen)
	}

	compactPeers := make([]p2p.Addr, 0, len(raw)/recordLen)
	for i := 0; i < len(raw); i += recordLen {
		compactPeers = append(compactPeers, p2p.Addr{
			IP:   net.IP{raw[i], raw[i+1], raw[i+2], raw[i+3]},
			Port: binary.BigEndian.Uint16([]byte(raw[i+4 : i+6])),
		})
	}

	return compactPeers, nil
}

func parsePeerList(list []any) ([]p2p.Addr, error) {
	peersList := make([]p2p.Addr, 0, len(list))

	for _, entry := range list {
		dict, ok := entry.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("peers entry is %T, want a dictionary", entry)
		}

		host, ok := dict["ip"].(string)
		if !ok {
			return nil, fmt.Errorf("peer entry has no ip")
		}

		port, ok := dict["port"].(int64)
		if !ok {
			return nil, fmt.Errorf("peer %s has no port", host)
		}
		if port < 0 || port > 65535 {
			return nil, fmt.Errorf("peer %s has port %d, out of range", host, port)
		}

		// BEP 3 permits a DNS name here, but resolving one is the dialer's job,
		// not the parser's.
		ip := net.ParseIP(host)
		if ip == nil {
			return nil, fmt.Errorf("peer ip %q is not an address", host)
		}
		if v4 := ip.To4(); v4 != nil {
			ip = v4
		}

		peersList = append(peersList, p2p.Addr{IP: ip, Port: uint16(port)})
	}

	return peersList, nil
}

func getReq(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, err
}

// Announce sends an announce request to the tracker and returns the response.
func (c *Client) Announce(ctx context.Context, p Progress) (Response, error) {
	url, err := c.BuildAnnounceURL(p)
	if err != nil {
		return Response{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, AnnounceTimeout)
	defer cancel()

	body, err := getReq(ctx, url)
	if err != nil {
		return Response{}, err
	}

	resp, err := parseResponse(body)
	if err != nil {
		return Response{}, err
	}

	resp = Response{
		Complete:   resp.Complete,
		Incomplete: resp.Incomplete,
		Interval:   resp.Interval,
		Peers:      resp.Peers,
	}

	return resp, nil
}

func applyBackoffInterval(interval time.Duration, attemptCount int) time.Duration {
	steps := []time.Duration{15, 30, 60, 120, 240, 480}
	step := interval
	if attemptCount >= 1 && attemptCount <= len(steps) {
		step = steps[attemptCount-1] * time.Second
	}
	if step > interval {
		return interval
	}

	half := step / 2
	return half + time.Duration(rand.Int63n(int64(half)+1))
}

// RunAnnounceLoop runs the announce loop for the tracker client.
//
// It will periodically announce to the tracker until the context is cancelled.
func (c *Client) RunAnnounceLoop(ctx context.Context, interval time.Duration, p Progress, forceCh <-chan struct{}, out chan<- Response) error {
	defer close(out)

	timer := time.NewTimer(interval)
	defer timer.Stop()

	attemptCount := 0
	p.Event = EventPeriodic

	for {
		select {
		case <-ctx.Done():
			p.Event = EventStopped
			_, err := c.Announce(ctx, p)
			if err != nil {
				log.Println("announce failed start:", err)
			}

			return nil
		case <-forceCh:
			timer.Stop()
		case <-timer.C:
		}

		resp, err := c.Announce(ctx, p)
		if err != nil {
			log.Println("announce failed:", err)
			attemptCount++
			retryInterval := applyBackoffInterval(interval, attemptCount)
			log.Println("attempt count:", attemptCount, "retry interval:", retryInterval)
			timer.Reset(retryInterval)
			continue
		}

		attemptCount = 0
		wait := time.Duration(resp.Interval) * time.Second
		timer.Reset(wait)

		select {
		case out <- resp:
		case <-ctx.Done():
			return nil
		}
	}
}
