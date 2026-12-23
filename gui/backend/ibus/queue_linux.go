//go:build linux

package ibus

// The event queue between the D-Bus signal goroutine and the main
// thread, the preedit cache it shares a lock with, and the reader that
// feeds the queue. Split out of ibus_linux.go, which holds the
// connection and the input context.

// setPreedit caches the preedit for ShowPreeditText to replay and queues
// it for the caller. The clause range is cached with the text: replaying
// without it would drop the clause highlight on every show. It is used
// for clears (HidePreeditText, a commit), which apply even to an
// abandoned composition.
func (c *Client) setPreedit(text string, cursor, selLen int32) {
	c.sessionPreedit(nil, text, cursor, selLen)
}

// sessionPreedit is setPreedit for a clear that s's reader sends. It is
// dropped once s is lost: the preedit then belongs to no engine of s's
// (loseSession cleared it, and a newer session may own it now). The
// check is made under mu, in the same critical section as the write,
// and loseSession sets lost under mu too; so a write either lands before
// loseSession's clear or not at all. A nil s skips the check.
func (c *Client) sessionPreedit(s *session, text string, cursor, selLen int32) {
	c.mu.Lock()
	queued := false
	if s == nil || !s.lost.Load() {
		queued = c.setPreeditLocked(text, cursor, selLen)
	}
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// enginePreedit is setPreedit for a preedit update the engine sent,
// which is ignored while the composition is abandoned. The check is made
// under the same lock as the write; see abandoned.
func (c *Client) enginePreedit(text string, cursor, selLen int32) {
	c.sessionEnginePreedit(nil, text, cursor, selLen)
}

// sessionEnginePreedit is enginePreedit for an update s's reader
// received, also dropped once s is lost (see sessionPreedit). A nil s
// skips that check.
func (c *Client) sessionEnginePreedit(s *session, text string, cursor, selLen int32) {
	c.mu.Lock()
	queued := false
	if !c.abandoned && (s == nil || !s.lost.Load()) {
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
// caller wakes the loop after releasing mu. A closed client stops
// queueing, and a stalled loop must not grow the queue without bound, so
// both are defended here rather than at the call sites. Caller holds mu.
func (c *Client) pushLocked(e Event) bool {
	if c.closed.Load() {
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
	// The X11 loop drains after every batch of X events, so a finished
	// redial is adopted here as soon as anything (a pointer move, a
	// repaint) comes round, not only at the next key.
	c.adoptPending()
	c.mu.Lock()
	dst = append(dst, c.queue...)
	c.queue = c.queue[:0]
	c.mu.Unlock()
	return dst
}

// dropPreeditLocked clears a live composition and queues the empty
// preedit that tells the caller to stop drawing it. It reports whether
// that was queued; the caller wakes the loop after releasing mu. Caller
// holds mu.
func (c *Client) dropPreeditLocked() bool {
	if c.preedit == "" {
		return false
	}
	c.preedit, c.preeditCursor, c.preeditSelLen = "", 0, 0
	// The clear supersedes every preedit still queued, so drop them
	// first. That also makes room for it when the queue is full:
	// pushLocked drops an incoming preedit at the limit, and losing this
	// one would leave the dropped composition drawn. Commits stay. Only a
	// queue full of commits alone still drops the clear; the bound holds
	// over that.
	kept := c.queue[:0]
	for _, e := range c.queue {
		if e.Kind != KindPreedit {
			kept = append(kept, e)
		}
	}
	c.queue = kept
	return c.pushLocked(Event{Kind: KindPreedit})
}

// --- signals ---

// readSignals translates s's input-method signals into queued events. It
// exits when the connection closes, which godbus signals by closing the
// channel; that loses the session, and the next FocusIn or press redials.
func (c *Client) readSignals(s *session) {
	defer c.wg.Done()
	for sig := range s.signals {
		// A lost session's engine is gone, and the preedit may already
		// belong to a newer session's engine. Signals still buffered from
		// the old connection must not redraw the dead composition (loss
		// and adopt both cleared it) or wipe the new one, so its preedit
		// state is dropped. Its commits and forwarded keys still go out:
		// they are text and keys the user typed. A session is always lost
		// before a newer one replaces it, so this covers the swap too.
		//
		// The check here is only a fast path. The one that counts is made
		// under mu with each write (sessionPreedit), since lost can be set
		// between this load and the write.
		if s.lost.Load() && preeditSignal(sig.Name) {
			continue
		}
		switch sig.Name {
		case ifaceContext + ".UpdatePreeditText",
			ifaceContext + ".UpdatePreeditTextWithMode":
			debugDumpPreedit(sig.Body)
			p, ok := decodePreedit(sig.Body)
			if !ok {
				continue
			}
			text := p.text
			if !p.visible {
				text = ""
			}
			// The clause is read from the attributes rather than
			// cursorPos: the cursor gives at best the clause start and
			// never its length, and the range is what IBus actually
			// specifies. Fall back to the cursor when no clause is
			// marked, which is what plain unconverted typing sends.
			cursor, selLen := p.cursor, uint32(0)
			if p.selEnd > p.selStart {
				cursor, selLen = p.selStart, p.selEnd-p.selStart
			}
			//nolint:gosec // clamped in gui.imeUpdate
			c.sessionEnginePreedit(s, text, int32(cursor), int32(selLen))

		case ifaceContext + ".ShowPreeditText":
			c.mu.Lock()
			queued := false
			if !c.abandoned && !s.lost.Load() {
				queued = c.pushLocked(Event{
					Kind: KindPreedit, Text: c.preedit,
					Cursor: c.preeditCursor, SelLen: c.preeditSelLen,
				})
			}
			c.mu.Unlock()
			if queued {
				c.wakeLoop()
			}

		case ifaceContext + ".HidePreeditText":
			c.sessionPreedit(s, "", 0, 0)

		case ifaceContext + ".CommitText":
			if len(sig.Body) == 0 {
				continue
			}
			if text, ok := decodeText(sig.Body[0]); ok {
				c.sessionCommit(s, text)
			}

		case fcitxContext + ".CommitString",
			fcitxClassicContext + ".CommitString":
			if len(sig.Body) == 0 {
				continue
			}
			if text, ok := sig.Body[0].(string); ok {
				c.sessionCommit(s, text)
			}

		case fcitxContext + ".UpdateFormattedPreedit",
			fcitxClassicContext + ".UpdateFormattedPreedit":
			// An empty segment list is how fcitx hides the preedit.
			text, cursor, selLen, ok := decodeFcitxPreedit(sig.Body)
			if !ok {
				continue
			}
			c.sessionEnginePreedit(s, text, cursor, selLen)

		case fcitxContext + ".ForwardKey",
			fcitxClassicContext + ".ForwardKey":
			keyval, state, release, ok := decodeFcitxForwardKey(sig.Body)
			if !ok || release {
				continue
			}
			c.push(Event{Kind: KindForwardKey, Keyval: keyval, State: state})

		case ifaceContext + ".ForwardKeyEvent":
			keyval, keycode, state, ok := decodeForwardKey(sig.Body)
			if !ok || state&releaseMask != 0 {
				continue
			}
			c.push(Event{
				Kind:   KindForwardKey,
				Keyval: keyval, Keycode: keycode, State: state,
			})
		}
	}
	c.loseSession(s)
}

// sessionCommit queues text s's engine committed. The preedit is consumed by
// the commit; clear it first so the caller never renders both. Not for a lost
// session: the preedit then belongs to no engine of this commit, which
// sessionPreedit checks under mu.
func (c *Client) sessionCommit(s *session, text string) {
	if text == "" {
		return
	}
	c.sessionPreedit(s, "", 0, 0)
	c.push(Event{Kind: KindCommit, Text: text})
}

// preeditSignal reports whether name is a signal that only changes the
// preedit state, which a lost session's reader drops.
func preeditSignal(name string) bool {
	switch name {
	case ifaceContext + ".UpdatePreeditText",
		ifaceContext + ".UpdatePreeditTextWithMode",
		ifaceContext + ".ShowPreeditText",
		ifaceContext + ".HidePreeditText",
		fcitxContext + ".UpdateFormattedPreedit",
		fcitxClassicContext + ".UpdateFormattedPreedit":
		return true
	}
	return false
}
