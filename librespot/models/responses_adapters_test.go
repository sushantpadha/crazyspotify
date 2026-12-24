package models

import (
	"strings"
	"testing"
)

func TestDecodePlayerEventMetadata(t *testing.T) {
	cover := "https://images.spotify.test/cover.jpg"
	raw := `{
		"type": "metadata",
		"data": {
			
			"uri": "spotify:track:track-id",
			"name": "Track",
			"artist_names": ["Artist One", "Artist Two"],
			"album_name": "Album",
			"album_cover_url": "` + cover + `",
			"position": 42000,
			"duration": 180000
		}
	}`

	event, err := DecodePlayerEvent([]byte(raw))
	if err != nil {
		t.Fatalf("DecodePlayerEvent(metadata) error = %v, want nil", err)
	}
	if event.Type != EventTypeMetadata {
		t.Fatalf("event.Type = %q, want metadata", event.Type)
	}
	if event.Metadata == nil {
		t.Fatal("event.Metadata = nil, want payload")
	}
	if event.Playing != nil || event.Paused != nil || event.Stopped != nil || event.Seek != nil || event.Volume != nil {
		t.Fatalf("non-metadata payloads should be nil: %#v", event)
	}
	if event.Metadata.ContextURI != "" || event.Metadata.URI != "spotify:track:track-id" {
		t.Fatalf("metadata URIs = %q/%q, want no context and the track URI", event.Metadata.ContextURI, event.Metadata.URI)
	}
	if event.Metadata.Name != "Track" || event.Metadata.AlbumName != "Album" {
		t.Fatalf("metadata names = %q/%q, want Track/Album", event.Metadata.Name, event.Metadata.AlbumName)
	}
	if len(event.Metadata.ArtistNames) != 2 || event.Metadata.ArtistNames[0] != "Artist One" || event.Metadata.ArtistNames[1] != "Artist Two" {
		t.Fatalf("metadata artists = %#v, want two artist names", event.Metadata.ArtistNames)
	}
	if event.Metadata.AlbumCoverURL == nil || *event.Metadata.AlbumCoverURL != cover {
		t.Fatalf("metadata cover = %#v, want %q", event.Metadata.AlbumCoverURL, cover)
	}
	if event.Metadata.Position != 42000 || event.Metadata.Duration != 180000 {
		t.Fatalf("metadata position/duration = %d/%d, want 42000/180000", event.Metadata.Position, event.Metadata.Duration)
	}
}

