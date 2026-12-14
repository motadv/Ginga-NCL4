package kernel

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// equal is reflect.DeepEqual except that an absent map or slice equals an empty one, and a map key made of pointers
// matches the key that is deeply equal to it: rebinding a document builds new nodes, which are no different State.
func equal(a, b any) bool {
	return deepEqual(reflect.ValueOf(a), reflect.ValueOf(b), &walk{seen: map[visit]bool{}})
}

// where names the first field two States differ in.
func where(a, b any) string {
	w := &walk{seen: map[visit]bool{}}
	if deepEqual(reflect.ValueOf(a), reflect.ValueOf(b), w) {
		return ""
	}
	return strings.Join(w.path, ".")
}

type walk struct {
	seen map[visit]bool
	path []string
}

func (w *walk) fail(step string) bool {
	w.path = append([]string{step}, w.path...)
	return false
}

type visit struct {
	a, b uintptr
	t    reflect.Type
}

func deepEqual(a, b reflect.Value, w *walk) bool {
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.Pointer() == b.Pointer() {
			return true
		}
		v := visit{a.Pointer(), b.Pointer(), a.Type()}
		if w.seen[v] {
			return true
		}
		w.seen[v] = true
		return deepEqual(a.Elem(), b.Elem(), w)
	case reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return deepEqual(a.Elem(), b.Elem(), w)
	case reflect.Struct:
		for i := range a.NumField() {
			if !deepEqual(a.Field(i), b.Field(i), w) {
				return w.fail(a.Type().Field(i).Name)
			}
		}
		return true
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return false
		}
		for i := range a.Len() {
			if !deepEqual(a.Index(i), b.Index(i), w) {
				return w.fail(strconv.Itoa(i))
			}
		}
		return true
	case reflect.Map:
		return equalMaps(a, b, w)
	case reflect.Func:
		return a.IsNil() && b.IsNil()
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() == b.Uint()
	case reflect.Float32, reflect.Float64:
		return a.Float() == b.Float()
	case reflect.String:
		return a.String() == b.String()
	}
	return false
}

func equalMaps(a, b reflect.Value, w *walk) bool {
	if a.Len() != b.Len() {
		return false
	}
	for iter := a.MapRange(); iter.Next(); {
		if other := b.MapIndex(iter.Key()); other.IsValid() {
			if !deepEqual(iter.Value(), other, w) {
				return w.fail(fmt.Sprint("[", iter.Key(), "]"))
			}
			continue
		}
		found := false
		for it := b.MapRange(); it.Next() && !found; {
			if deepEqual(iter.Key(), it.Key(), w) && deepEqual(iter.Value(), it.Value(), w) {
				found = true
			}
		}
		if !found {
			return w.fail(fmt.Sprint("[", iter.Key(), "] missing"))
		}
	}
	return true
}
