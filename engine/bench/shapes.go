package bench

import (
	"encoding/json"
	"fmt"
	"strings"

	"ncl4/engine/conformance"
)

var Sizes = []int{10, 50, 200}

type Shape struct {
	Name  string
	Build func(n int) Document
}

type Document struct {
	Files    map[string]string
	Setup    []conformance.Input
	Reaction conformance.Input
	Loading  bool
	Reached  map[string]string
	// Applied is the element an edit Reaction adds, as an added element changes no Event's state.
	Applied string
	Pending string
}

var Shapes = []Shape{
	{"links-on-one-key", linksOnOneKey},
	{"media-in-one-reaction", mediaInOneReaction},
	{"one-among-many", oneAmongMany},
	{"follow-up-chain", followUpChain},
	{"nested-composites", nestedComposites},
	{"seek-across-areas", seekAcrossAreas},
	{"loading-media", loadingMedia},
	{"adding-a-link", addingALink},
	{"media-in-regions", mediaInRegions},
}

func linksOnOneKey(n int) Document {
	var body strings.Builder
	for i := range n {
		fmt.Fprintf(&body, `<media id="m%d" src="m.png"/>%s`, i, onRed(fmt.Sprintf("m%d", i)))
	}
	return afterRed(body.String(), map[string]string{"m0": "occurring", fmt.Sprintf("m%d", n-1): "occurring"})
}

func mediaInOneReaction(n int) Document {
	var body strings.Builder
	media := make([]string, n)
	for i := range n {
		media[i] = fmt.Sprintf("m%d", i)
		fmt.Fprintf(&body, `<media id="%s" src="m.png"/>`, media[i])
	}
	body.WriteString(onRed(media...))
	return afterRed(body.String(), map[string]string{"m0": "occurring", fmt.Sprintf("m%d", n-1): "occurring"})
}

// The media a Reaction leaves alone should cost its net change nothing, so N grows only those.
func oneAmongMany(n int) Document {
	var body strings.Builder
	for i := range n {
		fmt.Fprintf(&body, `<media id="m%d" src="m.png"/>`, i)
	}
	body.WriteString(onRed("m0"))
	return afterRed(body.String(), map[string]string{"m0": "occurring"})
}

func followUpChain(n int) Document {
	var body strings.Builder
	body.WriteString(onRed("m0"))
	for i := range n {
		fmt.Fprintf(&body, `<media id="m%d" src="m.png"/>`, i)
		if i+1 < n {
			fmt.Fprintf(&body, `<link xconnector="onBeginStart"><bind role="onBegin" component="m%d"/><bind role="start" component="m%d"/></link>`, i, i+1)
		}
	}
	return afterRed(body.String(), map[string]string{fmt.Sprintf("m%d", n-1): "occurring"})
}

func nestedComposites(n int) Document {
	var body strings.Builder
	body.WriteString(onRed("c1"))
	path := make([]string, 0, n+1)
	for i := 1; i <= n; i++ {
		inner := fmt.Sprintf("c%d", i+1)
		if i == n {
			inner = "m"
		}
		fmt.Fprintf(&body, `<context id="c%d"><port id="p%d" component="%s"/>`, i, i, inner)
		path = append(path, fmt.Sprintf("c%d", i))
	}
	body.WriteString(`<media id="m" src="m.png"/>`)
	body.WriteString(strings.Repeat(`</context>`, n))
	return afterRed(body.String(), map[string]string{strings.Join(append(path, "m"), "/"): "occurring"})
}

func seekAcrossAreas(n int) Document {
	var body strings.Builder
	body.WriteString(`<port id="pShow" component="show"/><media id="show" src="show.mp4"><property name="currentTime"/>`)
	for i := range n {
		fmt.Fprintf(&body, `<area id="a%d" begin="%ds" end="%ds"/>`, i, i, i+1)
	}
	body.WriteString(`</media>`)
	return Document{
		Files:    bundle(body.String()),
		Setup:    []conformance.Input{{Run: true}},
		Reaction: conformance.Input{Set: "show", Interface: "currentTime", Value: fmt.Sprintf("%g", float64(n)-0.5)},
		Reached: map[string]string{
			"show presentation:a0":                    "sleeping",
			fmt.Sprintf("show presentation:a%d", n-1): "occurring",
		},
	}
}

