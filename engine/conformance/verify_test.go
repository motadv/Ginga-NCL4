package conformance

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

func session(real boundary.Assessment) *steppedSession {
	return &steppedSession{state: kernel.State{}.WithAssessment(real)}
}

func TestCall_AFlakyKernelCallFailsTheStep(t *testing.T) {
	s := session(nil)
	n := 0
	s.call(func(st kernel.State) (kernel.State, boundary.Output) {
		n++
		return st, boundary.Output{Err: errors.New(strings.Repeat("x", n))}
	})
	if len(s.violations) != 1 || !strings.Contains(s.violations[0].Error(), "different outputs") {
		t.Errorf("violations = %v, want one about different outputs", s.violations)
	}
}

func TestCall_ARepeatIsAnsweredFromTheRecordNotTheScriptHost(t *testing.T) {
	asked := 0
	s := session(func(boundary.ScriptAssessment) (string, bool) { asked++; return "7", true })
	var answers []string
	s.call(func(st kernel.State) (kernel.State, boundary.Output) {
		v, _ := st.Assessment()(boundary.ScriptAssessment{Property: "p"})
		answers = append(answers, v)
		return st, boundary.Output{}
	})
	if asked != 1 || len(answers) != 2 || answers[0] != "7" || answers[1] != "7" || len(s.violations) != 0 {
		t.Errorf("host asked %d times, answers %v, violations %v: want one question and the same answer twice", asked, answers, s.violations)
	}
}

func TestCall_ARepeatThatAsksADifferentQuestionFailsTheStep(t *testing.T) {
	s := session(func(boundary.ScriptAssessment) (string, bool) { return "7", true })
	n := 0
	s.call(func(st kernel.State) (kernel.State, boundary.Output) {
		n++
		st.Assessment()(boundary.ScriptAssessment{Property: strings.Repeat("p", n)})
		return st, boundary.Output{}
	})
	if len(s.violations) != 1 || !strings.Contains(s.violations[0].Error(), "assessment differs") {
		t.Errorf("violations = %v, want one about the assessment", s.violations)
	}
}

func TestCall_AKernelCallThatChangesItsStateInPlaceFailsTheStep(t *testing.T) {
	result, err := bundle.LoadApp("", map[string]string{"main.ncl": `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<body id="main"><port id="p" component="m"/><media id="m" src="m.png"/></body></ncl>`}, "")
	if err != nil {
		t.Fatal(err)
	}
	opened, err := kernel.Open(result.TakeLoaded())
	if err != nil {
		t.Fatal(err)
	}
	started, _ := kernel.Handle(opened, boundary.Input{Body: boundary.Run{}})
	s := &steppedSession{state: started}
	s.call(func(st kernel.State) (kernel.State, boundary.Output) {
		if !deleteFromSharedMap(reflect.ValueOf(&st).Elem(), map[uintptr]bool{}) {
			t.Fatal("the opened State holds no map to change in place")
		}
		return st, boundary.Output{}
	})
	if len(s.violations) == 0 || !strings.Contains(s.violations[0].Error(), "changed the State it was given") {
		t.Errorf("violations = %v, want one about the changed State", s.violations)
	}
}

// deleteFromSharedMap edits the first non-empty map it reaches; a copied State shares its maps with the original.
func deleteFromSharedMap(v reflect.Value, seen map[uintptr]bool) bool {
	if v.CanAddr() && !v.CanSet() {
		v = reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	}
	switch v.Kind() {
	case reflect.Map:
		if v.Len() > 0 {
			v.SetMapIndex(v.MapKeys()[0], reflect.Value{})
			return true
		}
	case reflect.Pointer:
		if !v.IsNil() && !seen[v.Pointer()] {
			seen[v.Pointer()] = true
			return deleteFromSharedMap(v.Elem(), seen)
		}
	case reflect.Interface:
		if !v.IsNil() {
			return deleteFromSharedMap(v.Elem(), seen)
		}
	case reflect.Slice:
		for i := range v.Len() {
			if deleteFromSharedMap(v.Index(i), seen) {
				return true
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if deleteFromSharedMap(v.Field(i), seen) {
				return true
			}
		}
	}
	return false
}
