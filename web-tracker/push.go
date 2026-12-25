package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Pusher forwards newly detected screenshot filenames to another instance of
// this app (for example the Linux machine showing the map while Windows runs
// the game). The receiving instance re-parses the filename.
type pushUpdate struct {
	Filename string `json:"filename,omitempty"`
	Map      string `json:"map,omitempty"`
}

func (u pushUpdate) label() string {
	if u.Map != "" && u.Filename == "" {
		return "map " + u.Map
	}
	if u.Map != "" {
		return "map " + u.Map + " / " + u.Filename
	}
	return u.Filename
}

type Pusher struct {
	target string
	token  string
	ch     chan pushUpdate
	client *http.Client
}

func NewPusher(target, token string) (*Pusher, error) {
	u, err := normalizePushURL(target)
	if err != nil {
		return nil, err
	}
	return &Pusher{
		target: u,
		token:  token,
		ch:     make(chan pushUpdate, 32),
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func normalizePushURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty push URL")
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("invalid push URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("push URL must use http or https: %q", s)
	}
	if u.Host == "" {
		return "", fmt.Errorf("push URL has no host: %q", s)
	}
	if u.User != nil {
		return "", fmt.Errorf("push URL must not contain credentials: %q", s)
	}
	if !isLocalHost(u.Hostname()) {
		return "", fmt.Errorf("push URL host %q is not local: only loopback or private LAN addresses (RFC1918, ULA, link-local) are allowed", u.Hostname())
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/api/ingest"
	}
	return u.String(), nil
}

func (p *Pusher) Enqueue(name string) {
	p.EnqueueUpdate(pushUpdate{Filename: name})
}

func (p *Pusher) EnqueueMap(mapName string) {
	p.EnqueueUpdate(pushUpdate{Map: mapName})
}

func (p *Pusher) EnqueueUpdate(update pushUpdate) {
	if update.Filename == "" && update.Map == "" {
		return
	}
	select {
	case p.ch <- update:
	default:
		log.Printf("push queue full, dropping %s", update.label())
	}
}

func (p *Pusher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case update := <-p.ch:
			if err := p.send(ctx, update); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("push %s -> %s failed: %v", update.label(), p.target, err)
			}
		}
	}
}

func (p *Pusher) send(ctx context.Context, update pushUpdate) error {
	if update.Filename == "" && update.Map == "" {
		return errors.New("empty push update")
	}
	body, err := json.Marshal(update)
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			delay := time.Duration(attempt) * 300 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, p.target, bytes.NewReader(body))
		if err != nil {
			cancel()
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if p.token != "" {
			req.Header.Set("X-TMT-Token", p.token)
		}
		resp, err := p.client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()
		cancel()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(msg)))
		if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			break
		}
	}
	return lastErr
}
