package pinit

import "testing"

var suffix = mk()

func mk() string { return "x" }

func TestSuffix(t *testing.T) {
	if suffix != "x" {
		t.Fatal(suffix)
	}
}
