package app

import (
	"net/http"
	"testing"

	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

func TestSecondNameEnterCreatesOnce(t *testing.T) {
	h := editHarness(t)
	h.Key("c")
	in := overlay.InputMsg{Overlay: editNameOverlayID, Text: "Night Mix"}
	h.Send(in)
	h.Send(in)
	if n := len(requests(h, createPath)); n != 1 {
		t.Fatalf("%d creates", n)
	}
}

func TestSecondDeleteYDeletesOnce(t *testing.T) {
	h := editHarness(t)
	h.Key("D")
	yes := overlay.ConfirmMsg{Overlay: editConfirmOverlayID, Yes: true, Row: overlay.Row{ID: pl01, Label: "Playlist 01", Data: true}}
	h.Send(yes)
	h.Send(yes)
	if n := len(requests(h, "/library/playlists/remove")); n != 1 {
		t.Fatalf("%d deletes", n)
	}
}

func TestPinQuestionDoesNotCoverAnotherOverlay(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.keys("P", "t", "P", "enter")
	const id = "other"
	h.m.openOverlay(overlay.New(overlay.Config{ID: id}))
	h.Send(pinAddCheckedMsg{uris: []string{trackTest}, has: true})
	if h.m.overlay == nil || h.m.overlay.ID() != id {
		t.Fatal("the question took over the open overlay")
	}
	if n := posts(h, addPath); n != 0 {
		t.Fatalf("%d adds", n)
	}
}

func TestPinAddRechecksUnderTheLock(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.keys("P", "t", "P", "enter")
	h.daemon.SetPlaylistTracks(pl01, trackTest) // added by someone else since the check
	h.Send(pinAddCheckedMsg{uris: []string{trackTest}})
	if n := posts(h, addPath); n != 0 {
		t.Fatalf("%d adds of a song already there", n)
	}
}

func TestPickerAddRechecksUnderTheLock(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	h.daemon.SetPlaylistTracks(plMine, trackTest) // after the picker's lookup
	h.Key("enter")
	if n := len(requests(h, addPath)); n != 0 {
		t.Fatalf("%d adds of a song already there", n)
	}
	wantView(t, h, "Already in Road Trip")
}

func TestCreateErrorStillRefetchesListing(t *testing.T) {
	h := editHarness(t)
	h.daemon.SetStatus(createPath, http.StatusInternalServerError)
	h.Key("c")
	typeText(h, "X")
	h.Key("enter")
	if gets(h, "/library/playlists") == 0 {
		t.Fatalf("listing not refetched: %+v", h.daemon.Requests())
	}
	wantView(t, h, "Create playlist: ")

	p := playlistHarness(t)
	p.daemon.SetStatus(createPath, http.StatusInternalServerError)
	p.Key("+")
	pickNew(t, p, "Night Mix")
	p.daemon.Reset()
	p.Key("enter")
	if gets(p, "/library/playlists") == 0 {
		t.Fatalf("picker create: listing not refetched: %+v", p.daemon.Requests())
	}
}

func TestLoadingClearsAHeldError(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.m.holdError("art file: bad")
	h.Send(common.MediaRequest{Kind: common.PlayTrack, PanelKind: common.Tracks, EntityURI: trackTest})
	h.Emit(testSongEvent())
	wantView(t, h, "Test Song")
}
