package main

import (
	"fmt"
	"sync"
)

type name string
type num int
type fl float64
type flag bool

const greeting = "hi"
const typedName name = "typed"
const k = 3

type h struct{ log *[]string }

func (x h) say(n name)                       { *x.log = append(*x.log, "say "+string(n)) }
func (x h) many(ns ...name)                  { *x.log = append(*x.log, fmt.Sprint("many ", len(ns), ns)) }
func (x h) lead(n int, ns ...name)           { *x.log = append(*x.log, fmt.Sprint("lead ", n, len(ns), ns)) }
func (x h) add(n num)                        { *x.log = append(*x.log, fmt.Sprint("add ", n)) }
func (x h) scale(f fl)                       { *x.log = append(*x.log, fmt.Sprint("scale ", f)) }
func (x h) mix(n name, c num, f fl, b flag)  { *x.log = append(*x.log, fmt.Sprint("mix ", n, c, f, b)) }
func (x *h) psay(n name, c num)              { *x.log = append(*x.log, fmt.Sprint("psay ", n, c)) }
func free(log *[]string, n name, ns ...name) { *log = append(*log, fmt.Sprint("free ", n, ns)) }

func deferred() (log []string) {
	x := h{&log}
	defer x.say("a" + "b")
	defer x.say(greeting)
	defer x.say(greeting + "!")
	defer x.say(typedName)
	defer x.say("")
	defer x.many("a", "b"+"c", greeting, "", typedName)
	defer x.many("one")
	defer x.many("one", "two")
	defer x.lead(1, "p", "q"+"r", "")
	defer x.add(1 << 3)
	defer x.add(k)
	defer x.add(k*2 + 1)
	defer x.add('a')
	defer x.add(-k)
	defer x.scale(1 << 2)
	defer x.scale(k / 2)
	defer x.scale(3 / 2.0)
	defer x.mix("m"+"n", k+1, 1.5*2, k > 2)
	defer x.psay(greeting, k)
	defer free(&log, "f"+"g", "h", "i"+"j")
	return
}

func direct() (log []string) {
	x := h{&log}
	x.many("a", "b", "c"+"d", "")
	x.many("a"+"b", "c")
	x.lead(2, "x", "y", "z"+"w")
	free(&log, "f", "g", "h"+"i")
	func(s name, n int) { log = append(log, fmt.Sprint("lit ", s, n)) }("a"+"b", 2)
	func(ns ...name) { log = append(log, fmt.Sprint("litv ", ns)) }("x", "y"+"z", greeting)
	func(s name, t name) { log = append(log, fmt.Sprint("lit2 ", s, t)) }("", "q")
	var t [2]name = [2]name{"a" + "b", "c"}
	pair := func() (name, name) { return "r" + "s", "t" }
	a, b := pair()
	log = append(log, fmt.Sprint(t, a, b))
	return
}

func spawned() []string {
	var log []string
	var wg sync.WaitGroup
	x := h{&log}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer x.many("g", "o"+"!")
		defer x.add(k << 1)
	}()
	wg.Wait()
	return log
}

func main() {
	for _, f := range []func() []string{deferred, direct, spawned} {
		for _, l := range f() {
			fmt.Println(l)
		}
	}
}
