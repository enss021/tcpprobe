package main

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// stubDialer fakes connect outcomes without touching the network.
type stubDialer struct {
	fail map[string]bool
}

func (d stubDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if d.fail[address] {
		return nil, &net.OpError{Op: "dial", Net: network, Err: os.ErrDeadlineExceeded}
	}
	client, server := net.Pipe()
	server.Close()
	return client, nil
}

func TestProberRunKeepsEveryTarget(t *testing.T) {
	prober := &Prober{Dialer: stubDialer{}, Timeout: time.Second, Workers: 2}
	results := prober.Run(context.Background(), []string{"a:80", "b:80", "c:80"})
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	for _, r := range results {
		if !r.OK {
			t.Fatalf("%s failed: %s", r.Target, r.Error)
		}
	}
}

func TestProberLabelsTimeouts(t *testing.T) {
	prober := &Prober{
		Dialer:  stubDialer{fail: map[string]bool{"bad:80": true}},
		Timeout: 50 * time.Millisecond,
		Workers: 4,
	}
	seen := make(map[string]Result)
	for _, r := range prober.Run(context.Background(), []string{"bad:80", "good:80"}) {
		seen[r.Target] = r
	}
	if seen["bad:80"].OK || seen["bad:80"].Error != "timeout" {
		t.Fatalf("bad:80 = %+v, want timeout", seen["bad:80"])
	}
	if !seen["good:80"].OK {
		t.Fatal("good:80 should have succeeded")
	}
}

func TestReadTargetsSkipsCommentsAndAddsPort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "targets.txt")
	body := "# primary\n\ndb.internal:443\napi.internal\n[::1]\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	targets, err := ReadTargets(path, "80")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"db.internal:443", "api.internal:80", "[::1]:80"}
	if len(targets) != len(want) {
		t.Fatalf("got %v, want %v", targets, want)
	}
	for i := range want {
		if targets[i] != want[i] {
			t.Fatalf("target %d = %q, want %q", i, targets[i], want[i])
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		msg  string
		want string
	}{
		{"dial tcp: i/o timeout", "timeout"},
		{"connect: connection refused", "refused"},
		{"lookup nope: no such host", "dns"},
		{"network is unreachable", "unreachable"},
		{"something odd", "error"},
	}
	for _, tc := range cases {
		if got := classify(errors.New(tc.msg)); got != tc.want {
			t.Fatalf("classify(%q) = %q, want %q", tc.msg, got, tc.want)
		}
	}
}
