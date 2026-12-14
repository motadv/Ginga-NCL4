package document_test

import (
	"testing"

	. "ncl4/engine/ncl/document"
)

func TestCompareHandlesEveryComparator(t *testing.T) {
	truthy := map[string][2]string{
		ComparatorEQ:  {"1", "1"},
		ComparatorNEQ: {"1", "2"},
		ComparatorLT:  {"1", "2"},
		ComparatorLTE: {"1", "1"},
		ComparatorGT:  {"2", "1"},
		ComparatorGTE: {"1", "1"},
	}
	for cmp := range Comparators {
		operands, ok := truthy[cmp]
		if !ok {
			t.Errorf("comparator %q is in Comparators but has no truthy case here; add a Compare arm and a case", cmp)
			continue
		}
		if !Compare(operands[0], operands[1], cmp) {
			t.Errorf("Compare(%q, %q, %q) = false, want true; comparator not handled", operands[0], operands[1], cmp)
		}
	}
}
