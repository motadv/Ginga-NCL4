package structure_test

import (
	"strings"
	"testing"

	"ncl4/engine/structure"
)

var modules = []structure.Module{{Dir: "engine", Path: "ncl4/engine"}}

func violations(t *testing.T, table structure.Table, pkgs ...structure.Package) []string {
	t.Helper()
	table.Modules = modules
	return structure.Check(pkgs, table)
}

func wantOne(t *testing.T, got []string, fragments ...string) {
	t.Helper()
	if len(got) != 1 {
		t.Fatalf("want one violation containing %q, got %d: %q", fragments, len(got), got)
	}
	for _, f := range fragments {
		if !strings.Contains(got[0], f) {
			t.Errorf("violation %q lacks %q", got[0], f)
		}
	}
}

func TestAnUnlistedRepoImportFailsNamingTheRow(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{
		{Package: "ncl4/engine/kernel", Group: structure.Kernel, May: []string{"ncl4/engine/kernel/boundary"}},
		{Package: "ncl4/engine/wire", Group: structure.Wire},
	}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/kernel", Imports: []string{"ncl4/engine/wire"}})
	wantOne(t, got, "ncl4/engine/kernel imports ncl4/engine/wire", "its row allows only ncl4/engine/kernel/boundary")
}

func TestAnAllowedImportPasses(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{
		{Package: "ncl4/engine/shell/broker", Group: structure.Shell, May: []string{"ncl4/engine/wire", "github.com/eclipse/paho.mqtt.golang"}},
	}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/shell/broker",
		Imports: []string{"ncl4/engine/wire", "github.com/eclipse/paho.mqtt.golang/packets", "encoding/json", "sync"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestARepoPackageIsAllowedExactlyNotByItsParent(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{
		{Package: "ncl4/engine/shell", Group: structure.Shell, May: []string{"ncl4/engine/kernel"}},
	}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/shell", Imports: []string{"ncl4/engine/kernel/internal/links"}})
	wantOne(t, got, "ncl4/engine/shell imports ncl4/engine/kernel/internal/links")
}

func TestAPackageWithNoRowFails(t *testing.T) {
	got := violations(t, structure.Table{}, structure.Package{Path: "ncl4/engine/newpkg"})
	wantOne(t, got, "ncl4/engine/newpkg has no row")
}

var today = structure.Row{Package: "ncl4/engine/engine", Group: structure.Kernel, DeletedBy: "Phase 10"}

func TestAnExceptionAllowsItsEdge(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: "ncl4/engine/wire", Reason: "builds topics itself", RemovedBy: "Phase 7"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine", Imports: []string{"ncl4/engine/wire"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestAnExceptionNeedsAReasonAndAPhase(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: "ncl4/engine/wire"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine", Imports: []string{"ncl4/engine/wire"}})
	wantOne(t, got, "exception ncl4/engine/engine → ncl4/engine/wire", "reason", "phase")
}

func TestAnExceptionNothingNeedsFails(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: "ncl4/engine/wire", Reason: "builds topics itself", RemovedBy: "Phase 7"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine"})
	wantOne(t, got, "exception ncl4/engine/engine → ncl4/engine/wire is no longer needed")
}

func TestKernelAndParserMayNotImportIO(t *testing.T) {
	for _, imp := range []string{"os", "os/signal", "net/url", "io/fs", "sync", "sync/atomic", "log", "log/slog", "runtime/trace"} {
		t.Run(imp, func(t *testing.T) {
			for _, g := range []structure.Group{structure.Kernel, structure.Parser} {
				table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/x", Group: g}}}
				got := violations(t, table, structure.Package{Path: "ncl4/engine/x", Imports: []string{imp}})
				wantOne(t, got, "ncl4/engine/x imports "+imp, string(g)+" purity")
			}
		})
	}
}

