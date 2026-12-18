package structure

var Rules = Table{
	Modules: []Module{
		{Dir: "engine", Path: "ncl4/engine"},
		{Dir: "platform/launcher", Path: "ncl4/launcher"},
	},
	Rows: targetRows(),
}

const (
	kernelPkg  = "ncl4/engine/kernel"
	boundary   = "ncl4/engine/kernel/boundary"
	view       = "ncl4/engine/kernel/view"
	document   = "ncl4/engine/ncl/document"
	propRule   = "ncl4/engine/ncl/propertyrule"
	diagPkg    = "ncl4/engine/ncl/diagnostic"
	parserPkg  = "ncl4/engine/ncl/parser"
	syntax     = "ncl4/engine/ncl/parser/syntax"
	grammar    = "ncl4/engine/ncl/parser/grammar"
	treeRule   = "ncl4/engine/ncl/parser/treerule"
	bind       = "ncl4/engine/ncl/parser/bind"
	boundRule  = "ncl4/engine/ncl/parser/boundrule"
	shellPkg   = "ncl4/engine/shell"
	wirePkg    = "ncl4/engine/wire"
	configPkg  = "ncl4/engine/config"
	configEnv  = "ncl4/engine/config/env"
	conformPkg = "ncl4/engine/conformance"

	mqtt = "github.com/eclipse/paho.mqtt.golang"
	lua  = "github.com/yuin/gopher-lua"
	yaml = "github.com/goccy/go-yaml"
	// The tv30 lifecycle of cmd/ncl-engine reads the running application of the TV 3.0 testbed.
	redis = "github.com/redis/go-redis/v9"
)

var kernelModules = []string{
	"presentation", "links", "contenttime", "preparation", "displayhold", "interaction", "editing",
	"nclua", "settings", "output", "nesteddocuments", "remotedevices", "contextmanager", "gradualattributions",
}

var shellParts = []struct {
	name string
	may  []string
}{
	{"inbox", []string{boundary}},
	{"broker", []string{boundary, wirePkg, mqtt}},
	{"timer", []string{boundary}},
	{"nclua", []string{boundary, lua}},
	{"bundle", []string{boundary, parserPkg, document, diagPkg}},
	{"metrics", []string{boundary, diagPkg}},
	{"edit", []string{boundary, parserPkg, diagPkg}},
	{"rdm", []string{boundary}},
	{"sensoryeffect", []string{boundary}},
	{"persistentmedia", []string{boundary}},
}

const bundlePkg = shellPkg + "/bundle"

func targetRows() []Row {
	composer := Row{Package: kernelPkg, Group: Kernel, May: []string{boundary, view, traceImport}}
	var rows []Row
	for _, m := range kernelModules {
		pkg := kernelPkg + "/internal/" + m
		composer.May = append(composer.May, pkg)
		may := []string{boundary, view, document, diagPkg}
		if m == "editing" {
			may = append(may, parserPkg)
		}
		// #715 A10 assigns wire property conversion to Output, beside runtime property rules.
		if m == "presentation" || m == "output" {
			may = append(may, propRule)
		}
		rows = append(rows, Row{Package: pkg, Group: Kernel, May: may})
	}
	rows = append([]Row{composer,
		{Package: boundary, Group: Kernel, May: []string{document, diagPkg}, DataOnly: true},
		// view.Kernel carries Content time's playheads and facts, Display hold's Pending start and
		// Preparation's anchors as plain values, so its row allows boundary for those value types.
		// InstanceValues lends Ruled values, so a reader takes a value's reading without parsing it again (#724).
		{Package: view, Group: Kernel, May: []string{document, boundary, propRule}, DataOnly: true},
	}, rows...)

	shell := Row{Package: shellPkg, Group: Shell, May: []string{kernelPkg, boundary, diagPkg}}
	for _, part := range shellParts {
		shell.May = append(shell.May, shellPkg+"/"+part.name)
		rows = append(rows, Row{Package: shellPkg + "/" + part.name, Group: Shell, May: part.may})
	}
	rows = append(rows, shell)

	facades := []string{shellPkg, kernelPkg, parserPkg, document, diagPkg, configPkg}
	return append(rows,
		Row{Package: parserPkg, Group: Parser, May: []string{syntax, grammar, treeRule, bind, boundRule, document, diagPkg}},
		Row{Package: syntax, Group: Parser, May: []string{diagPkg}},
		Row{Package: grammar, Group: Parser, May: []string{syntax, diagPkg}},
		Row{Package: treeRule, Group: Parser, May: []string{syntax, diagPkg}},
		Row{Package: bind, Group: Parser, May: []string{syntax, document, diagPkg}},
		Row{Package: boundRule, Group: Parser, May: []string{document, propRule, lua, diagPkg}},

		Row{Package: document, Group: Document},
		Row{Package: propRule, Group: Document},
		Row{Package: diagPkg, Group: Diagnostic, DataOnly: true},

		Row{Package: wirePkg, Group: Wire},

		Row{Package: configPkg, Group: Config, May: []string{configEnv, yaml}},
		Row{Package: configEnv, Group: Config},

		Row{Package: "ncl4/engine/cmd/ncl-engine", Group: Cmd, May: append([]string{shellPkg + "/broker", redis}, facades...)},
		Row{Package: "ncl4/engine/cmd/ncl-parse", Group: Cmd, May: append([]string{bundlePkg}, facades...)},
		Row{Package: "ncl4/engine/cmd/ncl-paths", Group: Cmd, May: append([]string{bundlePkg}, facades...)},

		Row{Package: conformPkg, Group: Verification, May: []string{kernelPkg, boundary, diagPkg, bundlePkg, shellPkg}},
		Row{Package: "ncl4/engine/bench", Group: Verification, May: []string{conformPkg, kernelPkg, boundary}},
		Row{Package: "ncl4/engine/structure", Group: Verification},

		Row{Package: "ncl4/launcher/cmd/ncl-launch", Group: OtherModules, May: []string{"ncl4/launcher/server", mqtt}},
		Row{Package: "ncl4/launcher/server", Group: OtherModules},
	)
}
