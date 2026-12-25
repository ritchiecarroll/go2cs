package lib_test

import (
	"testing"

	"example.test/hic/lib"
)

func TestLine(t *testing.T) {
	if lib.Line(4) != 5 {
		t.Fatal("line")
	}
}