func TestPurityAllowsTypesAndPureStandardPackages(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/x", Group: structure.Kernel}}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/x",
		Imports: []string{"time", "io", "strings", "path/filepath"}, TimeSelectors: []string{"time.Duration", "time.Time"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestOnlyARowThatListsTraceMayImportIt(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/kernel", Group: structure.Kernel, May: []string{"runtime/trace"}}}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/kernel", Imports: []string{"runtime/trace"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestShellMayDoIO(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/shell/timer", Group: structure.Shell}}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/shell/timer",
		Imports: []string{"os", "sync", "time"}, TimeSelectors: []string{"time.Now", "time.NewTimer"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestKernelAndParserNeverReadTheClock(t *testing.T) {
	for _, call := range []string{"time.Now", "time.Since", "time.Sleep", "time.NewTimer", "time.After", "time.Tick"} {
		table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/x", Group: structure.Parser}}}
		got := violations(t, table, structure.Package{Path: "ncl4/engine/x", Imports: []string{"time"}, TimeSelectors: []string{call}})
		wantOne(t, got, "ncl4/engine/x calls "+call, "Parser purity")
	}
}

func TestAnExceptionAllowsAClockCall(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: "time.Now", Reason: "stamps reports itself", RemovedBy: "Phase 7"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine", Imports: []string{"time"}, TimeSelectors: []string{"time.Now"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestKernelShellAndParserTestsAreBlackBox(t *testing.T) {
	for _, g := range []structure.Group{structure.Kernel, structure.Shell, structure.Parser} {
		table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/x", Group: g}}}
		got := violations(t, table, structure.Package{Path: "ncl4/engine/x", InPackageTests: true})
		wantOne(t, got, "ncl4/engine/x has test files in package x", "package x_test")
	}
}

func TestOtherGroupsMayTestInPackage(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/wire", Group: structure.Wire}}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/wire", InPackageTests: true})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestAnExceptionAllowsInPackageTests(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: structure.InPackageTests, Reason: "tests reach the Engine's fields", RemovedBy: "Phase 10"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine", InPackageTests: true})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestADataOnlyPackageHoldsNoFunction(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{{Package: "ncl4/engine/kernel/boundary", Group: structure.Kernel, DataOnly: true}}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/kernel/boundary", Funcs: []string{"Advance"}})
	wantOne(t, got, "ncl4/engine/kernel/boundary declares func Advance", "data only")
}

func TestAnExceptionForAThirdPartyModuleCoversItsPackages(t *testing.T) {
	table := structure.Table{
		Rows:       []structure.Row{today},
		Exceptions: []structure.Exception{{Package: "ncl4/engine/engine", Allows: "github.com/yuin/gopher-lua", Reason: "runs Lua itself", RemovedBy: "Phase 7"}},
	}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/engine", Imports: []string{"github.com/yuin/gopher-lua/parse"}})
	if len(got) != 0 {
		t.Fatalf("want none, got %q", got)
	}
}

func TestTestFilesFollowTheRowToo(t *testing.T) {
	table := structure.Table{Rows: []structure.Row{
		{Package: "ncl4/engine/kernel/internal/links", Group: structure.Kernel, May: []string{"ncl4/engine/kernel/view"}},
	}}
	got := violations(t, table, structure.Package{Path: "ncl4/engine/kernel/internal/links",
		TestImports: []string{"ncl4/engine/kernel/internal/links", "ncl4/engine/kernel/view", "os", "testing", "ncl4/engine/shell/broker"}})
	wantOne(t, got, "ncl4/engine/kernel/internal/links tests import ncl4/engine/shell/broker")
}

func TestATestImportExceptionCannotAllowAProductionImport(t *testing.T) {
	const adapter = "ncl4/engine/shell/broker"
	table := structure.Table{Rows: []structure.Row{today}, Exceptions: []structure.Exception{{
		Package: today.Package, Allows: structure.TestImport + adapter, Reason: "builds test fixtures", RemovedBy: "Phase 10",
	}}}
	pkg := structure.Package{Path: today.Package, TestImports: []string{adapter}}
	if got := violations(t, table, pkg); len(got) != 0 {
		t.Fatalf("test-only import failed: %v", got)
	}
	pkg.Imports = []string{adapter}
	wantOne(t, violations(t, table, pkg), today.Package+" imports "+adapter)
}
