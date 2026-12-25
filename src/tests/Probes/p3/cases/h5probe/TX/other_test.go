package pinitx_test

import "testing"

var suffix = mk()

func mk() string { return "x" }

func TestSuffixExternal(t *testing.T) {
	if suffix != "x" {
		t.Fatal(suffix)
	}
}
