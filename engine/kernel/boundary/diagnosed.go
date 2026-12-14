package boundary

import "ncl4/engine/ncl/diagnostic"

// Diagnosed carries a Diagnostic a module raises for Presentation control to put on the Reaction's Metric.
type Diagnosed struct{ Diagnostic diagnostic.Diagnostic }

func (Diagnosed) kernelRequest() {}
func (Diagnosed) Name() string   { return "diagnosed" }
