package art

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// testFetcher sends every connection to a TLS test server, so URLs keep their
// real host names and pass the host check.
func testFetcher(t *testing.T, h http.HandlerFunc) *Fetcher {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	tr := srv.Client().Transport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.TLSClientConfig = &tls.Config{RootCAs: tr.TLSClientConfig.RootCAs, ServerName: "example.com"}
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
	}
	f := NewFetcher()
	f.transport = tr
	return f
}

func serve(body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(body) }
}

const cover = "https://i.scdn.co/image/abc"

func TestFetchDecodesPNGAndJPEG(t *testing.T) {
	var j bytes.Buffer
	if err := jpeg.Encode(&j, image.NewRGBA(image.Rect(0, 0, 8, 6)), nil); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"png": pngBytes(t, 8, 6), "jpeg": j.Bytes()} {
		t.Run(name, func(t *testing.T) {
			img, err := testFetcher(t, serve(body)).Fetch(context.Background(), cover)
			if err != nil {
				t.Fatal(err)
			}
			if got := img.Bounds().Size(); got != image.Pt(8, 6) {
				t.Fatalf("size = %v", got)
			}
		})
	}
}

func TestFetchSendsNoIdentity(t *testing.T) {
	body := pngBytes(t, 2, 2)
	f := testFetcher(t, func(w http.ResponseWriter, r *http.Request) {
		for _, h := range []string{"User-Agent", "Cookie", "Authorization"} {
			if v := r.Header.Get(h); v != "" {
				t.Errorf("%s = %q, want none", h, v)
			}
		}
		w.Write(body)
	})
	if _, err := f.Fetch(context.Background(), cover); err != nil {
		t.Fatal(err)
	}
}

func TestFetchRejectsBadURLs(t *testing.T) {
	var hits atomic.Int32
	f := testFetcher(t, func(http.ResponseWriter, *http.Request) { hits.Add(1) })
	for _, u := range []string{
		"http://i.scdn.co/a",
		"https://example.com/a",
		"https://scdn.co.example.com/a",
		"https://evilscdn.co/a",
		"https://i.scdn.co:8443/a",
		"https://user@i.scdn.co/a",
		"https://i.scdn.co@example.com/a",
		"https://[fe80::1%25x.scdn.co]/a",
		"https://i.scdn.co./a",
		"file:///etc/passwd",
		"https:i.scdn.co",
		"",
		"://",
	} {
		if _, err := f.Fetch(context.Background(), u); !errors.Is(err, errURL) {
			t.Errorf("Fetch(%q) error = %v, want errURL", u, err)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("%d requests sent", hits.Load())
	}
}

func TestFetchAllowsScdnHosts(t *testing.T) {
	f := testFetcher(t, serve(pngBytes(t, 2, 2)))
	// The test certificate is checked against ServerName, not these hosts.
	for _, u := range []string{"https://scdn.co/a", "https://I.SCDN.CO/a", "https://i.scdn.co:443/a", "https://mosaic.i.scdn.co/a"} {
		if _, err := f.Fetch(context.Background(), u); err != nil {
			t.Errorf("Fetch(%q): %v", u, err)
		}
	}
}

func TestFetchRedirects(t *testing.T) {
	body := pngBytes(t, 2, 2)
	var target string
	var hops atomic.Int32
	f := testFetcher(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/image/abc":
			http.Redirect(w, r, target, http.StatusFound)
		case r.URL.Path == "/loop":
			hops.Add(1)
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			w.Write(body)
		}
	})

	for _, bad := range []string{"https://example.com/a", "http://i.scdn.co/a", "https://i.scdn.co:8443/a"} {
		target = bad
		if _, err := f.Fetch(context.Background(), cover); !errors.Is(err, errURL) {
			t.Errorf("redirect to %q: error = %v, want errURL", bad, err)
		}
	}

	target = "https://other.scdn.co/a"
	if _, err := f.Fetch(context.Background(), cover); err != nil {
		t.Fatalf("redirect within scdn.co: %v", err)
	}

	if _, err := f.Fetch(context.Background(), "https://i.scdn.co/loop"); err == nil {
		t.Fatal("redirect loop succeeded")
	}
	if got := hops.Load(); got != maxRedirects+1 {
		t.Fatalf("requests in loop = %d, want %d", got, maxRedirects+1)
	}
}

