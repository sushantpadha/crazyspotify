package playlistedit

import (
	"testing"

	"github.com/dubeyKartikay/lazyspotify/librespot/models"
)

var lib = NewLibrary([]models.LibraryPlaylist{
	{URI: "mine", Name: "Mine", CanEdit: true},
	{URI: "collab", Name: "Collab", CanEdit: true, Collaborative: true},
	{URI: "theirs", Name: "Theirs"},
})

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		name   string
		a      Action
		sel    Selection
		want   bool
		notice string
	}{
		{"create anywhere", Create, Selection{}, true, ""},
		{"rename mine", Rename, Selection{Playlist: "mine"}, true, ""},
		{"rename collab", Rename, Selection{Playlist: "collab"}, true, ""},
		{"rename theirs", Rename, Selection{Playlist: "theirs"}, false, "Can't edit Theirs"},
		{"rename nothing", Rename, Selection{}, false, ""},
		{"remove song", RemoveSong, Selection{Playlist: "mine", Song: true}, true, ""},
		{"remove song on playlist row", RemoveSong, Selection{Playlist: "mine"}, false, ""},
		{"move song theirs", MoveSong, Selection{Playlist: "theirs", Song: true}, false, "Can't edit Theirs"},
		{"delete theirs unfollows", Delete, Selection{Playlist: "theirs"}, true, ""},
		{"delete unknown", Delete, Selection{Playlist: "x", Name: "X"}, false, "Not in your library: X"},
		{"unknown name from ui", Rename, Selection{Playlist: "x", Name: "X"}, false, "Can't edit X"},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := Check(c.a, c.sel, lib)
			if v.Go != c.want || v.Notice != c.notice {
				t.Fatalf("verdict = %+v, want go=%v notice=%q", v, c.want, c.notice)
			}
		})
	}
}

func TestDeletePrompt(t *testing.T) {
	if got := DeletePrompt(lib["mine"]); got != "Delete Mine?" {
		t.Fatal(got)
	}
	if got := DeletePrompt(lib["theirs"]); got != "Unfollow Theirs?" {
		t.Fatal(got)
	}
}

func TestMoveQueueIsSerial(t *testing.T) {
	var q MoveQueue
	if !q.Add(Move{From: 0, To: 1}) {
		t.Fatal("first add should start")
	}
	if q.Add(Move{From: 1, To: 2}) {
		t.Fatal("second add must wait")
	}
	if next, more := q.Done(true); !more || next.From != 1 {
		t.Fatalf("next = %+v %v", next, more)
	}
	if _, more := q.Done(true); more {
		t.Fatal("queue should be empty")
	}
	if !q.Add(Move{}) {
		t.Fatal("idle queue should start again")
	}
	q.Add(Move{})
	if _, more := q.Done(false); more || !q.Add(Move{}) {
		t.Fatal("failure should drop the queue")
	}
}
