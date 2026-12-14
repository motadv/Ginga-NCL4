package presentation

import (
	"reflect"
	"unsafe"
)

// Clone copies the bound document tree too, each pointer once, so the clone's nodes refer to each other as s's do.
func (s State) Clone() State {
	c := &cloner{memo: map[pointee]reflect.Value{}}
	src := reflect.New(reflect.TypeOf(s)).Elem()
	src.Set(reflect.ValueOf(s))
	return c.clone(src).Interface().(State)
}

type pointee struct {
	at uintptr
	t  reflect.Type
}

type cloner struct{ memo map[pointee]reflect.Value }

var sharedPackages = map[string]bool{"time": true}

func (c *cloner) clone(v reflect.Value) reflect.Value {
	t := v.Type()
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || sharedPackages[t.Elem().PkgPath()] {
			return v
		}
		key := pointee{v.Pointer(), t}
		if done, ok := c.memo[key]; ok {
			return done
		}
		out := reflect.New(t.Elem())
		c.memo[key] = out
		out.Elem().Set(c.clone(v.Elem()))
		return out
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		out := reflect.New(t).Elem()
		out.Set(c.clone(v.Elem()))
		return out
	case reflect.Struct:
		src := v
		if !src.CanAddr() {
			src = reflect.New(t).Elem()
			src.Set(v)
		}
		out := reflect.New(t).Elem()
		for i := range t.NumField() {
			c.field(out.Field(i)).Set(c.clone(c.field(src.Field(i))))
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeSlice(t, v.Len(), v.Len())
		for i := range v.Len() {
			if v.Index(i).CanAddr() {
				c.memo[pointee{v.Index(i).Addr().Pointer(), reflect.PointerTo(t.Elem())}] = out.Index(i).Addr()
			}
		}
		for i := range v.Len() {
			out.Index(i).Set(c.clone(v.Index(i)))
		}
		return out
	case reflect.Array:
		out := reflect.New(t).Elem()
		for i := range v.Len() {
			out.Index(i).Set(c.clone(v.Index(i)))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		out := reflect.MakeMapWithSize(t, v.Len())
		for iter := v.MapRange(); iter.Next(); {
			out.SetMapIndex(c.clone(iter.Key()), c.clone(iter.Value()))
		}
		return out
	}
	return v
}

func (c *cloner) field(f reflect.Value) reflect.Value {
	return reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
}
