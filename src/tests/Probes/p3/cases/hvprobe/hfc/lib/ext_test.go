package lib_test

import (
	"testing"

	"example.test/hfc/lib"
)

func TestLine(t *testing.T) {
	if lib.Line(4) != 4 {
		t.Fatal("line")
	}
}
