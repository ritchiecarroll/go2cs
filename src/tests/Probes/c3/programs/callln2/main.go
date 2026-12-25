package main

import (
	"callln2/gk"
	. "callln2/gk"
)

var _ = Describe("sum", func() {
	Table("dot any 13", func(a int) {
		if a == 0 {
			println("x")
		}
	}, Entry("one", 1), Entry("two", 2))
	Table("one entry 18", func(a int) {
		if a == 0 {
			println("x")
		}
	}, Entry("one", 1))
})

func main() {
	gk.Table("qualified any 26", func(a int) {
		if a == 0 {
			println("x")
		}
	}, gk.Entry("one", 1), gk.Entry("two", 2))
	gk.Table("qualified plain 31", func(a int) {
		if a == 0 {
			println("x")
		}
	}, gk.Plain("one"), gk.Plain("two"))
	gk.Table("no func",
		gk.Plain("one"),
		gk.Plain("two"))
	gk.Table("no func any",
		gk.Entry("one", 1, 2),
		gk.Entry("two", 2, 2))
}
