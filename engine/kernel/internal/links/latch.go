package links

import "maps"

type latches map[latchKey]map[string]bool

type latchKey struct {
	link  ref
	group string
}

func (l latches) mark(link ref, group, id string, total int) bool {
	k := latchKey{link: link, group: group}
	set := l[k]
	if set == nil {
		set = make(map[string]bool)
		l[k] = set
	}
	set[id] = true
	if len(set) >= total {
		delete(l, k)
		return true
	}
	return false
}

func (l latches) reset(link ref) {
	for k := range l {
		if k.link == link {
			delete(l, k)
		}
	}
}

// copy lets a call mark the copy and leave the State it was given as it was.
func (l latches) copy() latches {
	c := make(latches, len(l))
	for k, set := range l {
		c[k] = maps.Clone(set)
	}
	return c
}
