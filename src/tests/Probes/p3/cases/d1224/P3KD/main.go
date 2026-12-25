package main

import (
	"fmt"
	"sync"
)

type flag bool
type flag2 flag
type F = flag

const on flag = true
const untyped = true

type holder struct {
	name string
	log  *[]string
}

func (h holder) set(f flag)          { *h.log = append(*h.log, fmt.Sprint(h.name, " set ", f)) }
func (h *holder) pset(f flag)        { *h.log = append(*h.log, fmt.Sprint(h.name, " pset ", f)) }
func (h holder) all(fs ...flag)      { *h.log = append(*h.log, fmt.Sprint(h.name, " all ", fs)) }
func (h holder) two(f flag2, g F)    { *h.log = append(*h.log, fmt.Sprint(h.name, " two ", f, g)) }
func (h holder) mixed(n int, f flag) { *h.log = append(*h.log, fmt.Sprint(h.name, " mixed ", n, f)) }
func (h holder) plain(b bool)        { *h.log = append(*h.log, fmt.Sprint(h.name, " plain ", b)) }

type setter interface{ set(flag) }

type gen[T any] struct{ log *[]string }

func (g gen[T]) set(v T, f flag) { *g.log = append(*g.log, fmt.Sprint("gen ", v, f)) }

func setFlag(log *[]string, f flag) { *log = append(*log, fmt.Sprint("func ", f)) }

func run(n int) (log []string) {
	h := holder{"h", &log}
	var i setter = h
	var typed flag = n > 2
	ok := n > 0
	defer h.set(false)
	defer h.set(n > 1)
	defer h.set(!(n > 1))
	defer h.set(n > 1 && n < 5 || untyped)
	defer h.set(on)
	defer h.set(typed)
	defer h.set(flag(ok))
	defer h.pset(n == 3)
	defer h.all(true, n > 1, !untyped, typed)
	defer h.all()
	defer h.two(n != 0, n > 9)
	defer h.mixed(n+1, n >= 3)
	defer h.plain(n > 1)
	defer i.set(n < 1)
	defer setFlag(&log, n%2 == 1)
	defer gen[string]{&log}.set("s", n > 1)
	m := h.set
	defer m(n == 3)
	defer func(f flag) { log = append(log, fmt.Sprint("lit ", f)) }(n > 1)
	n = 0
	typed = false
	return
}

func spawn(n int) []string {
	var log []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	h := holder{"g", &log}
	wg.Add(1)
	go func() {
		defer wg.Done()
		mu.Lock()
		defer mu.Unlock()
		defer h.set(n > 1)
	}()
	wg.Wait()
	return log
}

func main() {
	for _, l := range run(3) {
		fmt.Println(l)
	}
	for _, l := range spawn(2) {
		fmt.Println(l)
	}
}
