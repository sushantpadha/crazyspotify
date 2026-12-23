package app

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/autoadd"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/fullscreen"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// H06: A adds autoplayed songs to the pin once half of each has been heard.
// The rules live in core/autoadd; this file feeds them plays and sends the adds.

type autoAddedMsg struct {
	job autoadd.Job
	res playedrun.Result
}

type autoAddFeature struct {
	noFeature
	picker *playlistFeature
}

func (f *autoAddFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.Matches(msg, m.keys.AutoAdd) || m.player == nil {
		return nil, false
	}
	if m.autoAdd.On() {
		m.stopAutoAdd("Auto-add off")
		return nil, true
	}
	if uri, name := m.mediaCenter.Pinned(); uri != "" {
		return f.start(m, uri, name), true
	}
	return f.picker.open(m, "Auto-add to playlist", func(uri, name string, _ bool) tea.Cmd {
		return tea.Batch(m.mediaCenter.Pin(uri, name), loadPinnedCmd(m, uri), f.start(m, uri, name))
	}), true
}

func (f *autoAddFeature) start(m *Model, uri, name string) tea.Cmd {
	m.autoAdd.Start(uri, name)
	m.mediaCenter.SetAutoAdd(true)
	m.showNotice("Auto-add on: " + name + ". Earlier songs: R in Recent")
	// the song playing now counts, with the time already heard
	f.observe(m)
	return f.send(m)
}

func (f *autoAddFeature) observe(m *Model) {
	if play, ok := m.history.Listened(); ok {
		m.autoAdd.Observe(play)
	}
}

func (f *autoAddFeature) send(m *Model) tea.Cmd {
	job, ok := m.autoAdd.Next()
	if !ok {
		return nil
	}
	p := m.player
	return func() tea.Msg {
		return autoAddedMsg{job, playedrun.Add(p, playlistTimeout, job.URI, job.Songs, true)}
	}
}

func (f *autoAddFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case playerEventMsg:
		// Before history takes the event: it may replace a song that has just
		// crossed half. The event hook sends.
		f.observe(m)
	case autoAddedMsg:
		return f.done(m, msg), true
	}
	return nil, false
}

func (f *autoAddFeature) done(m *Model, msg autoAddedMsg) tea.Cmd {
	if msg.res.Err != nil {
		logger.Log.Warn().Err(msg.res.Err).Msg("auto-add failed")
	}
	if notice := m.autoAdd.Done(msg.job, msg.res); notice != "" {
		show := m.showNotice
		if msg.res.Err != nil {
			show = m.showError
		}
		show(notice)
	}
	m.mediaCenter.SetAutoAdd(m.autoAdd.On())
	var reload tea.Cmd
	if !msg.res.CheckFailed && msg.res.ToAdd > 0 {
		reload = m.reloadPinned(msg.job.URI)
	}
	return tea.Batch(reload, f.send(m))
}

func (f *autoAddFeature) event(m *Model, _ models.PlayerEvent) tea.Cmd { return f.send(m) }

func (f *autoAddFeature) tick(m *Model) tea.Cmd {
	f.observe(m)
	return f.send(m)
}

func (m *Model) stopAutoAdd(notice string) {
	m.autoAdd.Stop()
	m.mediaCenter.SetAutoAdd(false)
	m.showNotice(notice)
}

// checkAutoAddPin turns auto-add off when the pin is no longer its target,
// however that happened, and follows a rename.
func (m *Model) checkAutoAddPin() {
	if !m.autoAdd.On() {
		return
	}
	uri, name := m.mediaCenter.Pinned()
	if target, _ := m.autoAdd.Target(); uri != target {
		m.stopAutoAdd("Auto-add off: pinned playlist changed")
		return
	}
	m.autoAdd.Rename(name)
}

// helpText is the help line. Outside full screen, where the pinned column is
// not there to say it, the short help starts with the auto-add indicator.
func (m *Model) helpText(keys common.AppKeyMap) string {
	text := m.help.View(keys)
	if !m.autoAdd.On() || m.mediaCenter.Full() || m.help.ShowAll {
		return text
	}
	sep := m.help.Styles.ShortSeparator.Inline(true).Render(m.help.ShortSeparator)
	_, name := m.autoAdd.Target()
	muted := lipgloss.NewStyle().Foreground(theme.Current().Muted)
	label := fullscreen.AutoAdd(name, m.width-lipgloss.Width(sep)-lipgloss.Width(text), muted)
	if label == "" {
		return text
	}
	return label + sep + text
}
