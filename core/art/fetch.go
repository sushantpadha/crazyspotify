// Package art fetches album covers from Spotify's CDN and draws them as text.
package art

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	fetchTimeout = 5 * time.Second
	maxBytes     = 2 << 20
	maxSide      = 2000
	maxRedirects = 3
	cacheSize    = 32
)

var errURL = errors.New("art: only https URLs on scdn.co are fetched")

// Fetcher downloads covers and keeps the last 32 in memory. It is safe for
// concurrent use. Make one with NewFetcher.
type Fetcher struct {
	// Set only by tests. Nothing outside the package can change where
	// requests go.
	transport http.RoundTripper
	timeout   time.Duration
	decode    func([]byte) (image.Image, error)

	mu    sync.Mutex
	cache []entry // oldest first
}

type entry struct {
	url string
	img image.Image
}

func NewFetcher() *Fetcher {
	return &Fetcher{timeout: fetchTimeout, decode: decode}
}

// Fetch returns the JPEG or PNG at rawURL. The URL comes from outside, so the
// host, size and dimensions are all limited. Failures are not cached.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (img image.Image, err error) {
	if img, ok := f.cached(rawURL); ok {
		return img, nil
	}
	// A bad image must not take the app down.
	defer func() {
		if p := recover(); p != nil {
			img, err = nil, fmt.Errorf("art: decode: %v", p)
		}
	}()
	body, err := f.download(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	img, err = f.decode(body)
	if err != nil {
		return nil, err
	}
	f.store(rawURL, img)
	return img, nil
}

func (f *Fetcher) download(ctx context.Context, rawURL string) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || !allowed(u) {
		return nil, errURL
	}
	// The limit covers redirects and reading the body.
	ctx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	// Empty stops net/http adding its own.
	req.Header.Set("User-Agent", "")
	client := &http.Client{
		Transport: f.transport,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return errors.New("art: too many redirects")
			}
			if !allowed(next.URL) {
				return errURL
			}
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("art: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	// Closing the connection on a cancel can look like a clean end of the body.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(body) > maxBytes {
		return nil, fmt.Errorf("art: image larger than %d bytes", maxBytes)
	}
	return body, nil
}

// allowed reports whether u is https on scdn.co or a subdomain of it.
func allowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	host := u.Hostname()
	// Only plain DNS names: an IPv6 zone such as "fe80::1%x.scdn.co" would
	// otherwise pass the suffix test.
	plain := func(r rune) bool {
		return r == '.' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}
	if strings.IndexFunc(host, func(r rune) bool { return !plain(r) }) >= 0 {
		return false
	}
	host = strings.ToLower(host)
	return host == "scdn.co" || strings.HasSuffix(host, ".scdn.co")
}

// decode reads the header first, so a huge image is refused before its pixels
// are allocated.
func decode(body []byte) (image.Image, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("art: %w", err)
	}
	// Other packages may register more decoders, so name the two allowed.
	var full func(io.Reader) (image.Image, error)
	switch format {
	case "jpeg":
		full = jpeg.Decode
	case "png":
		full = png.Decode
	default:
		return nil, fmt.Errorf("art: unsupported format %q", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxSide || cfg.Height > maxSide {
		return nil, fmt.Errorf("art: bad dimensions %dx%d", cfg.Width, cfg.Height)
	}
	img, err := full(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("art: %w", err)
	}
	return img, nil
}

func (f *Fetcher) cached(url string) (image.Image, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := f.index(url)
	if i < 0 {
		return nil, false
	}
	e := f.cache[i]
	f.cache = append(slices.Delete(f.cache, i, i+1), e)
	return e.img, true
}

func (f *Fetcher) store(url string, img image.Image) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i := f.index(url); i >= 0 {
		f.cache = slices.Delete(f.cache, i, i+1)
	} else if len(f.cache) == cacheSize {
		f.cache = slices.Delete(f.cache, 0, 1)
	}
	f.cache = append(f.cache, entry{url, img})
}

func (f *Fetcher) index(url string) int {
	return slices.IndexFunc(f.cache, func(e entry) bool { return e.url == url })
}
