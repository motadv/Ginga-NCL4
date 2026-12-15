package kernel_test

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/kernel"
)

var write = flag.Bool("write", false, "rewrite the Reaction map in the building-blocks chapter")

const chapter = "../../docs/architecture/05-building-blocks.md"

const (
	beginMark = "<!-- BEGIN generated from engine/kernel/reaction.go by `scripts/docs-gen`; edit the Reaction table, not this text. -->"
	endMark   = "<!-- END generated -->"
)

var moduleNames = map[string]string{
	"presentation":        "Presentation control",
	"output":              "Output",
	"links":               "Links",
	"contenttime":         "Content time",
	"preparation":         "Preparation",
	"displayhold":         "Display hold",
	"interaction":         "Interaction",
	"settings":            "Settings",
	"editing":             "Editing",
	"nclua":               "NCLua bridge",
	"nesteddocuments":     "Nested documents",
	"remotedevices":       "Remote devices",
	"contextmanager":      "Context Manager",
	"gradualattributions": "Gradual attributions",
	"composer":            "Composer",
}

func TestTheReactionMapIsCurrent(t *testing.T) {
	doc, err := os.ReadFile(chapter)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, ok := strings.Cut(string(doc), beginMark)
	if !ok {
		t.Fatalf("%s lacks the mark %s", chapter, beginMark)
	}
	_, after, ok := strings.Cut(rest, endMark)
	if !ok {
		t.Fatalf("%s lacks the mark %s after %s", chapter, endMark, beginMark)
	}
	updated := before + beginMark + "\n\n" + reactionMap() + "\n" + endMark + after
	if updated == string(doc) {
		return
	}
	if *write {
		if err := os.WriteFile(chapter, []byte(updated), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatalf("%s §Level 3: the Kernel's Reaction map is stale: run `scripts/docs-gen`", chapter)
}

func TestEachMessageHasOneRowOfKnownModules(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range kernel.ReactionTable() {
		if seen[r.Message] {
			t.Errorf("%s has two rows; the second hides the first", r.Message)
		}
		seen[r.Message] = true
		if len(r.Modules) == 0 {
			t.Errorf("%s has a row with no module", r.Message)
		}
		for _, m := range r.Modules {
			if _, ok := moduleNames[m]; !ok {
				t.Errorf("%s reaches %s, which the Reaction map does not name", r.Message, m)
			}
		}
	}
}

func TestEachReactionRowNamesOneOwner(t *testing.T) {
	owners := map[string][]string{}
	for _, o := range kernel.ReactionOwners() {
		owners[o.Module] = append(owners[o.Module], o.Owner)
	}
	named := map[string]bool{}
	for _, r := range kernel.ReactionTable() {
		for _, m := range r.Modules {
			named[m] = true
		}
	}
	for m := range named {
		switch found := owners[m]; {
		case len(found) == 0:
			t.Errorf("a row reaches %s, which no port, the control or the composer runs", m)
		case len(found) > 1:
			t.Errorf("%s is run by %s; give it one owner", m, strings.Join(found, " and "))
		}
	}
	for port, names := range kernel.HandBacks() {
		for _, m := range names {
			if found := owners[m]; len(found) == 0 || slices.Equal(found, []string{port}) {
				t.Errorf("%s hands %s back to the control, which reaches no other owner of it", port, m)
			}
		}
	}
}

// Grouping by module list keeps every message once and every row's order, in far fewer lines than one per message.
func reactionMap() string {
	var lists []string
	messages := map[string][]string{}
	for _, r := range kernel.ReactionTable() {
		names := make([]string, len(r.Modules))
		for i, m := range r.Modules {
			names[i] = moduleNames[m]
		}
		list := strings.Join(names, " → ")
		if !slices.Contains(lists, list) {
			lists = append(lists, list)
		}
		messages[list] = append(messages[list], "`"+r.Message+"`")
	}
	var b strings.Builder
	b.WriteString("**Who reacts to what.** Each message (an input, a request, an Event transition) and the Kernel modules that handle it, in order, " +
		"read from the Reaction table (`reactionTable` in `engine/kernel/reaction.go`). Each line gathers the messages one ordered list of modules handles, in the order of their rows. " +
		"The composer runs every row and drains everything a module raises before the next module in the row hears the request. " +
		"It keeps the nested rows for itself, because only it can step a child Kernel State, and holds each follow-up until the Reaction's other work is done. " +
		"Presentation control applies a transition's own consequences and raises one `Transitioned` request, whose row names every listener and ends with Presentation control's derivation; " +
		"each handler returns its own requests to the composer, without calling another module.\n\n")
	b.WriteString("| Reacts, in order | Messages |\n|---|---|\n")
	for _, list := range lists {
		fmt.Fprintf(&b, "| %s | %s |\n", list, strings.Join(messages[list], ", "))
	}
	return b.String()
}
