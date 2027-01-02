package msx

// DebugDrain is a TEMPORARY diagnostic helper for live-validating
// EM_MONITOR by hand (OUTLINE.md, Bloco FREE) - not meant to stay in
// the codebase once that validation is done. External callers cannot
// name the unexported controlEvent type, so this hands its fields out
// as plain strings instead, letting a throwaway test command log
// every raw <reply>/<update>/<log> it sees. Loops until the control
// channel itself errors (typically io.EOF once openMSX exits, or once
// Close is called from another goroutine) - run it in its own
// goroutine and apply whatever timeout the caller needs around it.
func (c *Controller) DebugDrain(onEvent func(kind, result, typ, name, text string)) error {
	for {
		ev, err := c.dec.Next()
		if err != nil {
			return err
		}
		if onEvent != nil {
			onEvent(ev.Kind, ev.Result, ev.Type, ev.Name, ev.Text)
		}
	}
}
