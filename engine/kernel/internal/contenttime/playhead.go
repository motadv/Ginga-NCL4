package contenttime

import (
	"time"

	"ncl4/engine/kernel/boundary"
)

// playhead is a Presentation instance's content time; its edges are positions on it, so pausing it holds them all.
type playhead struct {
	offset  float64
	base    time.Time
	running bool
	// lead is how far ahead of the playhead the Player shows (main-player-timing).
	lead float64
	// authored is where the author's position stands while the shown one lags it, which classifies anchors.
	authored float64
	// offsetTime is where a seek before presenting places the next start (A.4.2.11).
	offsetTime float64
}

func (p playhead) at(now time.Time) float64 {
	if !p.running {
		return p.offset
	}
	return p.offset + now.Sub(p.base).Seconds()
}

func (p playhead) classifying(now time.Time) float64 { return max(p.at(now), p.authored) }

func (p playhead) start(now time.Time, at float64) playhead {
	p.offset, p.base, p.running = at, now, true
	return p
}

func (p playhead) pause(now time.Time) playhead {
	p.offset, p.running = p.at(now), false
	return p
}

func (p playhead) resume(now time.Time) playhead {
	p.base, p.running = now, true
	return p
}

func (p playhead) seek(now time.Time, to float64) playhead {
	p.offset, p.base = to, now
	return p
}

// due times position from the content shown, not the playhead, so an end fires when the screen reaches it (main-player-timing).
func (p playhead) due(position float64, floor time.Time) time.Time {
	due := p.base.Add(boundary.Seconds(position - p.offset - p.lead).Duration())
	if due.Before(floor) {
		return floor
	}
	return due
}
