package bundle_test

import (
	"testing"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell/bundle"
)

// A.3.6 p.120, A.3.8 p.124, A.3.10 p.135, A.3.12 p.139; ADR Void (#591).
func TestLoadEachMissingNodeOrInterfaceReferenceHasItsOwnWarnCode(t *testing.T) {
	text := `<ncl id="void" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
 <ruleBase><rule id="yes" var="lang" comparator="eq" value="pt"/></ruleBase>
 <connectorBase><causalConnector id="c"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
 </head><body>
 <port id="missingNode" component="missing"/><port id="missingInterface" component="m" interface="p"/>
 <media id="m" src="m.png"/>
 <link xconnector="c"><bind role="onBegin" component="missing"/><bind role="start" component="m" interface="p"/></link>
 <context id="copies"><port id="pCopy" component="copy"/><media id="copy" refer="missing"/></context>
 <switch id="sw"><switchPort id="sp"><mapping component="missing"/><mapping component="m2" interface="p"/></switchPort>
 <bindRule constituent="missing" rule="yes"/><defaultComponent component="missing"/><media id="m2" src="m.png"/></switch>
 </body></ncl>`
	result, err := bundle.Load(bundle.Memory{"main.ncl": text}, "")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[diagnostic.Code]int{}
	for _, d := range result.Warnings {
		if d.Severity != diagnostic.Warn {
			t.Fatalf("%s is not Warn", d.Code)
		}
		counts[d.Code]++
	}
	for code, want := range map[diagnostic.Code]int{
		diagnostic.PortComponent: 2, diagnostic.PortInterface: 1, diagnostic.BindComponent: 1, diagnostic.BindInterface: 1,
		diagnostic.VoidRefer: 1, diagnostic.MappingComponent: 1, diagnostic.MappingInterface: 1, diagnostic.BindRuleConstituent: 1, diagnostic.DefaultComponent: 1,
	} {
		if counts[code] != want {
			t.Errorf("%s warnings = %d, want %d", code, counts[code], want)
		}
	}
}

// A.3.6 p.120; ADR Void (#591): mappings at Void count as not written and do not prevent loading.
func TestLoadRepeatedMappingsToAMissingMemberWarn(t *testing.T) {
	result, err := bundle.Load(bundle.Memory{"main.ncl": `<ncl id="void" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body><switch id="s"><switchPort id="p"><mapping component="missing"/><mapping component="missing"/></switchPort></switch></body></ncl>`}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) != 2 {
		t.Fatalf("warnings = %v, want both missing components", result.Warnings)
	}
	for _, d := range result.Warnings {
		if d.Code != diagnostic.MappingComponent {
			t.Fatalf("warning = %v, want missing component", d)
		}
	}
}
