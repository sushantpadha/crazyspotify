package seek

import "testing"

func TestCoalescer(t *testing.T) {
	var c Coalescer
	if d, ok := c.Add(5); !ok || d != 5 {
		t.Fatalf("first Add = %d, %v", d, ok)
	}
	for range 9 {
		if _, ok := c.Add(5); ok {
			t.Fatal("Add while in flight must not send")
		}
	}
	if d, ok := c.Done(false); !ok || d != 45 {
		t.Fatalf("Done = %d, %v, want 45", d, ok)
	}
	if _, ok := c.Done(false); ok {
		t.Fatal("no further follow-up expected")
	}
	if d, ok := c.Add(1); !ok || d != 1 {
		t.Fatal("idle again after Done")
	}
}

func TestCoalescerCancelsOut(t *testing.T) {
	var c Coalescer
	c.Add(5)
	c.Add(5)
	c.Add(-5)
	if _, ok := c.Done(false); ok {
		t.Fatal("net zero must not send")
	}
}

func TestCoalescerFailureDropsPending(t *testing.T) {
	var c Coalescer
	c.Add(5)
	c.Add(5)
	if _, ok := c.Done(true); ok {
		t.Fatal("no follow-up after a failure")
	}
	if _, ok := c.Add(5); !ok {
		t.Fatal("idle after a failure")
	}
}
