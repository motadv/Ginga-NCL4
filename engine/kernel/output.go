package kernel

import "ncl4/engine/kernel/internal/output"

// DisableProjectionOracle turns off the test-only check that the incremental projection matches a full rebuild, for timing runs.
func DisableProjectionOracle() { output.DisableOracle() }
