package models

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestRequestBodiesUseTheDaemonFieldNames(t *testing.T) {
	cases := []struct {
		name string
		body func() ([]byte, error)
		want string
	}{
		{"play", func() ([]byte, error) { return NewPlayRequest("spotify:track:a", "spotify:track:b", true) },
			`{"uri":"spotify:track:a","skip_to_uri":"spotify:track:b","paused":true}`},
		{"seek", func() ([]byte, error) { return NewSeekRequest(1500, true) }, `{"position":1500,"relative":true}`},
		{"volume", func() ([]byte, error) { return NewVolumeRequest(-5, true) }, `{"volume":-5,"relative":true}`},
		{"shuffle", func() ([]byte, error) { return NewShuffleRequest(true) }, `{"shuffle_context":true}`},
	}
	for _, c := range cases {
		got, err := c.body()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if string(got) != c.want {
			t.Errorf("%s = %s, want %s", c.name, got, c.want)
		}
	}
}

func TestIsReplayableContextOnlyAcceptsAlbumsAndPlaylists(t *testing.T) {
	for uri, want := range map[string]bool{
		"spotify:album:1":    true,
		"spotify:playlist:1": true,
		"spotify:artist:1":   false,
		"spotify:track:1":    false,
		"spotify:show:1":     false,
		"":                   false,
	} {
		if got := IsReplayableContext(uri); got != want {
			t.Errorf("IsReplayableContext(%q) = %v, want %v", uri, got, want)
		}
	}
}

func TestIsAutoplayContext(t *testing.T) {
	for uri, want := range map[string]bool{
		"spotify:station:track:1": true,
		"spotify:playlist:1":      false,
		"spotify:album:1":         false,
		"":                        false,
	} {
		if got := IsAutoplayContext(uri); got != want {
			t.Errorf("IsAutoplayContext(%q) = %v, want %v", uri, got, want)
		}
	}
}

func TestDecodersReadDaemonJSON(t *testing.T) {
	h, err := DecodeHealthResponse([]byte(`{"playback_ready":true}`))
	if err != nil || !h.PlaybackReady {
		t.Fatalf("health = %+v, %v", h, err)
	}
	v, err := DecodeVolumeResponse([]byte(`{"value":40,"max":100}`))
	if err != nil || v.Value != 40 || v.Max != 100 {
		t.Fatalf("volume = %+v, %v", v, err)
	}
	r, err := DecodeResolveTracksResponse([]byte(`{"uri":"spotify:playlist:p","total":1,"tracks":[{"uri":"spotify:track:a","name":"A","artists":["X"]}]}`))
	if err != nil || r.Total != 1 || r.Tracks[0].Name != "A" || r.Tracks[0].Artists[0] != "X" {
		t.Fatalf("resolve = %+v, %v", r, err)
	}
	for name, fn := range map[string]func() error{
		"health":  func() error { _, err := DecodeHealthResponse([]byte(`nope`)); return err },
		"volume":  func() error { _, err := DecodeVolumeResponse([]byte(`nope`)); return err },
		"resolve": func() error { _, err := DecodeResolveTracksResponse([]byte(`nope`)); return err },
	} {
		var syn *json.SyntaxError
		if err := fn(); !errors.As(err, &syn) {
			t.Errorf("%s: bad JSON should give a syntax error, got %v", name, err)
		}
	}
}
