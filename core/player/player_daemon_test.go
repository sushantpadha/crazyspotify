package player

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/librespot"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

func connected(t *testing.T) (*Player, *fakedaemon.Server, context.Context) {
	t.Helper()
	d := fakedaemon.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	p := NewWithLibrespot(librespot.Connect(ctx, d.URL()))
	if err := p.WaitTillReady(); err != nil {
		t.Fatal(err)
	}
	d.Reset()
	return p, d, ctx
}

func lastRequest(t *testing.T, d *fakedaemon.Server) fakedaemon.Request {
	t.Helper()
	reqs := d.Requests()
	if len(reqs) == 0 {
		t.Fatal("no request reached the daemon")
	}
	return reqs[len(reqs)-1]
}

func TestTransportCallsReachDaemonWithArguments(t *testing.T) {
	p, d, ctx := connected(t)
	cases := []struct {
		name string
		call func() error
		path string
		body map[string]any
	}{
		{"load paused", func() error { return p.LoadTrack(ctx, "spotify:track:a", "") }, "/player/play", map[string]any{"uri": "spotify:track:a", "paused": true}},
		{"play pause", func() error { return p.PlayPause(ctx) }, "/player/playpause", nil},
		{"seek", func() error { return p.Seek(ctx, 5000, true) }, "/player/seek", map[string]any{"position": float64(5000), "relative": true}},
		{"next", func() error { return p.Next(ctx) }, "/player/next", nil},
		{"previous", func() error { return p.Previous(ctx) }, "/player/prev", nil},
		{"volume", func() error { return p.SetVolume(ctx, -5, true) }, "/player/volume", map[string]any{"volume": float64(-5), "relative": true}},
	}
	for _, c := range cases {
		d.Reset()
		if err := c.call(); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		r := lastRequest(t, d)
		if r.Path != c.path {
			t.Errorf("%s: path = %s, want %s", c.name, r.Path, c.path)
		}
		for k, v := range c.body {
			if r.Body[k] != v {
				t.Errorf("%s: body[%s] = %v, want %v", c.name, k, r.Body[k], v)
			}
		}
	}
}

func TestTransportCallsReturnStatusErrors(t *testing.T) {
	p, d, ctx := connected(t)
	cases := map[string]struct {
		path string
		call func() error
	}{
		"play pause": {"/player/playpause", func() error { return p.PlayPause(ctx) }},
		"seek":       {"/player/seek", func() error { return p.Seek(ctx, 1, false) }},
		"next":       {"/player/next", func() error { return p.Next(ctx) }},
		"previous":   {"/player/prev", func() error { return p.Previous(ctx) }},
		"volume":     {"/player/volume", func() error { return p.SetVolume(ctx, 1, false) }},
		"load":       {"/player/play", func() error { return p.LoadTrack(ctx, "spotify:track:a", "") }},
	}
	for name, c := range cases {
		d.SetStatus(c.path, http.StatusInternalServerError)
		if err := c.call(); err == nil {
			t.Errorf("%s: want error on 500", name)
		}
	}
}

func TestGetVolumeAndPlaylistTracks(t *testing.T) {
	p, d, ctx := connected(t)
	v, err := p.GetVolume(ctx)
	if err != nil || v.Value != 50 || v.Max != 100 {
		t.Fatalf("GetVolume = %+v, %v", v, err)
	}
	d.SetResolvedTracks([]models.ResolvedTrack{{URI: "spotify:track:a", Name: "A"}, {URI: "spotify:track:b", Name: "B"}})
	res, err := p.GetPlaylistTracks(ctx, "spotify:playlist:p", 0, 10)
	if err != nil || len(res.Tracks) != 2 || res.Tracks[1].Name != "B" {
		t.Fatalf("GetPlaylistTracks = %+v, %v", res, err)
	}
}

