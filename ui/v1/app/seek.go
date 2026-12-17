package app

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/seek"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// Held seek keys fold into one request in flight plus one follow-up with the
// summed delta (core/seek), so a slow daemon never piles up requests.
type seekFeature struct {
	noFeature
	c seek.Coalescer
}

type seekDoneMsg struct {
	err    error
	action string
}

func (m *Model) seekFeature() *seekFeature {
	for _, f := range m.features {
		if s, ok := f.(*seekFeature); ok {
			return s
		}
	}
	return nil
}

// seekCmd seeks by delta ms (relative), or folds it into the request in flight.
func (m *Model) seekCmd(delta int, action string) tea.Cmd {
	f := m.seekFeature()
	if f == nil {
		return m.seekRequest(delta, action)
	}
	send, ok := f.c.Add(delta)
	if !ok {
		return nil
	}
	return m.seekRequest(send, action)
}

func (m *Model) seekRequest(delta int, action string) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		if p == nil {
			return seekDoneMsg{err: fmt.Errorf("player not ready"), action: action}
		}
		return seekDoneMsg{err: p.Seek(context.Background(), delta, true), action: action}
	}
}

func (f *seekFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	done, ok := msg.(seekDoneMsg)
	if !ok {
		return nil, false
	}
	if done.err != nil {
		f.c.Done(true)
		return func() tea.Msg { return transportErrMsg{err: done.err, action: done.action} }, true
	}
	if delta, again := f.c.Done(false); again {
		return m.seekRequest(delta, done.action), true
	}
	return nil, true
}

func seekStep() int { return utils.GetConfig().Librespot.SeekStepMs }
