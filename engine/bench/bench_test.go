package bench_test

import (
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/bench"
	"ncl4/engine/conformance"
	"ncl4/engine/kernel"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
	os.Exit(m.Run())
}

func TestEachShapeReachesWhatItStresses(t *testing.T) {
	for _, shape := range bench.Shapes {
		for _, n := range bench.Sizes {
			t.Run(fmt.Sprintf("%s/N=%d", shape.Name, n), func(t *testing.T) {
				t.Parallel()
				doc := shape.Build(n)
				if len(doc.Reached) == 0 && doc.Applied == "" {
					t.Fatal("names nothing its Reaction reaches")
				}
				s, err := open(doc)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				reacted := []conformance.Session{s}
				if !doc.Loading {
					forkable, ok := s.(conformance.Forkable)
					if !ok {
						t.Fatalf("%T cannot fork", s)
					}
					forked, err := forkable.Fork()
					if err != nil {
						t.Fatal(err)
					}
					defer forked.Close()
					reacted = append(reacted, forked)
					for _, r := range reacted {
						if _, err := r.Step(0, doc.Reaction); err != nil {
							t.Fatal(err)
						}
					}
				}
				var missed []string
				for i, s := range reacted {
					which := map[int]string{0: "the session", 1: "its fork"}[i]
					if doc.Applied != "" {
						results := s.StepEditResults()
						if len(results) != 1 || results[0]["outcome"] != "applied" || results[0]["elementId"] != doc.Applied {
							missed = append(missed, fmt.Sprintf("%s's edit answered %v, want %s applied", which, results, doc.Applied))
						}
					}
					for node, want := range doc.Reached {
						path, spec, _ := strings.Cut(node, " ")
						if spec == "" {
							spec = "presentation"
						}
						e, err := conformance.ParseEvent(spec)
						if err != nil {
							t.Fatal(err)
						}
						if got := s.State(path, e); got != want {
							missed = append(missed, fmt.Sprintf("%s's %s is %s, want %s", which, node, got, want))
						}
					}
				}
				switch {
				case doc.Pending == "" && len(missed) > 0:
					t.Error(strings.Join(missed, "\n"))
				case doc.Pending != "" && len(missed) == 0:
					t.Errorf("reaches all it names: remove its pending mark on %s in this commit", doc.Pending)
				case doc.Pending != "":
					t.Skipf("pending on %s: %s", doc.Pending, strings.Join(missed, "; "))
				}
			})
		}
	}
}

// Each stop and start of the timer pauses the whole program to read its allocations.
const forksPerBatch = 100

func BenchmarkReaction(b *testing.B) {
	// The drift oracle rebuilds the whole projection after every seal, which would distort the timings.
	kernel.DisableProjectionOracle()
	for _, shape := range bench.Shapes {
		for _, n := range bench.Sizes {
			b.Run(fmt.Sprintf("%s/N=%d", shape.Name, n), func(b *testing.B) {
				doc := shape.Build(n)
				if doc.Loading {
					timeLoading(b, doc)
					return
				}
				timeReaction(b, doc)
			})
		}
	}
}

func timeLoading(b *testing.B, doc bench.Document) {
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s, err := open(doc)
		b.StopTimer()
		if err != nil {
			b.Fatal(err)
		}
		s.Close()
		b.StartTimer()
	}
}

func timeReaction(b *testing.B, doc bench.Document) {
	s, err := open(doc)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	forkable, ok := s.(conformance.Forkable)
	if !ok {
		b.Fatalf("%T cannot fork", s)
	}
	forks := make([]conformance.Session, 0, forksPerBatch)
	b.ReportAllocs()
	b.ResetTimer()
	for timed := 0; timed < b.N; timed += len(forks) {
		b.StopTimer()
		forks = forks[:0]
		for range min(forksPerBatch, b.N-timed) {
			forked, err := forkable.Fork()
			if err != nil {
				b.Fatal(err)
			}
			forks = append(forks, forked)
		}
		b.StartTimer()
		for i, forked := range forks {
			if _, err := forked.Step(0, doc.Reaction); err != nil {
				b.Fatal(err)
			}
			forks[i] = nil
		}
	}
}

func open(doc bench.Document) (conformance.Session, error) {
	s, err := conformance.KernelDriver{Unverified: true}.Open(conformance.Case{Files: doc.Files})
	if err != nil {
		return nil, err
	}
	setup := doc.Setup
	if doc.Loading {
		setup = slices.Concat(setup, []conformance.Input{doc.Reaction})
	}
	for _, in := range setup {
		if _, err := s.Step(0, in); err != nil {
			s.Close()
			return nil, err
		}
	}
	return s, nil
}
