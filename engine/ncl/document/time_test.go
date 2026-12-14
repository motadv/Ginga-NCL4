package document_test

import (
	"testing"

	. "ncl4/engine/ncl/document"
)

func TestParseTime(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"10s", 10, true},
		{"3.5s", 3.5, true},
		{"0s", 0, true},
		{"", 0, false},
		{"10", 0, false},
		{"10f", 0, false},
		{"1m30s", 0, false},
		{"-5s", 0, false},
		{"1e3s", 0, false},
		{"bogus", 0, false},
	}
	for _, c := range cases {
		got, ok := ParseTime(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseTime(%q) = (%v, %v), want (%v, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
}