func TestFetchRejectsBadResponses(t *testing.T) {
	var g bytes.Buffer
	if err := gif.Encode(&g, image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black}), nil); err != nil {
		t.Fatal(err)
	}
	valid := pngBytes(t, 64, 64)
	// A valid header that claims a huge image and has no pixel data: the size
	// must be refused from the header alone.
	header := func(w, h uint32) []byte {
		ihdr := []byte("IHDR")
		ihdr = binary.BigEndian.AppendUint32(ihdr, w)
		ihdr = binary.BigEndian.AppendUint32(ihdr, h)
		ihdr = append(ihdr, 8, 6, 0, 0, 0)
		out := binary.BigEndian.AppendUint32([]byte("\x89PNG\r\n\x1a\n"), 13)
		out = append(out, ihdr...)
		return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(ihdr))
	}
	tests := []struct {
		name string
		h    http.HandlerFunc
		want string
	}{
		{"not found", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404); w.Write(valid) }, "status 404"},
		{"created", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(201); w.Write(valid) }, "status 201"},
		// A valid image with junk after it would decode if the body were cut.
		{"oversized", serve(append(bytes.Clone(valid), make([]byte, maxBytes)...)), "larger than"},
		{"too wide", serve(header(maxSide+1, 10)), "dimensions"},
		{"too tall", serve(header(10, 100000)), "dimensions"},
		{"empty", serve(header(0, 0)), ""},
		{"not an image", serve([]byte("<html>no</html>")), "unknown format"},
		{"truncated", serve(valid[:len(valid)/2]), "not enough pixel data"},
		{"empty body", serve(nil), ""},
		{"gif", serve(g.Bytes()), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := testFetcher(t, tt.h).Fetch(context.Background(), cover)
			if err == nil || img != nil {
				t.Fatalf("Fetch = %v, %v; want an error", img != nil, err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

// stall sends headers and part of a body, then waits for the client to leave.
func stall(started chan<- struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("\x89PNG"))
		w.(http.Flusher).Flush()
		if started != nil {
			close(started)
		}
		<-r.Context().Done()
	}
}

func TestFetchTimesOutInTheBody(t *testing.T) {
	if NewFetcher().timeout != 5*time.Second {
		t.Fatalf("timeout = %v, want 5s", NewFetcher().timeout)
	}
	f := testFetcher(t, stall(nil))
	f.timeout = 100 * time.Millisecond
	if _, err := f.Fetch(context.Background(), cover); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want deadline exceeded", err)
	}
}

func TestFetchCancel(t *testing.T) {
	started := make(chan struct{})
	f := testFetcher(t, stall(started))
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	if _, err := f.Fetch(ctx, cover); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want canceled", err)
	}
}

func TestFetchSurvivesADecoderPanic(t *testing.T) {
	f := testFetcher(t, serve(pngBytes(t, 2, 2)))
	f.decode = func([]byte) (image.Image, error) { panic("boom") }
	if _, err := f.Fetch(context.Background(), cover); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("error = %v, want the panic as an error", err)
	}
}

func TestFetchCache(t *testing.T) {
	body := pngBytes(t, 2, 2)
	var mu sync.Mutex
	hits := map[string]int{}
	var fail atomic.Bool
	f := testFetcher(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		if fail.Load() {
			w.WriteHeader(500)
			return
		}
		w.Write(body)
	})
	get := func(i int) error {
		_, err := f.Fetch(context.Background(), fmt.Sprintf("https://i.scdn.co/%d", i))
		return err
	}
	count := func(i int) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[fmt.Sprintf("/%d", i)]
	}

	fail.Store(true)
	if get(0) == nil {
		t.Fatal("want an error")
	}
	fail.Store(false)
	for i := range cacheSize {
		if err := get(i); err != nil {
			t.Fatal(err)
		}
	}
	if count(0) != 2 {
		t.Fatalf("a failure was cached: %d requests", count(0))
	}
	// Using 0 again makes 1 the oldest, which the 33rd cover evicts.
	get(0)
	get(cacheSize)
	get(0)
	get(1)
	if count(0) != 2 || count(1) != 2 {
		t.Fatalf("requests for 0 and 1 = %d and %d, want 2 and 2", count(0), count(1))
	}
}

func TestFetchConcurrent(t *testing.T) {
	f := testFetcher(t, serve(pngBytes(t, 2, 2)))
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			if _, err := f.Fetch(context.Background(), fmt.Sprintf("https://i.scdn.co/%d", i%5)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}
