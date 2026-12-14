package edit

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/parser"
)

func Check(input boundary.InputBody) boundary.InputBody {
	switch in := input.(type) {
	case boundary.Received:
		in.Event = Check(in.Event)
		return in
	case boundary.Edit:
		return check(in)
	case boundary.ScriptPosted:
		return checkScript(in)
	}
	return input
}

func checkScript(post boundary.ScriptPosted) boundary.ScriptPosted {
	if post.Error == nil && post.Event["class"] == "edit" {
		edit, err := post.DecodeEdit()
		post.EditError = err
		if err == nil {
			checked := check(edit)
			post.CheckedEdit = &checked
		}
	}
	return post
}

func check(edit boundary.Edit) boundary.Edit {
	param, text := edit.Fragment()
	if param == "" {
		return edit
	}
	tree, err := parser.CheckFragment(parser.Fragment{Param: param, Text: text})
	if err == nil {
		err = edit.CheckFragmentElement(tree.Name)
	}
	edit.Checked = &boundary.CheckedFragment{Tree: tree, Err: err}
	return edit
}
