package shell

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/edit"
)

func CheckEdit(input boundary.InputBody) boundary.InputBody {
	return edit.Check(input)
}
