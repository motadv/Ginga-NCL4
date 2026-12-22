package syntax

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"ncl4/engine/ncl/diagnostic"
)

type Position struct {
	Path      string
	Line, Col int
}

func (p Position) String() string { return fmt.Sprintf("%s:%d:%d", p.Path, p.Line, p.Col) }

func (p Position) Diagnostic(code diagnostic.Code, subject, message string) diagnostic.Diagnostic {
	d := code.New(subject, message)
	d.Source = p.String()
	return d
}

type Attr struct {
	Name, Value string
	At          Position
}

type Element struct {
	Name     string
	Attrs    []Attr
	Children []*Element
	At       Position
}

func (e *Element) Attr(name string) (Attr, bool) {
	for _, a := range e.Attrs {
		if a.Name == name {
			return a, true
		}
	}
	return Attr{}, false
}

func (e *Element) Value(name string) string {
	a, _ := e.Attr(name)
	return a.Value
}

// Set leaves a new attribute's position empty, as no text declares it.
func (e *Element) Set(name, value string) {
	for i := range e.Attrs {
		if e.Attrs[i].Name == name {
			e.Attrs[i].Value = value
			return
		}
	}
	e.Attrs = append(e.Attrs, Attr{Name: name, Value: value})
}

func (e *Element) Walk(visit func(element, parent *Element)) {
	var walk func(element, parent *Element)
	walk = func(element, parent *Element) {
		visit(element, parent)
		for _, c := range element.Children {
			walk(c, element)
		}
	}
	walk(e, nil)
}

// Read gives no tree for a document that is not well-formed, as nothing in it can be trusted (A.3.1 p.96).
func Read(path string, text []byte) (*Element, []diagnostic.Diagnostic) {
	text, err := asUTF8(text)
	if err != nil {
		return nil, []diagnostic.Diagnostic{Position{path, 1, 1}.Diagnostic(diagnostic.XMLMalformed, "", err.Error())}
	}
	r := reader{path: path, text: text, lines: lineStarts(text)}
	root, err := r.read()
	if err != nil {
		line, col := r.dec.InputPos()
		return nil, []diagnostic.Diagnostic{Position{path, line, col}.Diagnostic(diagnostic.XMLMalformed, "", err.Error())}
	}
	return root, nil
}

type reader struct {
	path  string
	text  []byte
	lines []int
	dec   *xml.Decoder
}

func (r *reader) read() (*Element, error) {
	r.dec = xml.NewDecoder(bytes.NewReader(r.text))
	r.dec.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) { return input, nil }
	var root *Element
	var open []*Element
	for {
		start := r.dec.InputOffset()
		token, err := r.dec.Token()
		if errors.Is(err, io.EOF) {
			if root == nil {
				return nil, errors.New("the document has no root element")
			}
			return root, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			e := &Element{Name: t.Name.Local, At: r.at(start)}
			if prefix := r.prefixOf(start); prefix != "" {
				e.Name = prefix + ":" + t.Name.Local
			}
			e.Attrs = r.attrs(t, start, r.dec.InputOffset())
			if len(open) > 0 {
				parent := open[len(open)-1]
				parent.Children = append(parent.Children, e)
			} else {
				root = e
			}
			open = append(open, e)
		case xml.EndElement:
			open = open[:len(open)-1]
		}
	}
}

func (r *reader) prefixOf(offset int64) string {
	tag := r.text[offset+1:]
	end := bytes.IndexAny(tag, " \t\r\n/>")
	if end < 0 {
		return ""
	}
	if i := bytes.IndexByte(tag[:end], ':'); i >= 0 {
		return string(tag[:i])
	}
	return ""
}

var attrInTag = regexp.MustCompile(`([^\s=/>]+)\s*=\s*("[^"]*"|'[^']*')`)

// attrs drops prefixed attributes, as they belong to other vocabularies such as xsi.
func (r *reader) attrs(t xml.StartElement, from, to int64) []Attr {
	tag := r.text[from:to]
	offsets := map[string]int64{}
	for _, m := range attrInTag.FindAllSubmatchIndex(tag, -1) {
		offsets[string(tag[m[2]:m[3]])] = from + int64(m[2])
	}
	var attrs []Attr
	for _, a := range t.Attr {
		if a.Name.Space != "" {
			continue
		}
		attrs = append(attrs, Attr{Name: a.Name.Local, Value: a.Value, At: r.at(offsets[a.Name.Local])})
	}
	return attrs
}

func (r *reader) at(offset int64) Position {
	line := 0
	for line+1 < len(r.lines) && int64(r.lines[line+1]) <= offset {
		line++
	}
	col := utf8.RuneCount(r.text[r.lines[line]:offset]) + 1
	return Position{r.path, line + 1, col}
}

func lineStarts(text []byte) []int {
	starts := []int{0}
	for i, b := range text {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

var declaredEncoding = regexp.MustCompile(`^<\?xml[^>]*encoding\s*=\s*["']([^"']+)["']`)

// asUTF8 decodes ISO-8859-1 text, so positions are counted in the text the decoder reads.
func asUTF8(text []byte) ([]byte, error) {
	m := declaredEncoding.FindSubmatch(text)
	if m == nil {
		return text, nil
	}
	switch strings.ToUpper(string(m[1])) {
	case "UTF-8":
		return text, nil
	case "ISO-8859-1", "LATIN1":
		var b bytes.Buffer
		for _, c := range text {
			b.WriteRune(rune(c))
		}
		return b.Bytes(), nil
	default:
		return nil, fmt.Errorf("encoding %s is not supported", m[1])
	}
}

// XML writes the element as a document Read gives back as the same tree, so an edited document can be stored and run again.
func (e *Element) XML() string {
	var b strings.Builder
	b.WriteString(xml.Header)
	e.write(&b, "")
	return b.String()
}

func (e *Element) write(b *strings.Builder, indent string) {
	b.WriteString(indent + "<" + e.Name)
	for _, a := range e.Attrs {
		b.WriteString(" " + a.Name + `="`)
		// A strings.Builder never fails a write.
		_ = xml.EscapeText(b, []byte(a.Value))
		b.WriteString(`"`)
	}
	if len(e.Children) == 0 {
		b.WriteString("/>\n")
		return
	}
	b.WriteString(">\n")
	for _, c := range e.Children {
		c.write(b, indent+"  ")
	}
	b.WriteString(indent + "</" + e.Name + ">\n")
}

// Copy is deep, so an edit applied to the copy leaves the original tree as it was.
func (e *Element) Copy() *Element {
	c := *e
	c.Attrs = append([]Attr(nil), e.Attrs...)
	c.Children = make([]*Element, len(e.Children))
	for i, child := range e.Children {
		c.Children[i] = child.Copy()
	}
	return &c
}
