package main

import "fmt"

type action func(a, b int) bool

type shower interface{ show(a, b int) bool }

type item struct{ name string }

func (i *item) show(a, b int) bool { fmt.Println(i.name, a, b); return true }
func (i item) value(a, b int) bool { fmt.Println(i.name, a, b); return true }

type holder struct {
	run   action
	runs  []action
	named map[string]action
	it    shower
	its   []shower
	ptr   *item
	val   item
	deep  struct{ run action }
}

var (
	h   *holder
	key = []byte("k")
)

func act(name string) action {
	return func(a, b int) bool { fmt.Println(name, a, b); return true }
}

func set(name string) {
	if h == nil {
		h = &holder{runs: make([]action, 1), named: map[string]action{}, its: make([]shower, 1)}
	}
	h.run, h.runs[0], h.named["k"], h.deep.run = act(name), act(name), act(name), act(name)
	h.it, h.its[0], h.ptr, h.val = &item{name}, &item{name}, &item{name}, item{name}
}

func get() *holder      { fmt.Print("get "); return h }
func runs() []action    { fmt.Print("runs "); return h.runs }
func at(i int) int      { fmt.Print("at "); return i }
func one() int          { fmt.Print("one "); set("new"); return 1 }
func two() (int, int)   { fmt.Print("two "); set("new"); return 1, 2 }
func pair(a, b int) int { return a + b }

var ready = func() bool { set("old"); return true }()
var first = get().runs[0](two())

// A func value or an interface receiver that runs a call is read at its place, before the arguments, as gc reads it.
// Any other receiver is read after them: only the calls in it run first.
func main() {
	fmt.Println(ready, first)

	for i, f := range []func(){
		func() { runs()[0](two()) },
		func() { runs()[0](one(), 2) },
		func() { h.runs[at(0)](two()) },
		func() { h.runs[at(1)-1](one(), 2) },
		func() { h.runs[len(h.runs)-1](two()) },
		func() { h.runs[len(h.runs)-1](one(), 2) },
		func() { h.named[string(key)](two()) },
		func() { h.named[string(key)](one(), 2) },
		func() { get().run(two()) },
		func() { get().run(one(), 2) },
		func() { (*get()).run(two()) },
		func() { (*get()).run(one(), 2) },
		func() { get().deep.run(two()) },
		func() { get().deep.run(one(), 2) },
		func() { get().it.show(two()) },
		func() { get().it.show(one(), 2) },
		func() { h.its[at(0)].show(two()) },
		func() { get().ptr.show(two()) },
		func() { get().ptr.show(one(), 2) },
		func() { get().val.show(two()) },
		func() { get().val.value(two()) },
		func() { get().val.value(one(), 2) },
		func() { h.runs[0](two()) },
		func() { h.ptr.show(two()) },
		func() { fmt.Println(h != nil && get().runs[0](two())) },
		func() { fmt.Println(h == nil || get().it.show(two()) && get().ptr.show(two())) },
		func() { x := pair(at(1), at(2)) == 3 && runs()[at(0)](two()); fmt.Println(x) },
		func() { fmt.Println(at(5), runs()[0](two()), at(6)) },
		func() {
			for n := 0; n < 2 && get().run(two()); n++ {
				set("old")
			}
		},
		func() { defer get().runs[0](two()); fmt.Println("body") },
		func() { defer runs()[at(0)](one(), 2); fmt.Println("body") },
		func() {
			switch {
			case get().runs[0](two()):
				fmt.Println("case")
			}
		},
		func() { try(func() { runs()[at(3)](two()) }) },
	} {
		set("old")
		fmt.Print(i, " ")
		f()
	}
}

func try(f func()) {
	defer func() { fmt.Println(recover()) }()
	f()
}
