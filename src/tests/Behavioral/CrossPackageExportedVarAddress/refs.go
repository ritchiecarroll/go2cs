package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"sync"
	"unicode"
	"unsafe"

	. "go/xpkgvar"
	lib "go/xpkgvar"
)

// The address of another package's variable whose type is a pointer or an interface: the variable itself, as for the value
// kinds in main.go. A write through the pointer went to a copy up to go2cs 1.26.12.1.

type slot struct {
	name string
	at   *error
}

// A package-level pointer to another package's variable.
var held = &lib.Err

func store[T any](p *T, v T)  { *p = v }
func exchange[T any](p, q *T) { *p, *q = *q, *p }

func references() {
	p := &lib.Err
	*p = errors.New("second")
	text, n := lib.State()
	fmt.Println("an error:", lib.Err, text, n, p == &lib.Err, p == held)

	q := &lib.Ptr
	*q = &lib.Node{N: 2}
	(*q).N++
	_, n = lib.State()
	fmt.Println("a pointer:", lib.Ptr.N, n, *q == lib.Ptr)

	store(&lib.NoErr, io.ErrNoProgress)
	store(&lib.NoPtr, &lib.Node{N: 4})
	store(&lib.Any, any("any"))
	store(&lib.Iface, lib.Namer(nil))
	fmt.Println("nil and not:", lib.NoErr, lib.NoPtr.N, lib.Any, lib.Iface == nil)

	lib.Err = errors.New("third")
	fmt.Println("read:", *p, *held)

	// Built on first read, and a variable whose own package takes its address too.
	r := &lib.Lazy
	*r = &lib.Node{N: 41}
	*(&lib.Own) = &lib.Node{N: 5}
	fmt.Println("lazy, own:", lib.Lazy.N, lib.Own.N, lib.SameOwn(&lib.Own))

	// Through a dot import: the same variables, the same pointers.
	*(&Err) = errors.New("dot")
	*(&Own) = &Node{N: 6}
	fmt.Println("dot import:", lib.Err, Own.N, &Err == p, &Own == &lib.Own, lib.SameOwn(&Own))

	slots := []slot{{"a", &lib.Err}, {"b", &lib.NoErr}}
	*slots[0].at = errors.New("slot")
	kept := map[*error]string{&lib.Err: "err", &lib.NoErr: "no"}
	fmt.Println("held:", lib.Err, kept[p], kept[&NoErr], len(kept))

	exchange(&lib.Err, &lib.NoErr)
	fmt.Println("exchange:", lib.Err, lib.NoErr)

	v := reflect.ValueOf(&lib.Err).Elem()
	v.Set(reflect.ValueOf(errors.New("reflect")))
	fmt.Println("reflect, unsafe:", lib.Err, v.CanSet(), unsafe.Pointer(p) == unsafe.Pointer(&lib.Err))

	var wg sync.WaitGroup
	same := make([]bool, 8)
	for i := range same {
		wg.Add(1)
		go func() {
			defer wg.Done()
			same[i] = &lib.Any == &Any
		}()
	}
	wg.Wait()
	fmt.Println("goroutines:", same)

	// The standard library's own: an error, a table built on first read, and a variable its package keeps elsewhere.
	eof, letter, rate := io.EOF, unicode.Letter, runtime.MemProfileRate
	*(&io.EOF) = io.ErrClosedPipe
	*(&unicode.Letter) = unicode.Digit
	*(&runtime.MemProfileRate) = 4096
	fmt.Println("library:", io.EOF, unicode.Letter == unicode.Digit, runtime.MemProfileRate)
	io.EOF, unicode.Letter, runtime.MemProfileRate = eof, letter, rate
	fmt.Println(*(&io.EOF), *(&unicode.Letter) == unicode.L)

	func(e *error) { fmt.Println("argument:", *e) }(&lib.NoErr)
}
