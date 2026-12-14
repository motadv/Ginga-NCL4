package shell_test

import (
	"os"
	"slices"
	"testing"
	"time"
)

const delayStep = 10 * time.Millisecond

const restartAfterDelay = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
  <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
  <causalConnector id="onEndStartDelayed"><simpleCondition role="onEnd"/><simpleAction role="start" delay="0.01s"/></causalConnector>
</connectorBase></head><body>
  <port id="pTick" component="tick"/>
  <media id="tick" src="tick.png"/>
  <link xconnector="onBeginStop"><bind role="onBegin" component="tick"/><bind role="stop" component="tick"/></link>
  <link xconnector="onEndStartDelayed"><bind role="onEnd" component="tick"/><bind role="start" component="tick"/></link>
</body></ncl>`

// A.3.9 p.133 times a delay from its trigger; each timer's "now" is its due time, so a chain of delays stays on the norm's time.
func TestAChainOfDelaysNeverDrifts(t *testing.T) {
	run, err := time.ParseDuration(os.Getenv("NCL_DRIFT_RUN"))
	if err != nil || run < delayStep {
		t.Skip("long-run drift check: set NCL_DRIFT_RUN to how long to run it, such as 10m")
	}
	delays := int(run / delayStep)
	_, b := started(t, restartAfterDelay, true)
	// Reading the log only once the run is over keeps the check from loading the loop it measures.
	time.Sleep(run)
	runMetric := waitForMetrics(t, b, 1, func(m reactionMetric) bool { return m.Ref == "doc" }, 10*time.Second)[0]
	timers := waitForMetrics(t, b, delays, isTimerMetric, 10*time.Second)

	step := delayStep.Milliseconds()
	lateness := make([]int64, delays)
	for k, m := range timers[:delays] {
		if due := runMetric.Now + int64(k+1)*step; m.Now != due {
			t.Fatalf("delay %d came due at %d ms, %d ms off the norm's time", k+1, m.Now, m.Now-due)
		}
		if m.StartedAt < m.Now {
			t.Fatalf("delay %d ran at %d ms, %d ms before it came due", k+1, m.StartedAt, m.Now-m.StartedAt)
		}
		lateness[k] = m.StartedAt - m.Now
	}
	tenth := max(delays/10, 1)
	first, last := mean(lateness[:tenth]), mean(lateness[delays-tenth:])
	sorted := slices.Sorted(slices.Values(lateness))
	t.Logf("%d delays of %v over %v: lateness p50 %d ms, p99 %d ms, max %d ms; mean %.2f ms in the first tenth, %.2f ms in the last",
		delays, delayStep, run, sorted[delays/2], sorted[delays*99/100], sorted[delays-1], first, last)
}

func isTimerMetric(m reactionMetric) bool {
	_, timer := m.Ref.(map[string]any)
	return timer
}

func waitForMetrics(t *testing.T, b *broker, atLeast int, match func(reactionMetric) bool, within time.Duration) []reactionMetric {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		var found []reactionMetric
		for _, s := range b.log() {
			if m, ok := metricOf(s); ok && match(m) {
				found = append(found, m)
			}
		}
		if len(found) >= atLeast {
			return found
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d matching Metrics after %v, want %d", len(found), within, atLeast)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func mean(values []int64) float64 {
	var sum int64
	for _, v := range values {
		sum += v
	}
	return float64(sum) / float64(len(values))
}