func TestQueueAddRemoveAndSkip(t *testing.T) {
	p, d, ctx := connected(t)
	d.SetQueue([]models.QueueTrack{{URI: "spotify:track:c1", Provider: models.QueueProviderContext}, {URI: "spotify:track:c2", Provider: models.QueueProviderContext}})
	for _, u := range []string{"spotify:track:q1", "spotify:track:q2"} {
		if err := p.AddToQueue(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	q, err := p.Queue(ctx, 10)
	if err != nil || len(q.Tracks) != 4 || q.Tracks[0].URI != "spotify:track:q1" {
		t.Fatalf("Queue = %+v, %v", q, err)
	}
	if err := p.RemoveFromQueue(ctx, 0, "spotify:track:q1"); err != nil {
		t.Fatal(err)
	}
	if got := d.Queue(); len(got) != 3 || got[0].URI != "spotify:track:q2" {
		t.Fatalf("queue after remove = %+v", got)
	}
	// A stale index is a conflict, not a silent success.
	var se *StatusError
	if err := p.RemoveFromQueue(ctx, 0, "spotify:track:gone"); !errors.As(err, &se) || se.Code != http.StatusConflict {
		t.Fatalf("stale remove err = %v", err)
	}
	if err := p.SkipTo(ctx, 1, "spotify:track:c1"); err != nil {
		t.Fatal(err)
	}
	// The queued track stays queued and plays next after the context track.
	if got := d.Queue(); len(got) != 2 || got[0].URI != "spotify:track:q2" || got[1].URI != "spotify:track:c2" {
		t.Fatalf("queue after skip = %+v", got)
	}
	// Jumping to a queued track drops the queued ones before it.
	if err := p.SkipTo(ctx, 0, "spotify:track:q2"); err != nil {
		t.Fatal(err)
	}
	if got := d.Queue(); len(got) != 1 || got[0].URI != "spotify:track:c2" {
		t.Fatalf("queue after queued skip = %+v", got)
	}
}

func TestRepeatContextAndOutput(t *testing.T) {
	p, d, ctx := connected(t)
	if err := p.SetRepeatContext(ctx, true); err != nil {
		t.Fatal(err)
	}
	if !d.PlayerStatus().RepeatContext {
		t.Fatal("repeat context not set")
	}
	if err := p.SetOutput(ctx, "hw:1"); err != nil {
		t.Fatal(err)
	}
	if d.Output() != "hw:1" {
		t.Fatalf("output = %q", d.Output())
	}
}

func TestLikedSongsRoundTrip(t *testing.T) {
	p, d, ctx := connected(t)
	if err := p.SetLiked(ctx, []string{"spotify:track:a"}, true); err != nil {
		t.Fatal(err)
	}
	if !d.IsLiked("spotify:track:a") {
		t.Fatal("track not liked on daemon")
	}
	if err := p.SetLiked(ctx, []string{"spotify:track:a"}, false); err != nil {
		t.Fatal(err)
	}
	if d.IsLiked("spotify:track:a") {
		t.Fatal("track still liked")
	}
}

func TestPlaylistEditing(t *testing.T) {
	p, d, ctx := connected(t)
	uri, err := p.PlaylistCreate(ctx, "Mix")
	if err != nil || uri == "" {
		t.Fatalf("PlaylistCreate = %q, %v", uri, err)
	}
	if _, err := p.PlaylistCreate(ctx, "  "); err == nil {
		t.Fatal("blank name should be rejected")
	}
	pl, err := p.Playlists(ctx, 0, 50)
	if err != nil || pl.Total != 1 || pl.Items[0].Name != "Mix" {
		t.Fatalf("Playlists = %+v, %v", pl, err)
	}
	if err := p.PlaylistRename(ctx, uri, "Mix 2"); err != nil {
		t.Fatal(err)
	}
	if got := d.Playlists()[0].Name; got != "Mix 2" {
		t.Fatalf("name = %q", got)
	}
	if err := p.PlaylistAddTracks(ctx, uri, []string{"spotify:track:a", "spotify:track:b", "spotify:track:c"}); err != nil {
		t.Fatal(err)
	}
	if err := p.PlaylistMoveTrack(ctx, uri, "spotify:track:a", 0, 2); err != nil {
		t.Fatal(err)
	}
	if got := d.PlaylistTracks(uri); len(got) != 3 || got[2] != "spotify:track:a" {
		t.Fatalf("after move = %v", got)
	}
	if err := p.PlaylistRemoveTrack(ctx, uri, "spotify:track:b", 0); err != nil {
		t.Fatal(err)
	}
	if got := d.PlaylistTracks(uri); len(got) != 2 {
		t.Fatalf("after remove = %v", got)
	}
	var se *StatusError
	if err := p.PlaylistRemoveTrack(ctx, uri, "spotify:track:zzz", 0); !errors.As(err, &se) {
		t.Fatalf("stale remove err = %v", err)
	}
	if err := p.PlaylistRemove(ctx, uri); err != nil {
		t.Fatal(err)
	}
	if len(d.Playlists()) != 0 {
		t.Fatal("playlist still listed")
	}
}

func TestStatusErrorMessage(t *testing.T) {
	e := &StatusError{Action: "add to queue", Code: 409}
	if e.Error() != "failed to add to queue: daemon returned status 409" {
		t.Fatal(e.Error())
	}
}

func TestEventsDeliverDaemonEvents(t *testing.T) {
	p, d, ctx := connected(t)
	if err := p.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Destroy(ctx) })
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := d.WaitConnected(wctx); err != nil {
		t.Fatal(err)
	}
	d.Emit(models.PlayerEvent{Type: models.EventTypeVolume, Volume: &models.VolumeEventData{Value: 7, Max: 100}})
	select {
	case ev := <-p.Events():
		if ev.Type != models.EventTypeVolume || ev.Volume.Value != 7 {
			t.Fatalf("event = %+v", ev)
		}
	case <-wctx.Done():
		t.Fatal("no event")
	}
	if p.DaemonStderr() != nil {
		t.Fatal("no daemon, no stderr")
	}
	if err := p.RestartDaemon(ctx); err != nil {
		t.Fatalf("RestartDaemon without a daemon: %v", err)
	}
	if err := p.WaitTillReady(); err != nil {
		t.Fatal(err)
	}
}

