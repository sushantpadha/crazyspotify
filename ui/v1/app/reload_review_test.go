package app

import (
	tea "charm.land/bubbletea/v2"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

// lostDaemon makes /status say the daemon has no session, as after a restart.
func lostDaemon(h *harness) {
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
}

func playRequests(h *harness) (n int) {
	for _, r := range playerRequests(h.daemon.Requests()) {
		if strings.HasPrefix(r, "/player/play ") {
			n++
		}
	}
	return n
}

func wantNoPlayerRequests(t *testing.T, h *harness) {
	t.Helper()
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("sent %v", got)
	}
}

var (
	inactiveEvent = models.PlayerEvent{Type: models.EventTypeInactive}
	activeEvent   = models.PlayerEvent{Type: models.EventTypeActive}
)

// Finding 1a: playback moved to another Spotify device.
func TestPlaybackOnAnotherDeviceIsNotReloaded(t *testing.T) {
	for name, restart := range map[string]func(*harness){
		"reconnect": func(h *harness) { h.reconnect() },
		"crash screen": func(h *harness) {
			h.Send(crashMsg())
			h.Key("r")
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := reloadHarness(t)
			h.Emit(inactiveEvent)
			if h.m.playing {
				t.Fatal("still counting while the phone plays")
			}
			lostDaemon(h)
			restart(h)
			wantNoPlayerRequests(t, h)
			h.Key("p")
			if h.m.playing {
				t.Fatal("p started the timer with nothing here")
			}
			wantNotice(t, h, queueNothingPlaying)
		})
	}
}

// A play here brings the app back: the next restart reloads again, and so
// does one after Spotify moved playback back (active).
func TestPlayingHereAgainReloadsAfterRestart(t *testing.T) {
	for name, back := range map[string]func(*harness){
		"play request": func(h *harness) {
			playRequest(h)()
			h.Emit(metaAt("spotify:track:two", 0))
		},
		"transfer": func(h *harness) {
			h.Emit(activeEvent)
			h.Emit(metaAt("spotify:track:two", 0))
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := reloadHarness(t)
			h.Emit(inactiveEvent)
			back(h)
			lostDaemon(h)
			h.reconnect()
			assertRequests(t, "reload", playerRequests(h.daemon.Requests()), []string{
				`/player/play {"uri":"spotify:track:two","skip_to_uri":"","paused":true}`,
			})
		})
	}
}

// Finding 1b: the user's pick is still loading, so /status has no track.
func TestPendingPickIsNotReplacedByReload(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	playRequest(h)()
	h.daemon.Reset()
	h.reconnect()
	wantNoPlayerRequests(t, h)
	h.Key("p") // the pick is on its way: no notice either
	if got := h.m.mediaCenter.Notice(); got == queueNothingPlaying {
		t.Fatal("p said nothing is playing while a pick loads")
	}
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:bad", 0))
	wantNoPlayerRequests(t, h)
}

// A failed pick no longer holds the reload back.
func TestFailedPickDoesNotBlockReload(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.SetStatus("/player/play", http.StatusInternalServerError)
	playRequest(h)()
	h.daemon.ClearStatus("/player/play")
	lostDaemon(h)
	h.reconnect()
	if n := playRequests(h); n != 1 {
		t.Fatalf("%d loads, want the reload", n)
	}
}

// Finding 2: the song loaded by the reload must not land over the user's pick.
func TestUserPlayCancelsReloadInFlight(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	h.reconnect() // the reload is sent, its metadata is not in
	if h.m.reload.job == nil {
		t.Fatal("no reload in flight")
	}
	playRequest(h)()
	if h.m.reload.job != nil {
		t.Fatal("the reload stays in flight after the user's play request")
	}
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:one", 0)) // the reload lands anyway
	assertRequests(t, "after the reload landed", playerRequests(h.daemon.Requests()), nil)
}

func TestQueueSkipCancelsPendingReloadSeek(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c1", "Context One", "context")})
	lostDaemon(h)
	h.reconnect()
	h.Key("Q")
	h.Key("enter")
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:one", 0))
	for _, r := range playerRequests(h.daemon.Requests()) {
		if strings.HasPrefix(r, "/player/seek") {
			t.Fatalf("seek sent over the skipped-to song: %s", r)
		}
	}
}

