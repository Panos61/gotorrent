package tracker

import (
	"context"
	"fmt"
	"gotorrent/internal/engine/p2p"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
)

// compactPeers encodes "host:port" pairs into the compact form from BEP 23:
// 6 bytes per peer, 4 bytes IPv4 then 2 bytes port, both big-endian.
func compactPeers(t *testing.T, addrs ...string) string {
	t.Helper()

	var raw []byte
	for _, addr := range addrs {
		host, portStr, err := net.SplitHostPort(addr)
		if err != nil {
			t.Fatalf("bad test address %q: %v", addr, err)
		}
		ip := net.ParseIP(host).To4()
		if ip == nil {
			t.Fatalf("test address %q is not IPv4", addr)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			t.Fatalf("bad port in test address %q: %v", addr, err)
		}
		raw = append(raw, ip[0], ip[1], ip[2], ip[3], byte(port>>8), byte(port))
	}
	return string(raw)
}

// benc wraps s as a bencode byte string, computing the length prefix so it can
// never drift from the payload it describes.
func benc(s string) string {
	return strconv.Itoa(len(s)) + ":" + s
}

// okResponse builds a successful tracker reply carrying peers. Keys are in
// lexicographic order, as bencode dictionaries require.
func okResponse(peers string) string {
	return "d8:completei2740e10:incompletei96e8:intervali1800e5:peers" + benc(peers) + "e"
}

// peerAddr renders a decoded peer as "host:port" for comparison.
func peerAddr(p p2p.Addr) string {
	return fmt.Sprintf("%d.%d.%d.%d:%d",
		p.IP[0], p.IP[1], p.IP[2], p.IP[3], p.Port)
}

func TestBuildAnnounceURL(t *testing.T) {
	infoHash := [20]byte{0x59, 0xec, 0x64, 0x54, 0xb4, 0x8d, 0x0c, 0xb2, 0x32, 0xcc}
	c := NewClient("http://tracker.test/announce", infoHash, p2p.GenerateID())

	raw, err := c.BuildAnnounceURL(Progress{
		Uploaded:   100,
		Downloaded: 400,
		Left:       600,
		Event:      EventStarted,
	})

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("built an unparseable URL %q: %v", raw, err)
	}

	if got, want := u.Scheme+"://"+u.Host+u.Path, "http://tracker.test/announce"; got != want {
		t.Errorf("base URL = %q, want %q", got, want)
	}

	q := u.Query()
	want := map[string]string{
		// info_hash is 20 raw bytes, not hex — it must survive the round trip
		// through percent-encoding byte for byte.
		"info_hash":  string(infoHash[:]),
		"peer_id":    string(c.peerID[:]),
		"port":       strconv.Itoa(DefaultPort),
		"uploaded":   "100",
		"downloaded": "400",
		"left":       "600",
		"compact":    "1",
		"numwant":    "50",
		"event":      "started",
	}
	for key, wantVal := range want {
		if got := q.Get(key); got != wantVal {
			t.Errorf("%s = %q, want %q", key, got, wantVal)
		}
	}
}

func TestBuildAnnounceURLOmitsPeriodicEvent(t *testing.T) {
	c := NewClient("http://tracker.test/announce", [20]byte{}, p2p.GenerateID())

	raw, err := c.BuildAnnounceURL(Progress{Left: 100})
	if err != nil {
		t.Fatalf("failed to build announce URL: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("unparseable URL: %v", err)
	}

	// A routine re-announce must leave the parameter out altogether, not send
	// it empty — "event=" is not a value the spec defines.
	if _, present := u.Query()["event"]; present {
		t.Errorf("periodic announce must omit event, got event=%q", u.Query().Get("event"))
	}
}

// TestAnnounceSequence walks a whole session against a stub tracker: join,
// routine re-announce, then finish.
func TestAnnounceSequence(t *testing.T) {
	// Built before the server starts: compactPeers calls t.Fatalf, which is
	// only legal on the test's own goroutine.
	body := okResponse(compactPeers(t, "127.0.0.1:6881"))

	var mu sync.Mutex
	var seen []url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.Query())
		mu.Unlock()
		w.Write([]byte(body))
	}))
	defer srv.Close()

	c := NewClient(srv.URL+"/announce", [20]byte{1, 2, 3}, p2p.GenerateID())

	steps := []Progress{
		{Left: 1000, Event: EventStarted},
		{Downloaded: 400, Left: 600},
		{Downloaded: 1000, Left: 0, Event: EventCompleted},
	}
	for i, p := range steps {
		if _, err := c.Announce(context.Background(), p); err != nil {
			t.Fatalf("announce %d: %v", i+1, err)
		}
	}

	mu.Lock()
	defer mu.Unlock()

	if len(seen) != len(steps) {
		t.Fatalf("tracker saw %d announces, want %d", len(seen), len(steps))
	}

	// The peer ID is this client's identity for the whole session. If it drifts,
	// the tracker counts each announce as a brand-new peer.
	for i := 1; i < len(seen); i++ {
		if got, first := seen[i].Get("peer_id"), seen[0].Get("peer_id"); got != first {
			t.Errorf("announce %d peer_id = %q, want %q (must not change)", i+1, got, first)
		}
	}

	if got := seen[0].Get("event"); got != string(EventStarted) {
		t.Errorf("first announce event = %q, want %q", got, EventStarted)
	}
	if _, present := seen[1]["event"]; present {
		t.Errorf("re-announce sent event=%q, want it omitted", seen[1].Get("event"))
	}
	if got := seen[2].Get("event"); got != string(EventCompleted) {
		t.Errorf("final announce event = %q, want %q", got, EventCompleted)
	}

	for i, wantLeft := range []string{"1000", "600", "0"} {
		if got := seen[i].Get("left"); got != wantLeft {
			t.Errorf("announce %d left = %q, want %q", i+1, got, wantLeft)
		}
	}
}

