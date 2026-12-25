package main

import (
	"fmt"
	ginkgo "github.com/onsi/ginkgo/v2"
)

type t struct{}

func (t) Fail() {}

var seen []string

var _ = ginkgo.Describe("sum", func() {
	var n int
	ginkgo.BeforeEach(func() { n = 1 })
	ginkgo.It("adds", func() { n++; seen = append(seen, fmt.Sprint("adds ", n)) })
	ginkgo.It("doubles", func() { n *= 4; seen = append(seen, fmt.Sprint("doubles ", n)) })
})

func main() {
	ok := ginkgo.RunSpecs(t{}, "suite")
	fmt.Println("RESULT", ok, len(seen))
	a, b := 0, 0
	for _, s := range seen {
		if s == "adds 2" {
			a++
		}
		if s == "doubles 4" {
			b++
		}
	}
	fmt.Println("RESULT", a, b)
}
