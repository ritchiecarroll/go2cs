package main

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
)

type T struct{ failed bool }

func (t *T) Fail() { t.failed = true }

var _ = Describe("sum", func() {
	n := 0
	BeforeEach(func() { n++ })
	It("adds", func() { fmt.Println("in spec", n) })
	DescribeTable("table", func(a, b, c int) {
		if a+b != c {
			Fail("bad sum")
		}
	}, Entry("one", 1, 2, 3), Entry("two", 2, 2, 5))
})

func main() {
	t := &T{}
	fmt.Println(RunSpecs(t, "Suite"), t.failed)
}
