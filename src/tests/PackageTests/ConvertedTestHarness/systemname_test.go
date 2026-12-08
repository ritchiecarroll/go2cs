package convertedtestharness

import "testing"

// decimalSlice is a test file's named slice of a production type named like a System type. Its generated wrapper
// named the element bare, which tied with System.Decimal (CS0104) and kept the test project from building.
type decimalSlice []Decimal

func (s decimalSlice) total() int {
	sum := 0
	for _, d := range s {
		sum += d.Units()
	}
	return sum
}

// TestSystemNamedElement indexes, ranges and appends through the wrapper.
func TestSystemNamedElement(t *testing.T) {
	s := decimalSlice{{units: 250}, {units: 125}}
	s = append(s, Decimal{units: 5})
	if len(s) != 3 || s[1].Units() != 125 || s.total() != 380 {
		t.Fatalf("decimalSlice: len %d, s[1] %d, total %d", len(s), s[1].Units(), s.total())
	}
}
