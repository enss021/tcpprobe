package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tcpprobe:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	workers := fs.Int("workers", 16, "number of concurrent connects")
	timeout := fs.Duration("timeout", 3*time.Second, "connect timeout per target")
	format := fs.String("format", "text", "report format: text or json")
	outPath := fs.String("out", "", "write the report to this file")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: tcpprobe targets.txt [--workers 16]")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("unknown format %q, want text or json", *format)
	}

	targets, err := ReadTargets(fs.Arg(0), "80")
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("%s has no targets", fs.Arg(0))
	}

	prober := &Prober{Dialer: &net.Dialer{}, Timeout: *timeout, Workers: *workers}
	summary := Summarize(prober.Run(context.Background(), targets))

	out := stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	if *format == "json" {
		return WriteJSON(out, summary)
	}
	return WriteText(out, summary)
}
