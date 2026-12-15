package view

import (
	"ncl4/engine/kernel/boundary"
	"time"
)

type EmptyKernel struct{}

func (EmptyKernel) Playhead(string, time.Time) boundary.ContentPlayhead {
	return boundary.ContentPlayhead{}
}
func (EmptyKernel) StartFrom(string, boundary.ContentFacts) float64 { return 0 }
func (EmptyKernel) Pending(string) (boundary.PendingStart, bool) {
	return boundary.PendingStart{}, false
}
func (EmptyKernel) Awaited(string) (string, bool)         { return "", false }
func (EmptyKernel) PlayerLoads(string) bool               { return false }
func (EmptyKernel) Prepared(string, string) bool          { return false }
func (EmptyKernel) PreparedAnchor(string) (string, bool)  { return "", false }
func (EmptyKernel) Anchor(_ string, anchor string) string { return anchor }
func (EmptyKernel) Assess(string, string) (string, bool)  { return "", false }

func (EmptyKernel) ScriptError(string) string { return "" }

func (EmptyKernel) Screen() (int, int, bool) { return 0, 0, false }
