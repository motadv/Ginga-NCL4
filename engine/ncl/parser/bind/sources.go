package bind

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/syntax"
)

// rebaseImported names each src written in an imported document by its path in the App bundle, A.3.5 p.111.
func (b *binder) rebaseImported(main *Document) {
	seen := map[*Document]bool{main: true}
	var walk func(d *Document)
	walk = func(d *Document) {
		for _, alias := range d.aliases() {
			doc, ok := d.Imports[alias]
			if !ok || seen[doc] {
				continue
			}
			seen[doc] = true
			b.rebase(doc)
			walk(doc)
		}
	}
	walk(main)
}

func (b *binder) rebase(d *Document) {
	var written []*syntax.Element
	if body := child(d.Root, "body"); body != nil {
		body.Walk(func(e, _ *syntax.Element) {
			if e.Name == "media" {
				written = append(written, e)
			}
		})
	}
	written = append(written, d.inBases(fontBase, "font")...)
	for _, e := range written {
		src, ok := e.Attr("src")
		if !ok {
			continue
		}
		rebased, inside := rebased(d.Path, src.Value)
		if !inside {
			name := e.Value("id")
			if e.Name == "font" {
				name = e.Value("fontFamily")
			}
			b.report(src.At, diagnostic.OutsideBundle, e.Name+".src",
				fmt.Sprintf("%s %q: src %q: path leaves the App bundle", e.Name, name, src.Value))
			b.outside[e] = true
			continue
		}
		b.srcs[e] = rebased
	}
}

var scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// rebased leaves a URL or an absolute path as written, as only a relative src names a file of the bundle.
func rebased(from, src string) (string, bool) {
	if src == "" || scheme.MatchString(src) || path.IsAbs(src) {
		return src, true
	}
	name := path.Join(path.Dir(from), src)
	return name, name != "." && name != ".." && !strings.HasPrefix(name, "../")
}

func (b *binder) src(e *syntax.Element) string {
	if src, ok := b.srcs[e]; ok {
		return src
	}
	return e.Value("src")
}

// fonts keeps only the last of identical fonts, A.3.7 p.124, then those of the fontBase, descriptorBase and importNCL aliases.
func (b *binder) fonts(d *Document) []document.Font {
	var bound []document.Font
	seen := map[[3]string]bool{}
	add := func(f document.Font) {
		if key := fontKey(f); !seen[key] {
			seen[key] = true
			bound = append(bound, f)
		}
	}
	local := d.inBases(fontBase, "font")
	for i := len(local) - 1; i >= 0; i-- {
		if b.outside[local[i]] {
			continue
		}
		add(document.Font{FontFamily: local[i].Value("fontFamily"), Src: b.src(local[i]),
			FontStyle: local[i].Value("fontStyle"), FontWeight: local[i].Value("fontWeight")})
	}
	for _, aliases := range fontImportAliases(d) {
		for i := len(aliases) - 1; i >= 0; i-- {
			if doc, ok := d.Imports[aliases[i]]; ok {
				for _, f := range b.fonts(doc) {
					add(f)
				}
			}
		}
	}
	return bound
}

func fontImportAliases(d *Document) [][]string {
	alias := func(es []*syntax.Element) []string {
		var aliases []string
		for _, e := range es {
			aliases = append(aliases, e.Value("alias"))
		}
		return aliases
	}
	return [][]string{alias(d.inBases(fontBase, "importBase")), alias(d.inBases(descriptorBase, "importBase")), alias(d.importNCLs())}
}
