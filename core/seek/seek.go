// Package seek folds held-key seeks into at most one request in flight.
package seek

// Coalescer tracks relative seeks. It is not safe for concurrent use; the app
// calls it from Update only.
type Coalescer struct {
	inFlight bool
	pending  int
}

// Add records a seek of delta ms. It returns the delta to send now, or false
// when a request is already in flight and the delta was folded into the next one.
func (c *Coalescer) Add(delta int) (int, bool) {
	if c.inFlight {
		c.pending += delta
		return 0, false
	}
	c.inFlight = true
	return delta, true
}

// Done marks the in-flight request finished. It returns the one follow-up
// seek to send, or false when nothing changed since. After a failure the
// pending delta is dropped: the daemon is not answering.
func (c *Coalescer) Done(failed bool) (int, bool) {
	d := c.pending
	c.pending = 0
	if failed || d == 0 {
		c.inFlight = false
		return 0, false
	}
	return d, true
}
