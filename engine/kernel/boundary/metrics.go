package boundary

import "ncl4/engine/ncl/diagnostic"

type Metric interface{ metricMessage() }

func (ReactionMetric) metricMessage() {}
func (LoadMetric) metricMessage()     {}

type MetricDiagnostic struct {
	Code     string          `json:"code"`
	Severity string          `json:"severity"`
	Norm     string          `json:"norm"`
	Subject  string          `json:"subject"`
	Source   string          `json:"source"`
	Message  string          `json:"message"`
	Rule     diagnostic.Rule `json:"rule"`
}

type MetricDiagnostics struct {
	Warn  []MetricDiagnostic `json:"warn,omitempty"`
	Debug map[string]int     `json:"debug,omitempty"`
}

const (
	MetricReaction = "reaction"
	MetricLoad     = "load"
)

type ReactionMetric struct {
	App       string `json:"app"`
	Kind      string `json:"kind"`
	Ref       any    `json:"ref"`
	Now       int64  `json:"now"`
	StartedAt int64  `json:"startedAt"`
	SteppedAt int64  `json:"steppedAt"`
	EndedAt   int64  `json:"endedAt"`
	Messages  int    `json:"messages"`
	Work
	Diagnostics *MetricDiagnostics `json:"diagnostics,omitempty"`
}

type LoadMetric struct {
	App         string `json:"app"`
	Kind        string `json:"kind"`
	Ref         string `json:"ref"`
	StartedAt   int64  `json:"startedAt"`
	FetchedAt   int64  `json:"fetchedAt"`
	ParsedAt    int64  `json:"parsedAt"`
	ValidatedAt int64  `json:"validatedAt"`
	BoundAt     int64  `json:"boundAt"`
	EndedAt     int64  `json:"endedAt"`
}
