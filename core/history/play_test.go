package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const station = "spotify:station:track:x"

func TestAutoplayedPlaysAreMarked(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	run(tr, c, []step{
		ev(meta("s1", station, 200)), ev(playing), wait(31),
		ev(meta("p1", "spotify:playlist:p", 200)), wait(31),
	})
	reloaded, err := New(true, 500, c.now)
	if err != nil {
		t.Fatal(err)
	}
	for _, log := range [][]Entry{tr.Entries(), reloaded.Entries()} {
		if len(log) != 2 || log[0].Auto || !log[1].Auto {
			t.Fatalf("entries = %+v, want only s1 marked", log)
		}
		if log[1].ContextURI != "" || log[1].ContextName != "" {
			t.Fatalf("station entry keeps a context: %+v", log[1])
		}
	}
}

func TestOldHistoryLoads(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", dir)
	old := `{"version":1,"data":{"version":1,"entries":[
		{"uri":"t1","name":"One","artists":["A"],"album":"B","played_at":"2026-12-01T10:00:00.5+01:00"},
		{"uri":"t1","name":"One","artists":["A"],"album":"B","played_at":"2026-12-01T09:00:00Z"}]}}`
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	tr, _ := newTracker(t, true, 500)
	log := tr.Entries()
	if len(log) != 2 || log[0].Auto || log[1].Auto || log[0].Name != "One" {
		t.Fatalf("entries = %+v", log)
	}
	if log[0].Key() == log[1].Key() {
		t.Fatalf("keys collide: %q", log[0].Key())
	}
}

func TestEntriesKeepRepeatsWithStableKeys(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	run(tr, c, []step{ev(meta("t1", "", 200)), ev(playing), wait(31), ev(meta("t1", "", 200)), wait(31)})
	before := tr.Entries()
	if len(before) != 2 || before[0].Key() == before[1].Key() {
		t.Fatalf("entries = %+v, want two plays with different keys", before)
	}

	// A new play shifts indexes but not keys, and so does a restart.
	run(tr, c, []step{ev(meta("t2", "", 200)), wait(31)})
	reloaded, err := New(true, 500, c.now)
	if err != nil {
		t.Fatal(err)
	}
	for _, log := range [][]Entry{tr.Entries(), reloaded.Entries()} {
		if len(log) != 3 || log[1].Key() != before[0].Key() || log[2].Key() != before[1].Key() {
			t.Fatalf("keys changed: %+v", log)
		}
	}
}

func TestKeysDifferWhenTheClockRepeats(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	run(tr, c, []step{ev(meta("t1", "", 200)), ev(playing), wait(31)})
	first := c.t
	run(tr, c, []step{ev(meta("t1", "", 200)), wait(31)})
	// The system clock was set back, onto the first play's timestamp.
	c.t = first.Add(-31 * time.Second)
	run(tr, c, []step{ev(meta("t1", "", 200)), wait(31)})
	seen := map[string]bool{}
	for _, e := range tr.Entries() {
		seen[e.Key()] = true
	}
	if len(seen) != 3 {
		t.Fatalf("%d distinct keys, want 3: %+v", len(seen), tr.Entries())
	}
}

func TestEntriesIsACopy(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	tr, c := newTracker(t, true, 500)
	run(tr, c, []step{ev(meta("t1", "", 200)), ev(playing), wait(31)})
	got := tr.Entries()
	got[0].URI, got[0].Artists[0] = "changed", "changed"
	if e := tr.Entries()[0]; e.URI != "t1" || e.Artists[0] != "artist" {
		t.Fatalf("log was mutated: %+v", e)
	}
}

func TestListened(t *testing.T) {
	for name, enabled := range map[string]bool{"history on": true, "history off": false} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
			tr, c := newTracker(t, enabled, 500)
			if p, ok := tr.Listened(); ok {
				t.Fatalf("nothing loaded, got %+v", p)
			}
			want := func(d time.Duration) Play {
				t.Helper()
				p, ok := tr.Listened()
				if !ok || p.Listened != d {
					t.Fatalf("Listened = %+v, %v, want %v", p, ok, d)
				}
				return p
			}

			run(tr, c, []step{ev(meta("t1", station, 200)), ev(playing), wait(10)})
			c.advance(5 * time.Second) // no Tick: the running interval still counts
			first := want(15 * time.Second)
			want(15 * time.Second) // asking does not flush
			if first.URI != "t1" || first.Name != "name t1" || first.Duration != 200*time.Second ||
				first.ContextURI != station || !first.Auto {
				t.Fatalf("play = %+v", first)
			}

			run(tr, c, []step{ev(paused)})
			c.advance(time.Minute)
			want(15 * time.Second)
			run(tr, c, []step{wait(60), ev(playing), wait(20)})
			if p := want(35 * time.Second); p.Seq != first.Seq {
				t.Fatalf("Seq changed within one play: %d, %d", first.Seq, p.Seq)
			}

			// The same track from the start again is a new play.
			run(tr, c, []step{ev(meta("t1", "spotify:playlist:p", 200))})
			again := want(0)
			if again.Seq == first.Seq || again.Auto {
				t.Fatalf("repeat = %+v, first = %+v", again, first)
			}
		})
	}
}
