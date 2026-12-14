package links

import (
	"strings"

	"ncl4/engine/ncl/document"
)

type preparedLink struct {
	*document.Link
	ref       ref
	Owner     *document.Node
	Params    map[string]string
	BindNodes []*document.Node
}

func prepare(link *document.Link, owner *document.Node) preparedLink {
	nodes := make([]*document.Node, len(link.Binds))
	for i := range link.Binds {
		nodes[i] = owner.Component(link.Binds[i].Component)
	}
	return preparedLink{Link: link, ref: refOf(owner, link), Owner: owner, Params: buildParamMap(link), BindNodes: nodes}
}

func buildParamMap(link *document.Link) map[string]string {
	params := make(map[string]string)
	for _, lp := range link.LinkParams {
		params[lp.Name] = lp.Value
	}
	return params
}

func mergeBindParams(params map[string]string, bind *document.Bind) map[string]string {
	if len(bind.BindParams) == 0 {
		return params
	}
	merged := make(map[string]string, len(params)+len(bind.BindParams))
	for k, v := range params {
		merged[k] = v
	}
	for _, bp := range bind.BindParams {
		merged[bp.Name] = bp.Value
	}
	return merged
}

func substituteParams(s string, params map[string]string) string {
	if s == "" || len(params) == 0 || !strings.Contains(s, "$") {
		return s
	}
	for k, v := range params {
		s = strings.ReplaceAll(s, "$"+k, v)
	}
	return s
}

func (pl preparedLink) bindPath(i int) string {
	if n := pl.BindNodes[i]; n != nil {
		return n.Path
	}
	return pl.Owner.ChildPath(pl.Binds[i].Component)
}
