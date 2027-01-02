package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

// `crazyspotify play ...` starts the app with something to play. Once the
// player is ready, after any login, the name is looked up and played, or a
// picker opens. The last session is resumed only if nothing comes of it.

const launchOverlayID = "launch"

type launchState int

const (
	launchDone     launchState = iota // nothing was asked for, or it is settled
	launchWaiting                     // for the player
	launchFinding                     // the lookup is in flight
	launchChoosing                    // the picker is open
	launchStarting                    // sent to the daemon, no answer yet
)

type launchFeature struct {
	noFeature
	req   launch.Request
	state launchState
	name  string         // what was sent, for its error message
	found *launch.Result // a choice that waits for the keyboard to be free
}

type launchFoundMsg struct {
	res launch.Result
	err error
}

func (m *Model) launching() *launchFeature {
	for _, f := range m.features {
		if l, ok := f.(*launchFeature); ok {
			return l
		}
	}
	return &launchFeature{}
}

// playAtStart makes the app start with req; the zero request changes nothing.
func (m *Model) playAtStart(req launch.Request) {
	if !req.IsZero() {
		*m.launching() = launchFeature{req: req, state: launchWaiting}
	}
}

// holdsResume reports whether the last session must wait for the outcome.
func (f *launchFeature) holdsResume() bool { return f.state != launchDone }

// settle ends the request because something plays: what it asked for, or what
// the user started meanwhile, which wins. The last session is dropped, so a
// daemon restart does not bring it back.
func (f *launchFeature) settle(m *Model) {
	if f.state == launchDone {
		return
	}
	if m.overlayOpen(launchOverlayID) {
		m.closeOverlay()
	}
	f.state, f.found = launchDone, nil
	m.session.TakeResume()
}

// event settles the request when music starts some other way, from a phone or
// from a second `crazyspotify play`.
func (f *launchFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Type == models.EventTypePlaying && f.state != launchWaiting {
		f.settle(m)
	}
	return nil
}

// tick opens a picker that was held back, and gives up on one that another
// overlay replaced.
func (f *launchFeature) tick(m *Model) tea.Cmd {
	switch {
	case f.found != nil:
		f.choose(m, *f.found)
	case f.state == launchChoosing && !m.overlayOpen(launchOverlayID):
		return f.giveUp(m, "")
	}
	return nil
}

func (f *launchFeature) ready(m *Model) tea.Cmd {
	if f.state != launchWaiting { // a restarted daemon is ready again
		return nil
	}
	if f.req.URI != "" {
		return f.play(m, f.req.Linked())
	}
	f.state = launchFinding
	m.mediaCenter.SetDisplay(fmt.Sprintf("Finding %s…", f.req.Query))
	cat, req := launch.Catalog{Playlists: m.player.Playlists, Search: m.searcher}, f.req
	return func() tea.Msg {
		res, err := launch.Find(cat, req)
		return launchFoundMsg{res, err}
	}
}

func (m *Model) searcher() (launch.Searcher, error) {
	if m.spotifyClient == nil {
		return nil, fmt.Errorf("not signed in")
	}
	return m.spotifyClient, nil
}

func (f *launchFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case launchFoundMsg:
		if f.state != launchFinding {
			return nil, true
		}
		switch {
		case msg.err != nil:
			logger.Log.Error().Err(msg.err).Msg("looking up what to play failed")
			what := "Couldn't search Spotify"
			if f.req.Kind == launch.Playlist {
				what = "Couldn't look up the playlist"
			}
			return f.giveUp(m, what), true
		case msg.res.Play != nil:
			return f.play(m, *msg.res.Play), true
		case len(msg.res.Choices) == 0:
			return f.giveUp(m, fmt.Sprintf("No %s found for %s", f.req.Kind, f.req.Query)), true
		}
		f.choose(m, msg.res)
		return nil, true
	case overlay.SelectMsg:
		if msg.Overlay != launchOverlayID {
			return nil, false
		}
		if f.state != launchChoosing { // a second enter
			return nil, true
		}
		m.closeOverlay()
		it, _ := msg.Row.Data.(launch.Item)
		return f.play(m, it), true
	case overlay.CloseMsg:
		if msg.Overlay != launchOverlayID || f.state != launchChoosing {
			return nil, false
		}
		return f.giveUp(m, ""), true
	case playTrackOkMsg:
		f.settle(m)
	}
	return nil, false
}

// refused runs when the daemon turns a play request down.
func (f *launchFeature) refused(m *Model) tea.Cmd {
	if f.state != launchStarting {
		return nil
	}
	m.playerReady = true // it is; only this request failed
	m.updatePlayerStatus()
	return f.giveUp(m, "Couldn't play "+f.name)
}

func (f *launchFeature) choose(m *Model, res launch.Result) {
	if m.overlay != nil || m.textInputFocused() { // the user's keys are going there
		f.found = &res
		return
	}
	f.state, f.found = launchChoosing, nil
	m.restoreDisplay()
	rows := make([]overlay.Row, len(res.Choices))
	for i, it := range res.Choices {
		rows[i] = overlay.Row{ID: it.URI, Label: it.String(), Data: it}
	}
	m.openOverlay(overlay.New(overlay.Config{
		ID: launchOverlayID, Title: res.Question, Filter: true,
		Empty: "No match", Hint: "enter play  esc close",
	}, overlay.Section{Rows: rows}))
}

func (f *launchFeature) play(m *Model, it launch.Item) tea.Cmd {
	if f.req.URI == "" && models.IsReplayableContext(it.URI) {
		m.history.SetContextName(it.URI, it.Name)
	}
	f.state = launchDone // so that the request does not settle itself
	cmd := m.handlePlayTrackRequest(common.MediaRequest{Kind: common.PlayTrack, EntityURI: it.URI})
	f.state, f.name = launchStarting, it.Name
	return cmd
}

// giveUp starts the app as it would have been without the request.
func (f *launchFeature) giveUp(m *Model, why string) tea.Cmd {
	f.state, f.found = launchDone, nil
	m.restoreDisplay()
	if why != "" {
		m.holdError(why)
	}
	return m.resumeSession()
}
