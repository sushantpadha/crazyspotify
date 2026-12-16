// Package lyrics is the lyrics pane: it fetches lyrics for the current track
// in the background and renders them around the playback position.
package lyrics

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"

	"github.com/sushantpadha/crazyspotify/core/logger"
	core "github.com/sushantpadha/crazyspotify/core/lyrics"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const (
	fetchTimeout = 10 * time.Second
	minRows      = 3 // below this the pane is hidden
)

type status int

const (
	idle    status = iota // no track yet
	loading               // request in flight
	ready                 // result in hand (may be "no lyrics")
	failed                // network error; retried on the next metadata event
)

// LoadedMsg carries a fetch result back to Update.
type LoadedMsg struct {
	uri string
	res core.Result
	err error
}

type Model struct {
	provider core.Provider
	q        core.Query // current track
	state    status
	res      core.Result
	scroll   int // first plain line shown
	rows     int // body rows of the last View
	width    int // width of the last View
}

// New builds the pane; lyrics.enabled in the config switches it on and off live.
// p is the lyrics source.
func New(p core.Provider) *Model { return &Model{provider: p} }

// On reports whether lyrics.enabled is set.
func (m *Model) On() bool { return utils.GetConfig().Lyrics.Enabled }

// Refresh fetches for the current track after lyrics.enabled changed.
func (m *Model) Refresh() tea.Cmd { return m.fetch() }

// OnMetadata records the current track and fetches its lyrics when the pane is on.
func (m *Model) OnMetadata(q core.Query) tea.Cmd {
	if q.URI != m.q.URI {
		m.q, m.state, m.res, m.scroll = q, idle, core.Result{}, 0
	}
	return m.fetch()
}

func (m *Model) fetch() tea.Cmd {
	if !m.On() || m.q.URI == "" || (m.state != idle && m.state != failed) {
		return nil
	}
	m.state = loading
	q, p := m.q, m.provider
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		res, err := core.Lookup(ctx, p, q)
		return LoadedMsg{uri: q.URI, res: res, err: err}
	}
}

// Update consumes LoadedMsg. Results for a track that is no longer current are dropped.
func (m *Model) Update(msg tea.Msg) bool {
	lm, ok := msg.(LoadedMsg)
	if !ok {
		return false
	}
	if lm.uri != m.q.URI || m.state != loading {
		return true
	}
	if lm.err != nil {
		logger.Log.Warn().Err(lm.err).Msg("lyrics fetch failed")
		m.state = failed
		return true
	}
	m.load(m.q, lm.res)
	return true
}

func (m *Model) load(q core.Query, res core.Result) {
	m.q, m.res, m.state, m.scroll = q, res, ready, 0
}

// Width is the pane width: the full terminal width for lyrics.layout wide,
// otherwise the media center width.
func (m *Model) Width(termW, mediaW int) int {
	if utils.GetConfig().Lyrics.Layout == utils.LyricsWide {
		return termW
	}
	return min(termW, mediaW)
}

func wrapping() bool { return utils.GetConfig().Lyrics.Layout == utils.LyricsWrap }

func maxLines() int { return utils.GetConfig().Lyrics.MaxLines }

// lineRows turns one lyric line into display rows: word-wrapped in wrap
// mode, otherwise a single truncated row.
func lineRows(text string, width int) []string {
	if !wrapping() {
		return []string{textutil.Truncate(text, width)}
	}
	if text == "" {
		return []string{""}
	}
	return strings.Split(ansi.Wrap(text, width, ""), "\n")
}

// plainShown counts the lines drawn from line s: as many as fit in rows,
// capped by lyrics.max_lines, and at least one.
func (m *Model) plainShown(s int) int {
	limit := len(m.res.Lines) - s
	if c := maxLines(); c > 0 {
		limit = min(limit, c)
	}
	used, k := 0, 0
	for k < limit {
		need := len(lineRows(m.res.Lines[s+k].Text, m.width))
		if k > 0 && wrapping() {
			need++ // blank separator
		}
		if used+need > m.rows && k > 0 {
			break
		}
		used += need
		k++
	}
	return k
}

// maxScroll is the first line from which every remaining line is shown.
func (m *Model) maxScroll() int {
	for s := 0; s < len(m.res.Lines); s++ {
		if s+m.plainShown(s) >= len(m.res.Lines) {
			return s
		}
	}
	return 0
}

// Scroll moves plain lyrics by half a page (dir -1 up, 1 down). It reports
// whether it handled the key: synced lyrics follow playback and don't scroll.
func (m *Model) Scroll(dir int) bool {
	if !m.On() || m.state != ready || !m.res.Found || m.res.Synced || m.rows == 0 {
		return false
	}
	step := max(1, m.plainShown(m.scroll)/2)
	m.scroll = max(0, min(m.scroll+dir*step, m.maxScroll()))
	return true
}

var current = lipgloss.NewStyle().Bold(true)

func dim() lipgloss.Style { return lipgloss.NewStyle().Foreground(theme.Current().Muted) }

// View renders the pane into height rows, width cells wide: a blank spacer row
// and the lyrics below it. It is empty when off, without a result, or when
// fewer than 3 rows are free.
func (m *Model) View(width, height, posMs int) string {
	m.rows = 0
	if !m.On() || height < minRows || width <= 0 || (m.state != ready && m.state != failed) {
		return ""
	}
	rows := height - 1
	m.rows, m.width = rows, width
	out := make([]string, rows)
	switch {
	case m.state == failed || !m.res.Found:
		out[rows/2] = dim().Render("no lyrics")
	case m.res.Synced:
		m.syncedRows(out, width, posMs)
	default:
		m.plainRows(out, width)
	}
	for i, l := range out {
		out[i] = lipgloss.PlaceHorizontal(width, lipgloss.Center, l)
	}
	return strings.Repeat(" ", width) + "\n" + strings.Join(out, "\n")
}

// syncedRows fills out with the lines around the current one, which sits in
// the middle: row by row for truncate and wide, line blocks for wrap.
func (m *Model) syncedRows(out []string, width, posMs int) {
	lines := m.res.Lines
	cur := core.Current(lines, posMs)
	lo, hi := 0, len(lines)
	if n := maxLines(); n > 0 {
		lo, hi = cur-n/2, cur-n/2+n
	}
	lo, hi = max(lo, 0), min(hi, len(lines))
	var all []string // rows of the visible lines, blank rows between in wrap mode
	s, e := -1, -1   // row range of the current line
	for idx := lo; idx < hi; idx++ {
		if idx > lo && wrapping() {
			all = append(all, "")
		}
		style := dim()
		if idx == cur {
			style, s = current, len(all)
		}
		for _, r := range lineRows(lines[idx].Text, width) {
			all = append(all, style.Render(r))
		}
		if idx == cur {
			e = len(all)
		}
	}
	start := -len(out)/2 - 1 // before the first line: the first line sits just below the middle
	if s >= 0 {
		start = s + (e-s)/2 - len(out)/2
	}
	for i := range out {
		if r := start + i; r >= 0 && r < len(all) {
			out[i] = all[r]
		}
	}
}

// plainRows fills out with the unsynced lines from the scroll position.
func (m *Model) plainRows(out []string, width int) {
	i := 0
	for k, n := 0, m.plainShown(m.scroll); k < n && i < len(out); k++ {
		if k > 0 && wrapping() {
			i++
		}
		for _, r := range lineRows(m.res.Lines[m.scroll+k].Text, width) {
			if i < len(out) {
				out[i] = dim().Render(r)
			}
			i++
		}
	}
}
