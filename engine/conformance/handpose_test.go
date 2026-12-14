package conformance_test

import (
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
)

func poseContract(key string) string {
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="pose"><simpleCondition role="onHandPoseRecognition" key="` + key + `"/><simpleAction role="start"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="m"/><media id="m" src="m.png"/><media id="sink" src="s.png"/>
<link xconnector="pose"><bind role="onHandPoseRecognition" component="m"/><bind role="start" component="sink"/></link>
</body></ncl>`
}

// A.3.18 p.149: a hand pose is named or written as five finger bits, thumb first, and either form names the same pose.
func TestKernelHandPoseKeyMatchesTheSamePoseByNameOrBits(t *testing.T) {
	for _, tc := range []struct {
		name, authored, recognized string
		fires                      bool
	}{
		{"name matches itself", "OPEN_PALM", "OPEN_PALM", true},
		{"name does not match another pose", "OPEN_PALM", "CLOSED_FIST", false},
		{"alias matches primary name", "ONE", "POINTING_UP", true},
		{"primary name matches alias", "POINTING_UP", "ONE", true},
		{"TWO is VICTORY", "TWO", "VICTORY", true},
		{"FIVE is OPEN_PALM", "FIVE", "OPEN_PALM", true},
		{"aliases of different poses do not match", "ONE", "TWO", false},
		{"01000 is POINTING_UP", "01000", "POINTING_UP", true},
		{"POINTING_UP is 01000", "POINTING_UP", "01000", true},
		{"bits match the alias too", "01000", "ONE", true},
		{"10000 matches THUMBS_UP", "10000", "THUMBS_UP", true},
		{"10000 matches THUMBS_DOWN", "10000", "THUMBS_DOWN", true},
		{"THUMBS_UP is not THUMBS_DOWN", "THUMBS_UP", "THUMBS_DOWN", false},
		{"00100 matches itself", "00100", "00100", true},
		{"00100 has no name to match", "00100", "CLOSED_FIST", false},
		{"THREE is 01110", "THREE", "01110", true},
		{"THREE is not THUMB_THREE", "THREE", "THUMB_THREE", false},
		{"misspelled name matches nothing", "OPEN_PALMS", "OPEN_PALM", false},
		{"identical unknown names still match nothing", "SPOCK", "SPOCK", false},
		{"undetected combination matches nothing", "10100", "10100", false},
		{"malformed bit string matches nothing", "0100", "POINTING_UP", false},
		{"six bits are not a pose", "010000", "POINTING_UP", false},
		{"non-binary digits are not bits", "01002", "POINTING_UP", false},
		{"empty authored key matches any pose", "", "HORNS", true},
		{"empty recognized key matches nothing", "OPEN_PALM", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := step(t, openContractBundle(t, poseContract(tc.authored)), 0, boundary.Run{})
			s = step(t, s, 1, boundary.Recognition{Class: boundary.HandPoseRecognitionEvent, Key: tc.recognized, Transition: boundary.TransitionStarts})
			want := map[bool]string{true: "occurring", false: "sleeping"}[tc.fires]
			wantPresentation(t, s, "sink", want)
		})
	}
}

// A.3.18 p.149: a Recognition is heard only through an object being presented, so before the run it triggers nothing.
func TestKernelUnaddressedRecognitionIsDiagnosed(t *testing.T) {
	s := openContractBundle(t, poseContract("OPEN_PALM"))
	s, out := kernel.Handle(s, boundary.Input{At: at(0), Body: boundary.Recognition{Class: boundary.HandPoseRecognitionEvent, Key: "OPEN_PALM", Transition: boundary.TransitionStarts}})
	wantPresentation(t, s, "sink", "sleeping")
	for _, b := range out.Batches {
		if b.Reaction == nil {
			continue
		}
		for _, d := range b.Reaction.Diagnostics {
			if d.Code == diagnostic.RecognitionUnaddressed {
				return
			}
		}
	}
	t.Fatalf("no recognition-unaddressed Diagnostic in %#v", out.Batches)
}