// Finding 3: the socket was down while the reloaded track loaded, so its
// metadata event is lost. /status names the track at 0:00.
func TestReloadFinishesFromStatusWhenMetadataIsLost(t *testing.T) {
	for name, lose := range map[string]func(*harness){
		"crash screen": func(h *harness) {
			h.Send(crashMsg())
			h.Key("r")
		},
		"reconnect": func(h *harness) {
			lostDaemon(h)
			h.reconnect()
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := reloadHarness(t)
			h.Key("s") // shuffle is restored as well
			lose(h)
			assertRequests(t, "reload", playerRequests(h.daemon.Requests())[len(playerRequests(h.daemon.Requests()))-1:], []string{reloadPlay})
			h.daemon.ClearStatus("/status")
			h.daemon.SetPlayerStatus(models.Status{Paused: true, Track: &models.StatusTrack{
				URI: "spotify:track:one", Name: "Test Song", Position: 0, Duration: 200000,
			}})
			h.daemon.Reset()
			h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeReconnected}})
			assertRequests(t, "after the status", playerRequests(h.daemon.Requests()), []string{
				`/player/seek {"position":20000,"relative":false}`,
				`/player/shuffle_context {"shuffle_context":true}`,
			})
			if h.m.reload.job != nil {
				t.Fatal("the reload is still in flight")
			}
			if got := h.m.playbackErrors().resuming; got != "" {
				t.Fatalf("resuming = %q", got)
			}
			// a later play of the same song is not a resume
			h.daemon.Reset()
			h.Emit(metaAt("spotify:track:one", 0))
			wantNoPlayerRequests(t, h)
		})
	}
}

func TestStartupResumeFinishesFromStatusWhenMetadataIsLost(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	h := newHarnessIn(t, dir, 120, 40)
	ctx := resumePlaylist
	h.daemon.SetPlayerStatus(models.Status{Paused: true, ContextURI: &ctx, Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "First Song", Position: 0, Duration: 200000,
	}})
	h.daemon.Reset()
	h.reconnect() // the metadata event of the load was lost in the gap
	assertRequests(t, "after the status", playerRequests(h.daemon.Requests()), []string{
		`/player/seek {"position":20000,"relative":false}`,
		`/player/shuffle_context {"shuffle_context":true}`,
	})
}

// A status that names another song drops the pending seek.
func TestStatusWithAnotherSongDropsPendingSeek(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	h.reconnect()
	h.daemon.ClearStatus("/status")
	h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{
		URI: "spotify:track:two", Name: "Other", Position: 1000, Duration: 100000,
	}})
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeReconnected}})
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:one", 0))
	wantNoPlayerRequests(t, h)
}

// Finding 4: the session is lost and the daemon rebuilds it in the same
// process: the socket stays up and nothing else tells the app.
func TestSessionLostReloadsTheTrack(t *testing.T) {
	h, c := reloadHarness(t)
	h.daemon.Reset()
	h.daemon.SetStatus("/", http.StatusServiceUnavailable) // the old session goes away
	time.AfterFunc(300*time.Millisecond, func() { h.daemon.ClearStatus("/") })
	h.Emit(playbackError("session", "network", "lost the session"))
	h.wantPosition(20000)
	if h.m.playing {
		t.Fatal("still counting after the session was lost")
	}
	wantReloaded(t, h)
	wantPlayContinues(t, h, c)
}

// The old session may still answer as ready right after the error: no load
// goes to it. With the socket dropping next, one reload follows the restart.
func TestSessionLostWithSocketDropReloadsOnce(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.Reset()
	_, cmd := h.m.Update(playerEventMsg{event: playbackError("session", "network", "lost the session")})
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeDisconnected}})
	h.run(cmd)
	if n := playRequests(h); n != 0 {
		t.Fatalf("%d load(s) went to the old session", n)
	}
	lostDaemon(h)
	h.reconnect()
	if n := playRequests(h); n != 1 {
		t.Fatalf("%d loads, want 1", n)
	}
}

// Finding 6: the daemon restarts while the startup resume is still loading.
func TestRestartDuringStartupResumeLoadsTheSnapshotAgain(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	h := newHarnessIn(t, dir, 120, 40)
	const play = `/player/play {"uri":"spotify:playlist:pl1","skip_to_uri":"spotify:track:one","paused":true}`
	assertRequests(t, "startup", playerRequests(h.startup), []string{play})
	lostDaemon(h)
	h.reconnect()
	assertRequests(t, "after the restart", playerRequests(h.daemon.Requests()), []string{play})
	h.daemon.Reset()
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	assertRequests(t, "after the load", playerRequests(h.daemon.Requests()), []string{
		`/player/seek {"position":20000,"relative":false}`,
		`/player/shuffle_context {"shuffle_context":true}`,
	})
}

