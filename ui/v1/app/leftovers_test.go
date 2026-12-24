package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

func TestPlusAddsEveryPageOfAnAlbumToThePin(t *testing.T) {
	h := wsHarness(t, 160, 48)
	h.web.Handle("GET /albums/{id}/tracks", func(w http.ResponseWriter, r *http.Request) {
		var offset int
		fmt.Sscan(r.URL.Query().Get("offset"), &offset)
		var items []map[string]string
		for i := offset; i < min(offset+50, 60); i++ {
			items = append(items, map[string]string{"uri": fmt.Sprintf("spotify:track:%02d", i)})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "offset": offset, "limit": 50, "total": 60})
	})
	h.keys("P", "t", "tab", "tab", "P") // pin Playlist 01, then albums in full screen
	h.daemon.Reset()
	h.Key("+")
	sent := 0
	for _, r := range h.daemon.Requests() {
		if r.Path == "/library/playlists/add_tracks" {
			uris, _ := r.Body["uris"].([]any)
			sent += len(uris)
		}
	}
	if sent != 60 {
		t.Fatalf("added %d tracks, want 60: %+v", sent, h.daemon.Requests())
	}
}

func TestFailedLoadIsInTheErrorColour(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Theme.Name = utils.ThemeGruvbox
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 100, 40)
	h.Key("P")
	// Update alone: running the status message's cmd would wait it out.
	h.m.Update(mediaLoadErrMsg{err: errors.New("boom"), request: common.MediaRequest{PanelKind: common.Playlists}})
	want := theme.Current().ErrorStyle().Render("Failed to load library")
	start, _, _ := strings.Cut(want, "Failed")
	if v := h.m.View().Content; !strings.Contains(v, start+"Failed") {
		t.Fatalf("status not in the error colour:\n%q", v)
	}
}
