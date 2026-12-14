package links

import "strings"

type handPose struct {
	bits  string
	names []string
}

var handPoses = []handPose{
	{bits: "00000", names: []string{"CLOSED_FIST"}},
	{bits: "10000", names: []string{"THUMBS_UP"}},
	{bits: "10000", names: []string{"THUMBS_DOWN"}},
	{bits: "01000", names: []string{"POINTING_UP", "ONE"}},
	{bits: "00100"},
	{bits: "00010", names: []string{"RING"}},
	{bits: "00001", names: []string{"PINKY"}},
	{bits: "11000", names: []string{"L"}},
	{bits: "01100", names: []string{"VICTORY", "TWO"}},
	{bits: "01001", names: []string{"HORNS"}},
	{bits: "10001", names: []string{"HANG_LOOSE"}},
	{bits: "11001", names: []string{"LOVE"}},
	{bits: "11100", names: []string{"THUMB_THREE"}},
	{bits: "01110", names: []string{"THREE"}},
	{bits: "00111", names: []string{"PINKY_THREE"}},
	{bits: "11110", names: []string{"THUMB_FOUR"}},
	{bits: "01111", names: []string{"FOUR"}},
	{bits: "11111", names: []string{"OPEN_PALM", "FIVE"}},
}

func matchHandPoseKey(condKey, eventKey string) bool {
	condPoses := posesFor(condKey)
	if len(condPoses) == 0 {
		return false
	}
	for _, i := range posesFor(eventKey) {
		for _, j := range condPoses {
			if i == j {
				return true
			}
		}
	}
	return false
}

func posesFor(key string) []int {
	if isPoseBits(key) {
		var out []int
		for i := range handPoses {
			if handPoses[i].bits == key {
				out = append(out, i)
			}
		}
		return out
	}
	for i := range handPoses {
		for _, name := range handPoses[i].names {
			if name == key {
				return []int{i}
			}
		}
	}
	return nil
}

func isPoseBits(key string) bool {
	return len(key) == 5 && strings.Trim(key, "01") == ""
}