// Finding 7: output and repeat are the app's, the restarted daemon forgot them.
func restoredHarness(t *testing.T) *harness {
	t.Helper()
	h, _ := reloadHarness(t)
	stubOutputs(h, "sink.a")
	for _, f := range h.m.features {
		if o, ok := f.(*outputFeature); ok {
			o.current, o.loaded = "sink.a", true
		}
	}
	h.Emit(models.PlayerEvent{Type: models.EventTypeRepeatContext, Repeat: &models.RepeatEventData{Value: true}})
	return h
}

const (
	restoreOutput = `/player/output {"device":"sink.a"}`
	restoreRepeat = `/player/repeat_context {"repeat_context":true}`
)

func TestRestartReappliesOutputAndRepeatBeforeTheReload(t *testing.T) {
	h := restoredHarness(t)
	lostDaemon(h)
	h.reconnect()
	got := playerRequests(h.daemon.Requests())
	if len(got) != 3 || got[2] != reloadPlay || !(got[0] == restoreOutput && got[1] == restoreRepeat || got[0] == restoreRepeat && got[1] == restoreOutput) {
		t.Fatalf("requests = %v, want output and repeat, then the load", got)
	}
}

func TestRestartReappliesSettingsWithResumeOff(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Session.Resume = false
	t.Cleanup(utils.SetConfig(cfg))
	h := restoredHarness(t)
	lostDaemon(h)
	h.reconnect()
	got := playerRequests(h.daemon.Requests())
	if len(got) != 2 {
		t.Fatalf("requests = %v, want output and repeat", got)
	}
	if h.m.reload.job != nil {
		t.Fatal("a reload with nothing to load stays in flight")
	}
	h.Key("p") // nothing to play, nothing on its way
	wantNotice(t, h, queueNothingPlaying)
}

func TestCrashScreenRestartReappliesRepeat(t *testing.T) {
	h := restoredHarness(t)
	h.daemon.Reset()
	h.Send(crashMsg())
	h.Key("r")
	got := playerRequests(h.daemon.Requests())
	if len(got) < 2 || got[len(got)-1] != reloadPlay || !strings.Contains(strings.Join(got, "\n"), restoreRepeat) {
		t.Fatalf("requests = %v, want the repeat mode before the load", got)
	}
	if h.m.repeatMode() != 1 {
		t.Fatalf("repeat mode %d after the restart", h.m.repeatMode())
	}
}

func TestSocketGapReappliesNothing(t *testing.T) {
	h := restoredHarness(t)
	h.daemon.SetPlayerStatus(models.Status{RepeatContext: true, Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "Test Song", Position: 20000, Duration: 200000,
	}})
	h.daemon.Reset()
	h.reconnect()
	wantNoPlayerRequests(t, h)
}

// Finding 8: p with nothing loaded and nothing on its way.
func TestPlayPauseSaysSoWhenTheReloadFailed(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	h.daemon.SetStatus("/player/play", http.StatusInternalServerError)
	h.reconnect()
	h.daemon.ClearStatus("/player/play")
	h.Key("p")
	if h.m.playing {
		t.Fatal("p started the timer")
	}
	wantNotice(t, h, queueNothingPlaying)
}

func TestPlayPauseStaysSilentWhileTheReloadIsOnItsWay(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	h.reconnect()
	h.Key("p")
	if got := h.m.mediaCenter.Notice(); got == queueNothingPlaying {
		t.Fatal("p said nothing is playing while the reload loads")
	}
}

// Finding 9: an error that came before the play answer keeps the status.
// The answer's status message is the cmd that clears it later.
func TestPlayAnswerAfterErrorSetsNoPlayingStatus(t *testing.T) {
	statusCmd := func(fail bool) tea.Cmd {
		h := newHarness(t, 120, 40)
		h.m.handlePlayTrackRequest(common.MediaRequest{Kind: common.PlayTrack, PanelKind: common.Playlists, EntityURI: "spotify:track:bad"})
		if fail {
			h.Emit(playbackError("load", "restricted", ""))
		}
		cmd, _ := h.m.handleSystemMessages(playTrackOkMsg{panelKind: common.Playlists})
		return cmd
	}
	if statusCmd(false) == nil {
		t.Fatal("control: no Playing status")
	}
	if statusCmd(true) != nil {
		t.Fatal("status says Playing for a song that failed")
	}
}
