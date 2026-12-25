package main

import "fmt"

type hdr struct{ a [4]int }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
	fmt.Println(name, "ok")
}

func (h *hdr) n() int { return len(h.a) }
func (h *hdr) r() (n int) {
	for i := range h.a {
		n += i
	}
	return
}
func param(h *hdr) int { return len(h.a) + cap(h.a) }

func main() {
	var h *hdr
	var s []int
	try("conv", func() { fmt.Println(len([4]int(s))) })
	try("range conv", func() { for range [4]int(s) { } })
	try("recv", func() { fmt.Println(h.n()) })
	try("recv range", func() { fmt.Println(h.r()) })
	try("param", func() { fmt.Println(param(h)) })
	z := 0
	var m [2][3]int
	try("div", func() { fmt.Println(len(m[1/z])) })
	try("cmp", func() { fmt.Println(len(h.a) == 4, h != nil && len(h.a) > 2) })
}
