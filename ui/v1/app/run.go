package app

import (
	"fmt"
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

// H04: + on a run adds its songs to the pin (full screen) or to a playlist
// from the picker. It goes before pinFeature, which would take the + otherwise.

const runAddOverlayID = "runadd"

// addJob is one add of several songs to a playlist.
type addJob struct {
	uri, name string
	songs     []string
	runKeys   []string // the Played rows the songs came from
	created   bool     // the playlist was made for this add
}

type songsAddedMsg struct {
	job addJob
	res playedrun.Result
}

type runFeature struct {
	noFeature
	picker *playlistFeature
	adding bool // one add of a run at a time
}

// addSongsCmd adds job.songs to the playlist job.uri, skipping those it holds
// when check is set.
func addSongsCmd(m *Model, job addJob, check bool) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		return songsAddedMsg{job, playedrun.Add(p, playlistTimeout, job.uri, job.songs, check)}
	}
}

func (f *runFeature) start(m *Model, job addJob, check bool) tea.Cmd {
	if f.adding {
		m.showNotice("Still adding")
		return nil
	}
	f.adding = true
	return addSongsCmd(m, job, check)
}

func (f *runFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	// with the pinned column focused, + is about the row there
	if !key.Matches(msg, m.keys.AddToPlaylist) || !m.mediaCenter.IsOpen() || m.mediaCenter.RightFocused() || !m.mediaCenter.RunActive() {
		return nil, false
	}
	if f.adding || f.picker.creating {
		m.showNotice("Still adding")
		return nil, true
	}
	rows := m.mediaCenter.Run()
	if len(rows) == 0 {
		m.showNotice("No songs selected")
		return nil, true
	}
	job := addJob{
		songs:   playedrun.Order(common.MapSlice(rows, func(e common.Entity) string { return e.ID })),
		runKeys: common.MapSlice(rows, func(e common.Entity) string { return e.Key }),
	}
	if uri, name := m.mediaCenter.Pinned(); uri != "" && m.mediaCenter.Full() {
		job.uri, job.name = uri, name
		return f.start(m, job, true), true
	}
	title := fmt.Sprintf("Add %d songs to playlist", len(job.songs))
	if len(job.songs) == 1 {
		title = "Add 1 song to playlist"
	}
	return f.picker.open(m, title, func(uri, name string, created bool) tea.Cmd {
		job.uri, job.name, job.created = uri, name, created
		return f.start(m, job, !created) // a new playlist holds nothing to check
	}), true
}

func (f *runFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case songsAddedMsg:
		return f.done(m, msg.job, msg.res), true
	case overlay.ConfirmMsg:
		if msg.Overlay != runAddOverlayID {
			return nil, false
		}
		if !m.overlayOpen(runAddOverlayID) { // a second y
			return nil, true
		}
		m.closeOverlay()
		if job, ok := msg.Row.Data.(addJob); ok && msg.Yes {
			return f.start(m, job, false), true
		}
		return nil, true
	}
	return nil, false
}

func (f *runFeature) done(m *Model, job addJob, res playedrun.Result) tea.Cmd {
	f.adding = false
	if res.CheckFailed {
		logger.Log.Warn().Err(res.Err).Msg("checking the playlist failed")
		// the answer can be seconds late: a question must not take over what
		// the user is typing now, or its y would confirm it
		if m.overlay != nil || m.textInputFocused() {
			m.showNotice(fmt.Sprintf("Couldn't check %s, nothing added", job.name))
			return nil
		}
		m.openOverlay(overlay.New(overlay.Config{ID: runAddOverlayID, Title: "Add to " + job.name}))
		m.overlay.Ask(fmt.Sprintf("Couldn't check %s, add anyway?", job.name), overlay.Row{Data: job})
		return nil
	}
	switch {
	case res.Err == nil:
		m.showNotice(res.Notice(job.name))
		// only the run that was added: the user may have changed it meanwhile
		if slices.Equal(job.runKeys, common.MapSlice(m.mediaCenter.Run(), func(e common.Entity) string { return e.Key })) {
			m.mediaCenter.ClearRun()
		}
	case res.Added == 0 && job.created:
		logger.Log.Error().Err(res.Err).Msg("adding to the new playlist failed")
		what := "the songs"
		if len(job.songs) == 1 {
			what = "the song"
		}
		m.showNotice(fmt.Sprintf("Created %s, but couldn't add %s", job.name, what))
	case res.Added == 0:
		m.showActionError("Add to playlist", res.Err)
	default:
		logger.Log.Error().Err(res.Err).Msg("adding songs stopped part way")
		m.showNotice(res.Notice(job.name))
	}
	if res.ToAdd == 0 {
		return nil
	}
	return m.reloadPinned(job.uri)
}

// reloadPinned refreshes the pinned column if uri is the pin.
func (m *Model) reloadPinned(uri string) tea.Cmd {
	if pin, _ := m.mediaCenter.Pinned(); pin == "" || pin != uri {
		return nil
	}
	return loadPinnedCmd(m, uri)
}
