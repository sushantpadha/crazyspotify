// Package runselect is the selection of a run of rows: m starts it, the cursor
// extends it, m fixes it, and single rows can be dropped. It works on row keys
// only, so rows that move in the list stay selected.
package runselect

import "slices"

// Selection is the zero value while there is no run.
type Selection struct {
	anchor, end string
	members     []string // the rows from anchor to end, in list order
	dropped     map[string]bool
	live        bool // the end follows the cursor
}

func (s *Selection) Active() bool { return len(s.members) > 0 }
func (s *Selection) Live() bool   { return s.Active() && s.live }

// Has reports whether the row is inside the run, dropped or not.
func (s *Selection) Has(key string) bool     { return slices.Contains(s.members, key) }
func (s *Selection) Dropped(key string) bool { return s.dropped[key] }

// Count is the number of rows in the run that were not dropped.
func (s *Selection) Count() int { return len(s.members) - len(s.dropped) }

func (s *Selection) Clear() { *s = Selection{} }

// Press is the m key with the cursor on cursor: a live run is fixed there,
// otherwise a new run starts. keys are the rows of the list, in order.
func (s *Selection) Press(keys []string, cursor string) {
	if s.Live() {
		s.Update(keys, cursor)
		s.live = false
		return
	}
	if !slices.Contains(keys, cursor) {
		return
	}
	*s = Selection{anchor: cursor, end: cursor, members: []string{cursor}, live: true}
}

// Update is called after the cursor moved or the rows changed. Rows that are
// gone leave the run; a run with nothing left is cleared.
func (s *Selection) Update(keys []string, cursor string) {
	if !s.Active() {
		return
	}
	left := slices.DeleteFunc(slices.Clone(s.members), func(k string) bool { return !slices.Contains(keys, k) })
	if len(left) == 0 {
		s.Clear()
		return
	}
	// An end that is gone moves to the nearest row of the run that is left.
	for _, p := range []*string{&s.anchor, &s.end} {
		if !slices.Contains(keys, *p) {
			if *p == s.members[0] {
				*p = left[0]
			} else {
				*p = left[len(left)-1]
			}
		}
	}
	if s.live && slices.Contains(keys, cursor) {
		s.end = cursor
	}
	from, to := slices.Index(keys, s.anchor), slices.Index(keys, s.end)
	s.members = slices.Clone(keys[min(from, to) : max(from, to)+1])
	for k := range s.dropped {
		if !s.Has(k) {
			delete(s.dropped, k)
		}
	}
}

// Toggle drops a row of the run, or puts it back. Rows outside are left alone.
func (s *Selection) Toggle(key string) {
	switch {
	case !s.Has(key):
	case s.dropped[key]:
		delete(s.dropped, key)
	default:
		if s.dropped == nil {
			s.dropped = map[string]bool{}
		}
		s.dropped[key] = true
	}
}