func TestNilPlayerFailsEveryCallCleanly(t *testing.T) {
	var p *Player
	ctx := context.Background()
	if p.AuthCodes() != nil || p.Events() != nil || p.DaemonStderr() != nil || p.Shuffled() {
		t.Fatal("nil player should report nothing")
	}
	if _, _, ok := p.PendingPairing(); ok {
		t.Fatal("nil player has no pairing")
	}
	errs := []error{
		p.PlayTrack(ctx, "u", ""), p.PlayPause(ctx), p.Seek(ctx, 1, false), p.Next(ctx), p.Previous(ctx),
		p.Shuffle(ctx, true), p.SetVolume(ctx, 1, false), p.Start(ctx), p.WaitTillReady(), p.WaitForDaemonFailure(),
		p.RestartDaemon(ctx), p.SetRepeatContext(ctx, true), p.SetLiked(ctx, nil, true),
		p.PlaylistAddTracks(ctx, "p", nil), p.PlaylistRename(ctx, "p", "n"), p.PlaylistRemove(ctx, "p"),
		p.RemoveFromQueue(ctx, 0, "u"), p.PlaylistMoveTrack(ctx, "p", "u", 0, 1), p.PlaylistRemoveTrack(ctx, "p", "u", 0),
	}
	for i, err := range errs {
		if err == nil {
			t.Errorf("call %d: want error", i)
		}
	}
	if _, err := p.GetVolume(ctx); err == nil {
		t.Error("GetVolume: want error")
	}
	if _, err := p.GetPlaylistTracks(ctx, "p", 0, 1); err == nil {
		t.Error("GetPlaylistTracks: want error")
	}
	if _, err := p.Status(ctx); err == nil {
		t.Error("Status: want error")
	}
	if _, err := p.Queue(ctx, 1); err == nil {
		t.Error("Queue: want error")
	}
	if _, err := p.Liked(ctx, nil); err == nil {
		t.Error("Liked: want error")
	}
	if _, err := p.Playlists(ctx, 0, 1); err == nil {
		t.Error("Playlists: want error")
	}
	if _, err := p.PlaylistContains(ctx, "p", nil); err == nil {
		t.Error("PlaylistContains: want error")
	}
	if _, err := p.PlaylistCreate(ctx, "n"); err == nil {
		t.Error("PlaylistCreate: want error")
	}
	p.Destroy(ctx)
	if _, err := (&Player{}).Status(ctx); err == nil {
		t.Error("empty player: want error")
	}
}
