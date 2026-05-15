package main

import (
	"bufio"
	"context"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Result is one connect attempt against a single target.
type Result struct {
	Target  string  `json:"target"`
	Address string  `json:"address"`
	OK      bool    `json:"ok"`
	Error   string  `json:"error,omitempty"`
	Millis  float64 `json:"millis"`
}

// Dialer is the slice of net.Dialer the prober needs, kept small for tests.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// Prober runs connect checks with a fixed number of workers.
type Prober struct {
	Dialer  Dialer
	Timeout time.Duration
	Workers int
}

// Run probes every target and collects results as they finish.
func (p *Prober) Run(ctx context.Context, targets []string) []Result {
	if len(targets) == 0 {
		return nil
	}

	workers := p.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > len(targets) {
		workers = len(targets)
	}

	jobs := make(chan string)
	results := make(chan Result)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobs {
				results <- p.probeOne(ctx, target)
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, target := range targets {
			select {
			case jobs <- target:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]Result, 0, len(targets))
	for r := range results {
		out = append(out, r)
	}
	return out
}

func (p *Prober) probeOne(ctx context.Context, target string) Result {
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	conn, err := p.Dialer.DialContext(dialCtx, "tcp", target)
	elapsed := time.Since(start)

	res := Result{
		Target:  target,
		Address: target,
		OK:      err == nil,
		Millis:  float64(elapsed.Microseconds()) / 1000,
	}
	if err != nil {
		res.Error = classify(err)
		return res
	}
	res.Address = conn.RemoteAddr().String()
	conn.Close()
	return res
}

// classify reduces a dial error to a short stable label.
func classify(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "deadline exceeded"):
		return "timeout"
	case strings.Contains(msg, "refused"):
		return "refused"
	case strings.Contains(msg, "no such host"):
		return "dns"
	case strings.Contains(msg, "unreachable"):
		return "unreachable"
	}
	return "error"
}

// ReadTargets loads host:port entries, skipping blanks and # comments.
func ReadTargets(path, defaultPort string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var targets []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		targets = append(targets, withPort(line, defaultPort))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return targets, nil
}

func withPort(target, defaultPort string) string {
	if _, _, err := net.SplitHostPort(target); err == nil {
		return target
	}
	if strings.HasPrefix(target, "[") && strings.HasSuffix(target, "]") {
		return target + ":" + defaultPort
	}
	return net.JoinHostPort(target, defaultPort)
}
