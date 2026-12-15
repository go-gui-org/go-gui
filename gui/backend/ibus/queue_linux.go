//go:build linux

package ibus

// The event queue between the D-Bus signal goroutine and the main
// thread, and the preedit cache it shares a lock with. Split out of
// ibus_linux.go, which holds the connection and the input context.

// setPreedit caches the preedit for ShowPreeditText to replay and queues
// it for the caller. The clause range is cached with the text: replaying
// without it would drop the clause highlight on every show. It is used
// for clears (HidePreeditText, a commit), which apply even to an
// abandoned composition.
func (c *Client) setPreedit(text string, cursor, selLen int32) {
	c.mu.Lock()
	queued := c.setPreeditLocked(text, cursor, selLen)
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// enginePreedit is setPreedit for a preedit update the engine sent,
// which is ignored while the composition is abandoned. The check is made
// under the same lock as the write; see abandoned.
func (c *Client) enginePreedit(text string, cursor, selLen int32) {
	c.mu.Lock()
	queued := false
	if !c.abandoned {
		if c.afterPreeditCheck != nil {
			c.afterPreeditCheck()
		}
		queued = c.setPreeditLocked(text, cursor, selLen)
	}
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// setPreeditLocked caches and queues a preedit. Caller holds mu.
func (c *Client) setPreeditLocked(text string, cursor, selLen int32) bool {
	c.preedit = text
	c.preeditCursor = cursor
	c.preeditSelLen = selLen
	return c.pushLocked(Event{
		Kind: KindPreedit, Text: text,
		Cursor: cursor, SelLen: selLen,
	})
}

// push queues an event and wakes the event loop.
func (c *Client) push(e Event) {
	c.mu.Lock()
	queued := c.pushLocked(e)
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// pushLocked queues an event and reports whether it was queued; the
// caller wakes the loop after releasing mu. A latched-off client stops
// queueing, and a stalled loop must not grow the queue without bound, so
// both are defended here rather than at the call sites. Caller holds mu.
func (c *Client) pushLocked(e Event) bool {
	if c.disabled.Load() {
		return false
	}
	if len(c.queue) >= queueLimit {
		// Full. A queued preedit is superseded by any later one, so the
		// oldest preedit is evicted to make room, whatever arrives. An
		// incoming preedit must not be the one dropped: it is the newest
		// state (often the clear after a commit or HidePreeditText), the
		// cache already holds it, and dropping it would leave the caller
		// drawing a composition that no longer exists. A commit is
		// never discarded while a preedit can go instead. If nothing is
		// evictable the new event is dropped: the queue must never grow
		// past the bound.
		for i := range c.queue {
			if c.queue[i].Kind == KindPreedit {
				copy(c.queue[i:], c.queue[i+1:])
				c.queue = c.queue[:len(c.queue)-1]
				break
			}
		}
		if len(c.queue) >= queueLimit {
			return false
		}
	}
	c.queue = append(c.queue, e)
	return true
}

// wakeLoop makes the event loop come round to Drain. Called without mu
// held: wake may block on the X connection.
func (c *Client) wakeLoop() {
	if c.wake != nil {
		c.wake()
	}
}

// Drain appends the queued events to dst and returns it. The queue's
// backing array is reused, so callers should pass a scratch slice back
// each time to keep this allocation-free. Main thread only.
func (c *Client) Drain(dst []Event) []Event {
	if c == nil {
		return dst
	}
	c.mu.Lock()
	dst = append(dst, c.queue...)
	c.queue = c.queue[:0]
	c.mu.Unlock()
	return dst
}
