package lib_test

import (
	"testing"

	"example.test/hc/lib"
)

func BenchmarkLine(b *testing.B) {
	for i := 0; i < b.N; i++ {
		lib.Line(4)
	}
}