func TestParseAnnounceResponse(t *testing.T) {
	three := []string{"127.0.0.1:6881", "127.0.0.1:6882", "192.168.1.10:51413"}

	tests := []struct {
		name         string
		body         string
		wantErr      bool
		wantInterval int64
		wantComplete int
		wantPeers    []string
	}{
		{
			name:         "compact, three peers",
			body:         okResponse(compactPeers(t, three...)),
			wantInterval: 1800,
			wantComplete: 2740,
			wantPeers:    three,
		},
		{
			name:         "compact, single peer",
			body:         okResponse(compactPeers(t, "127.0.0.1:6881")),
			wantInterval: 1800,
			wantComplete: 2740,
			wantPeers:    []string{"127.0.0.1:6881"},
		},
		{
			// A tracker with nobody in the swarm yet. Not an error.
			name:         "empty peer list",
			body:         okResponse(""),
			wantInterval: 1800,
			wantComplete: 2740,
			wantPeers:    nil,
		},
		{
			// The original hand-written mock: structurally valid, one peer, but
			// the address is unroutable. Kept to pin down that it parses rather
			// than erroring — the flaw is the fixture, not the format.
			name:         "all-zero peer parses as 0.0.0.0:0",
			body:         okResponse("\x00\x00\x00\x00\x00\x00"),
			wantInterval: 1800,
			wantComplete: 2740,
			wantPeers:    []string{"0.0.0.0:0"},
		},
		{
			// Trackers reject unknown info hashes with a different dictionary
			// shape: no interval, no peers. Must be detected before any other
			// field is read.
			name:    "failure reason must be an error",
			body:    "d14:failure reason63:Requested download is not authorized for use with this tracker.e",
			wantErr: true,
		},
		{
			// 5 bytes is not a whole number of peers. Must error, never panic
			// slicing past the end.
			name:    "peers blob not a multiple of 6",
			body:    okResponse("\x7f\x00\x00\x01\x1a"),
			wantErr: true,
		},
		{
			// BEP 3's original shape: peers as a list of dictionaries. Some
			// trackers still send this even when compact=1 was requested, so
			// peers is either a string or a []any.
			name:         "non-compact list of dictionaries",
			body:         "d8:intervali1800e5:peersld2:ip9:127.0.0.17:peer id20:-TC0001-abcdefghijkl4:porti6881eeee",
			wantInterval: 1800,
			wantComplete: 0,
			wantPeers:    []string{"127.0.0.1:6881"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseResponse([]byte(tt.body))

			if tt.wantErr {
				if err == nil {
					t.Fatalf("want an error, got nil (response %+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Interval != tt.wantInterval {
				t.Errorf("Interval = %d, want %d", got.Interval, tt.wantInterval)
			}
			if got.Complete != tt.wantComplete {
				t.Errorf("Complete = %d, want %d", got.Complete, tt.wantComplete)
			}

			if len(got.Peers) != len(tt.wantPeers) {
				t.Fatalf("got %d peers, want %d", len(got.Peers), len(tt.wantPeers))
			}
			for i, wantAddr := range tt.wantPeers {
				if addr := peerAddr(got.Peers[i]); addr != wantAddr {
					t.Errorf("peer %d = %s, want %s", i, addr, wantAddr)
				}
			}
		})
	}
}
