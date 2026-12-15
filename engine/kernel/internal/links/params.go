package links

import (
	"maps"
	"strings"

	"ncl4/engine/ncl/document"
)

type preparedLink struct {
	*document.Link
	ref       ref
	Owner     *document.Node
	Params    paramValues
	BindNodes []*document.Node
}

type paramValues map[string]string

func prepare(link *document.Link, owner *document.Node) preparedLink {
	nodes := make([]*document.Node, len(link.Binds))
	for i := range link.Binds {
		nodes[i] = owner.Component(link.Binds[i].Component)
	}
	return preparedLink{Link: link, ref: refOf(owner, link), Owner: owner, Params: linkParams(link), BindNodes: nodes}
}

func linkParams(link *document.Link) paramValues {
	params := make(paramValues)
	for _, lp := range link.LinkParams {
		params[lp.Name] = lp.Value
	}
	return params
}

func (pl preparedLink) bindParams(i int) paramValues {
	bind := &pl.Binds[i]
	if len(bind.BindParams) == 0 {
		return pl.Params
	}
	merged := make(paramValues, len(pl.Params)+len(bind.BindParams))
	maps.Copy(merged, pl.Params)
	for _, bp := range bind.BindParams {
		merged[bp.Name] = bp.Value
	}
	return merged
}

func (p paramValues) has(name string) bool {
	_, ok := p[name]
	return ok
}

func (p paramValues) substitute(s string) string {
	if s == "" || len(p) == 0 || !strings.Contains(s, "$") {
		return s
	}
	for k, v := range p {
		s = strings.ReplaceAll(s, "$"+k, v)
	}
	return s
}

// substituteWritten reads a value whose parameter nothing supplies as not written (A.3.8 p.124).
func (p paramValues) substituteWritten(s string) string {
	if s = p.substitute(s); strings.HasPrefix(s, "$") {
		return ""
	}
	return s
}

func (pl preparedLink) bindPath(i int) string {
	if n := pl.BindNodes[i]; n != nil {
		return n.Path
	}
	return pl.Owner.ChildPath(pl.Binds[i].Component)
}