func TestDecodePlayerEventTransportPayloads(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		assert func(t *testing.T, event PlayerEvent)
	}{
		{
			name: "will_play",
			raw:  `{"type":"will_play","data":{"context_uri":"spotify:playlist:p","uri":"spotify:track:t","play_origin":"crazyspotify"}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.WillPlay == nil || event.WillPlay.ContextURI != "spotify:playlist:p" || event.WillPlay.URI != "spotify:track:t" {
					t.Fatalf("event.WillPlay = %#v", event.WillPlay)
				}
			},
		},
		{
			name: "playing",
			raw:  `{"type":"playing","data":{"context_uri":"spotify:playlist:p","uri":"spotify:track:t","resume":true,"play_origin":"crazyspotify"}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.Playing == nil {
					t.Fatal("event.Playing = nil, want payload")
				}
				if !event.Playing.Resume || event.Playing.URI != "spotify:track:t" || event.Playing.ContextURI != "spotify:playlist:p" {
					t.Fatalf("event.Playing = %#v, want resume payload for spotify:track:t", event.Playing)
				}
			},
		},
		{
			name: "paused",
			raw:  `{"type":"paused","data":{"context_uri":"spotify:playlist:p","uri":"spotify:track:t","play_origin":"crazyspotify"}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.Paused == nil {
					t.Fatal("event.Paused = nil, want payload")
				}
				if event.Paused.URI != "spotify:track:t" || event.Paused.ContextURI != "spotify:playlist:p" {
					t.Fatalf("event.Paused = %#v, want paused payload for spotify:track:t", event.Paused)
				}
			},
		},
		{
			name: "stopped",
			raw:  `{"type":"stopped","data":{"play_origin":"crazyspotify"}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.Stopped == nil {
					t.Fatal("event.Stopped = nil, want payload")
				}
				if event.Stopped.PlayOrigin != "crazyspotify" {
					t.Fatalf("event.Stopped.PlayOrigin = %q, want crazyspotify", event.Stopped.PlayOrigin)
				}
			},
		},
		{
			name: "seek",
			raw:  `{"type":"seek","data":{"context_uri":"spotify:playlist:p","uri":"spotify:track:t","position":5000,"duration":180000,"play_origin":"crazyspotify"}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.Seek == nil {
					t.Fatal("event.Seek = nil, want payload")
				}
				if event.Seek.Position != 5000 || event.Seek.Duration != 180000 {
					t.Fatalf("event.Seek position/duration = %d/%d, want 5000/180000", event.Seek.Position, event.Seek.Duration)
				}
			},
		},
		{
			name: "volume",
			raw:  `{"type":"volume","data":{"value":32768,"max":65535}}`,
			assert: func(t *testing.T, event PlayerEvent) {
				t.Helper()
				if event.Volume == nil {
					t.Fatal("event.Volume = nil, want payload")
				}
				if event.Volume.Value != 32768 || event.Volume.Max != 65535 {
					t.Fatalf("event.Volume = %#v, want 32768/65535", event.Volume)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := DecodePlayerEvent([]byte(tt.raw))
			if err != nil {
				t.Fatalf("DecodePlayerEvent(%s) error = %v, want nil", tt.name, err)
			}
			tt.assert(t, event)
		})
	}
}

func TestDecodePlayerEventRejectsUnsupportedEventType(t *testing.T) {
	_, err := DecodePlayerEvent([]byte(`{"type":"unknown","data":{}}`))
	if err == nil {
		t.Fatal("DecodePlayerEvent() error = nil, want unsupported event error")
	}
	if !strings.Contains(err.Error(), "unsupported event type: unknown") {
		t.Fatalf("DecodePlayerEvent() error = %q, want unsupported event error", err.Error())
	}
}

func TestDecodePlayerEventRejectsMalformedPayload(t *testing.T) {
	_, err := DecodePlayerEvent([]byte(`{"type":"volume","data":{"value":"loud","max":65535}}`))
	if err == nil {
		t.Fatal("DecodePlayerEvent() error = nil, want payload decode error")
	}
}

func TestDecodePlayerEventPlaybackError(t *testing.T) {
	raw := `{"type":"playback_error","data":{"context_uri":"spotify:album:a","uri":"spotify:track:t","play_origin":"api","stage":"load","kind":"restricted","unplayable":true,"message":"failed retrieving aes key with code 1"}}`
	ev, err := DecodePlayerEvent([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	want := PlaybackErrorEventData{ContextURI: "spotify:album:a", URI: "spotify:track:t", PlayOrigin: "api", Stage: "load", Kind: "restricted", Unplayable: true, Message: "failed retrieving aes key with code 1"}
	if ev.Type != EventTypePlaybackError || ev.PlaybackError == nil || *ev.PlaybackError != want {
		t.Fatalf("event = %#v, want playback_error %+v", ev, want)
	}
	if ev.Metadata != nil || ev.Playing != nil || ev.Stopped != nil {
		t.Fatalf("other payloads should be nil: %#v", ev)
	}
}

func TestDecodePlayerEventPlaybackErrorBadPayload(t *testing.T) {
	if _, err := DecodePlayerEvent([]byte(`{"type":"playback_error","data":"nope"}`)); err == nil {
		t.Fatal("want an error for a payload that is not an object")
	}
}

// active and inactive carry no payload.
func TestDecodePlayerEventActiveInactive(t *testing.T) {
	for _, typ := range []EventType{EventTypeActive, EventTypeInactive} {
		for _, raw := range []string{`{"type":"` + string(typ) + `"}`, `{"type":"` + string(typ) + `","data":null}`} {
			event, err := DecodePlayerEvent([]byte(raw))
			if err != nil || event.Type != typ {
				t.Fatalf("DecodePlayerEvent(%s) = %+v, %v", raw, event, err)
			}
		}
	}
}
