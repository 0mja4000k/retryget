package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Getter struct {
	Client    *http.Client
	BaseDelay time.Duration
	MaxDelay  time.Duration
	Attempts  int
	Sleep     func(context.Context, time.Duration) error
	Out       io.Writer
}

func (g Getter) Get(ctx context.Context, url string) error {
	if g.Attempts < 1 {
		return errors.New("attempts must be positive")
	}
	if g.Client == nil {
		g.Client = http.DefaultClient
	}
	if g.BaseDelay <= 0 {
		g.BaseDelay = 250 * time.Millisecond
	}
	if g.MaxDelay <= 0 {
		g.MaxDelay = 5 * time.Second
	}
	if g.MaxDelay < g.BaseDelay {
		g.MaxDelay = g.BaseDelay
	}
	if g.Sleep == nil {
		g.Sleep = sleepContext
	}

	var last error
	for attempt := 1; attempt <= g.Attempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := g.Client.Do(req)
		if err == nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				_, copyErr := io.Copy(io.Discard, resp.Body)
				closeErr := resp.Body.Close()
				if copyErr != nil {
					last = copyErr
				} else if closeErr != nil {
					last = closeErr
				} else {
					return nil
				}
			} else {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				last = fmt.Errorf("status %s", resp.Status)
				if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
					return last
				}
			}
		} else {
			last = err
		}

		if attempt == g.Attempts {
			break
		}
		delay := g.backoff(attempt)
		if g.Out != nil {
			fmt.Fprintf(g.Out, "retry %d/%d in %s: %v\n", attempt, g.Attempts, delay, last)
		}
		if err := g.Sleep(ctx, delay); err != nil {
			return err
		}
	}
	return fmt.Errorf("after %d attempts: %w", g.Attempts, last)
}

func (g Getter) backoff(attempt int) time.Duration {
	d := g.BaseDelay
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= g.MaxDelay {
			return g.MaxDelay
		}
	}
	if d > g.MaxDelay {
		return g.MaxDelay
	}
	return d
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