func loadingMedia(n int) Document {
	return Document{
		Files:    bundle(mediaWithLinks(n)),
		Reaction: conformance.Input{Run: true},
		Loading:  true,
		Reached:  map[string]string{"m0": "occurring", fmt.Sprintf("m%d", n-1): "occurring"},
	}
}

// addingALink edits the document loadingMedia loads, as the Kernel re-checks the whole result of an edit (parser-pipeline).
func addingALink(n int) Document {
	link := fmt.Sprintf(`<link id="added" xconnector="onKeyStart"><bind role="onSelection" component="m%d"><bindParam name="key" value="GREEN"/></bind><bind role="start" component="trigger"/></link>`, n-1)
	edit, err := json.Marshal(map[string]string{"command": "addLink", "xmlLink": link})
	if err != nil {
		panic(err)
	}
	return Document{
		Files:    bundle(mediaWithLinks(n)),
		Setup:    []conformance.Input{{Run: true}},
		Reaction: conformance.Input{Edit: edit},
		Applied:  "added",
	}
}

// Each media has its own region two levels deep, so every start resolves a region chain.
func mediaInRegions(n int) Document {
	var regions, descriptors, body strings.Builder
	media := make([]string, n)
	for i := range n {
		media[i] = fmt.Sprintf("m%d", i)
		fmt.Fprintf(&regions, `<region id="r%d" left="%d%%" top="%d%%" width="10%%" height="10%%"/>`, i, i%10*10, i/10%10*10)
		fmt.Fprintf(&descriptors, `<descriptor id="d%d" region="r%d"/>`, i, i)
		fmt.Fprintf(&body, `<media id="%s" src="m.png" descriptor="d%d"/>`, media[i], i)
	}
	body.WriteString(onRed(media...))
	head := `<regionBase><region id="screen" left="5%" top="5%" width="90%" height="90%"><region id="panel" left="10%" top="10%" width="80%" height="80%">` +
		regions.String() + `</region></region></regionBase><descriptorBase>` + descriptors.String() + `</descriptorBase>`
	doc := afterRed(body.String(), map[string]string{"m0": "occurring", fmt.Sprintf("m%d", n-1): "occurring"})
	doc.Files = bundleWithHead(head, `<port id="pTrigger" component="trigger"/><media id="trigger" src="t.png"/>`+body.String())
	return doc
}

func mediaWithLinks(n int) string {
	var body strings.Builder
	body.WriteString(`<port id="pTrigger" component="trigger"/><media id="trigger" src="t.png"/>`)
	for i := range n {
		fmt.Fprintf(&body, `<port id="p%d" component="m%d"/><media id="m%d" src="m.png"/>`, i, i, i)
		fmt.Fprintf(&body, `<link xconnector="onKeyStart"><bind role="onSelection" component="m%d"><bindParam name="key" value="RED"/></bind><bind role="start" component="trigger"/></link>`, i)
	}
	return body.String()
}

func onRed(media ...string) string {
	var link strings.Builder
	link.WriteString(`<link xconnector="onKeyStart"><bind role="onSelection" component="trigger"><bindParam name="key" value="RED"/></bind>`)
	for _, m := range media {
		fmt.Fprintf(&link, `<bind role="start" component="%s"/>`, m)
	}
	link.WriteString(`</link>`)
	return link.String()
}

func afterRed(body string, reached map[string]string) Document {
	return Document{
		Files:    bundle(`<port id="pTrigger" component="trigger"/><media id="trigger" src="t.png"/>` + body),
		Setup:    []conformance.Input{{Run: true}},
		Reaction: conformance.Input{Key: "RED"},
		Reached:  reached,
	}
}

func bundle(body string) map[string]string {
	return bundleWithHead("", body)
}

func bundleWithHead(head, body string) map[string]string {
	return map[string]string{"main.ncl": `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="bench" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onKeyStart">
        <connectorParam name="key"/>
        <simpleCondition role="onSelection" key="$key"/>
        <simpleAction role="start" max="unbounded"/>
      </causalConnector>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
    ` + head + `
  </head>
  <body id="main">` + body + `</body>
</ncl>`}
}
