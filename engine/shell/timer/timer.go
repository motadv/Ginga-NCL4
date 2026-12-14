package timer

import "time"

type Wakeup struct {
	timer *time.Timer
}

func (w *Wakeup) Until(due time.Time) <-chan time.Time {
	if due.IsZero() {
		w.Stop()
		return nil
	}
	wait := time.Until(due)
	if w.timer == nil {
		w.timer = time.NewTimer(wait)
	} else {
		w.timer.Reset(wait)
	}
	return w.timer.C
}

func (w *Wakeup) Stop() {
	if w.timer != nil {
		w.timer.Stop()
	}
}
