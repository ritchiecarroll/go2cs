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

// myDecimal, myIndex and myRange are plain defined types over production types named like System types. The
// converter writes the wrapped production type in full in each definition comment, so these compiled before the
// generator's plain arm qualified its spelling too.
type myDecimal Decimal

type myIndex Index

type myRange Range

// TestSystemNamedElement indexes, ranges and appends through the wrapper.
func TestSystemNamedElement(t *testing.T) {
	s := decimalSlice{{units: 250}, {units: 125}}
	s = append(s, Decimal{units: 5})
	if len(s) != 3 || s[1].Units() != 125 || s.total() != 380 {
		t.Fatalf("decimalSlice: len %d, s[1] %d, total %d", len(s), s[1].Units(), s.total())
	}
}

// TestSystemNamedPlainWrapper converts each plain wrapper to and from its production type.
func TestSystemNamedPlainWrapper(t *testing.T) {
	d := myDecimal(Decimal{units: 42})
	i := myIndex(Index{1, 2, 3})
	r := myRange(Range{1: 10, 2: 20})
	if Decimal(d).Units() != 42 || len(Index(i)) != 3 || Index(i)[2] != 3 || len(Range(r)) != 2 || Range(r)[2] != 20 {
		t.Fatalf("plain wrappers: %d %d %d", Decimal(d).Units(), len(Index(i)), len(Range(r)))
	}
}
