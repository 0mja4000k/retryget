package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	os.Exit(realMain(os.Args[1:]))
}

func realMain(args []string) int {
	fs := flag.NewFlagSet("retryget", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	attempts := fs.Int("attempts", 3, "max attempts per URL")
	timeout := fs.Duration("timeout", 10*time.Second, "per-request timeout")
	base := fs.Duration("base-delay", 250*time.Millisecond, "initial backoff")
	maxDelay := fs.Duration("max-delay", 5*time.Second, "backoff cap")

	rest := args
	var fileArg string
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		fileArg = rest[0]
		rest = rest[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if fileArg == "" {
		if fs.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: retryget urls.txt --attempts 4")
			return 2
		}
		fileArg = fs.Arg(0)
	} else if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: retryget urls.txt --attempts 4")
		return 2
	}
	if *attempts < 1 {
		fmt.Fprintln(os.Stderr, "attempts must be >= 1")
		return 2
	}

	f, err := os.Open(fileArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer f.Close()

	urls, err := readURLs(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "no urls")
		return 1
	}

	getter := Getter{
		Client:    &http.Client{Timeout: *timeout},
		Attempts:  *attempts,
		BaseDelay: *base,
		MaxDelay:  *maxDelay,
		Out:       os.Stderr,
	}
	ctx := context.Background()
	failed := 0
	for _, u := range urls {
		if err := getter.Get(ctx, u); err != nil {
			fmt.Fprintf(os.Stderr, "fail %s: %v\n", u, err)
			failed++
			continue
		}
		fmt.Printf("ok %s\n", u)
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func readURLs(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var urls []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}
