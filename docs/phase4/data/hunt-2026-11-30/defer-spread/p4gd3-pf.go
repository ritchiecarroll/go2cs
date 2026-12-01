package main

import (
	"fmt"
	"sync"
)

func f1(s string, xs ...int) { fmt.Println("f1", s, xs) }
func f2(s string, xs ...int) { fmt.Println("f2", s, xs) }
func w1(s string, wg *sync.WaitGroup) {
	fmt.Println("w1", s)
	wg.Done()
}
func w2(s string, wg *sync.WaitGroup) {
	fmt.Println("w2", s)
	wg.Done()
}

func paramPlain(f func(string, ...int)) {
	defer f("param plain", 1)
	f = f2
}

func paramNoWrite(f func(string, ...int)) {
	defer f("param never written", 1)
}

func paramGo(w func(string, *sync.WaitGroup)) {
	var wg sync.WaitGroup
	wg.Add(1)
	go w("param go", &wg)
	w = w2
	wg.Wait()
}

func named() (f func(string, ...int)) {
	f = f1
	defer f("named result", 1)
	f = f2
	return
}

func plainLocal(xs []int) {
	g := f1
	defer g("plain local", xs...)
	g = f2
}

func addrLocal() {
	f := f1
	p := &f
	defer f("address-taken local", 1)
	*p = f2
}

func closureWritten() {
	f := f1
	defer f("local a literal writes", 1)
	func() { f = f2 }()
}

func closureRead() {
	f := f1
	show := func() { f("read by literal", 0) }
	defer f("local a literal reads", 1)
	f = f2
	show()
}

func rangeVar() {
	for _, fn := range []func(string, ...int){f1, f2} {
		defer fn("range var", 1)
	}
}

func inLiteral(xs []int) {
	f := f1
	func() {
		defer f("literal defers outer local", xs...)
		f = f2
	}()
}

func main() {
	paramPlain(f1)
	paramNoWrite(f1)
	paramGo(w1)
	named()
	plainLocal([]int{1})
	addrLocal()
	closureWritten()
	closureRead()
	rangeVar()
	inLiteral([]int{1})
}
