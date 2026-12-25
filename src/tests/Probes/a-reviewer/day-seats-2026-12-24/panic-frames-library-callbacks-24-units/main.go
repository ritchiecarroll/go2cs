// More of what a handler sees during a panic: the panic goes past deferred calls that ask the stack themselves, past
// library functions that take a callback, through reflect, interfaces, method values and goroutines, through many
// deferring functions, and through handlers that wrap the value and panic again. Only the functions of this file are
// listed, with their lines, so that the library's own frames do not count. One line a unit.
package main

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

var unit int

func show(label string, f func() string) {
	unit++
	fmt.Printf("%03d %s: %s\n", unit, label, f())
}

func base(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}

// where lists the functions of this file on the stack of its caller, with their lines, and counts the others between.
func where() string {
	pcs := make([]uintptr, 256)
	n := runtime.Callers(2, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	var parts []string
	for {
		f, more := fr.Next()
		if base(f.File) == "main.go" {
			parts = append(parts, strings.TrimPrefix(f.Function, "main.")+":"+strconv.Itoa(f.Line))
		} else if f.Function == "runtime.gopanic" {
			parts = append(parts, "PANIC")
		}
		if !more {
			break
		}
	}
	return strings.Join(parts, " < ")
}

func val(r any) string {
	switch v := r.(type) {
	case nil:
		return "nil"
	case error:
		return "error(" + v.Error() + ")"
	}
	return fmt.Sprint(r)
}

func handle(f func()) (out string) {
	defer func() {
		r := recover()
		out = val(r) + " | " + where()
	}()
	f()
	return "no panic"
}

var arr = []int{1, 2, 3}
var five = 5

func boom()  { panic("boom") }
func index() { _ = arr[five] }

var seen []string

func logging(f func()) {
	defer func() { seen = append(seen, where()) }()
	f()
}

func logging2(f func()) {
	defer func() { seen = append(seen, "second "+where()) }()
	defer func() { seen = append(seen, "first "+where()) }()
	logging(f)
}

func quiet(f func()) {
	var wg sync.WaitGroup
	wg.Add(1)
	defer wg.Done()
	f()
}

func deep(n int, f func()) int {
	defer func() {}()
	if n == 0 {
		f()
		return 0
	}
	return deep(n-1, f) + 1
}

func plainDeep(n int, f func()) int {
	if n == 0 {
		f()
		return 0
	}
	return plainDeep(n-1, f) + 1
}

func mixed(n int, f func()) int {
	if n == 0 {
		f()
		return 0
	}
	if n%2 == 0 {
		defer func() {}()
	}
	return mixed(n-1, f) + 1
}

func wrapAgain(level int, f func()) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Errorf("level %d: %v", level, r))
		}
	}()
	if level == 0 {
		f()
		return
	}
	wrapAgain(level-1, f)
}

func swallowInside(f func()) {
	defer func() {
		func() {
			defer func() { recover() }()
			panic("inner, recovered inside the deferred call")
		}()
	}()
	f()
}

type doer interface{ Do(f func()) }
type impl struct{ n int }

func (i impl) Do(f func()) {
	defer func() { _ = i.n }()
	f()
}

type pimpl struct{ n int }

func (p *pimpl) Do(f func()) {
	defer func() { p.n++ }()
	f()
}

func generic[T any](x T, f func()) T {
	defer func() { _ = x }()
	f()
	return x
}

func loopDefers(f func()) {
	for i := 0; i < 3; i++ {
		defer func() { _ = i }()
	}
	f()
}

func named(f func()) (n int, err error) {
	defer func() {
		if n == 0 {
			n = -1
		}
	}()
	f()
	return 1, nil
}

func twoHandlers(f func()) (out string) {
	defer func() { out += " | outer " + val(recover()) + " " + where() }()
	func() {
		defer func() { out = "inner " + val(recover()) + " " + where() }()
		quiet(f)
	}()
	quiet(index)
	return
}

func main() {
	show("past a deferred call that asks the stack and does not recover", func() string {
		seen = nil
		s := handle(func() { logging(boom) })
		return s + " || " + strings.Join(seen, " || ")
	})
	show("past three such deferred calls in two functions", func() string {
		seen = nil
		s := handle(func() { logging2(index) })
		return s + " || " + strings.Join(seen, " || ")
	})
	show("past defer wg.Done() twice and a logging one between", func() string {
		seen = nil
		s := handle(func() { quiet(func() { logging(func() { quiet(boom) }) }) })
		return s + " || " + strings.Join(seen, " || ")
	})
	show("40 deferring activations of one function", func() string { return handle(func() { deep(40, boom) }) })
	show("40 plain activations", func() string { return handle(func() { plainDeep(40, index) }) })
	show("12 activations, every second one deferring", func() string { return handle(func() { mixed(12, boom) }) })
	show("wrapped and raised again at four levels", func() string { return handle(func() { wrapAgain(3, boom) }) })
	show("wrapped and raised again, a runtime error", func() string { return handle(func() { wrapAgain(2, index) }) })
	show("a deferred call recovers a panic of its own on the way", func() string { return handle(func() { swallowInside(boom) }) })
	show("through an interface method with a value receiver", func() string {
		var d doer = impl{1}
		return handle(func() { d.Do(boom) })
	})
	show("through an interface method with a pointer receiver", func() string {
		var d doer = &pimpl{}
		return handle(func() { d.Do(index) })
	})
	show("through a method value and a func variable", func() string {
		m := (&pimpl{}).Do
		g := quiet
		return handle(func() { m(func() { g(boom) }) })
	})
	show("through generic functions of two shapes", func() string {
		return handle(func() { generic(1, func() { generic("s", func() { generic(impl{}, index) }) }) })
	})
	show("through deferred calls registered in a loop, and named results", func() string {
		return handle(func() { loopDefers(func() { named(boom) }) })
	})
	show("through reflect.Value.Call", func() string {
		return handle(func() { reflect.ValueOf(quiet).Call([]reflect.Value{reflect.ValueOf(boom)}) })
	})
	show("through sort.Slice's callback", func() string {
		return handle(func() {
			quiet(func() { sort.Slice([]int{3, 1, 2}, func(i, j int) bool { quiet(index); return i < j }) })
		})
	})
	show("through slices.SortFunc and strings.Map callbacks", func() string {
		a := handle(func() { slices.SortFunc([]int{2, 1}, func(x, y int) int { logging(boom); return x - y }) })
		b := handle(func() { quiet(func() { strings.Map(func(r rune) rune { quiet(index); return r }, "ab") }) })
		return a + " || " + b
	})
	show("through sync.Once.Do, and the Once is done after", func() string {
		var once sync.Once
		s := handle(func() { quiet(func() { once.Do(func() { quiet(boom) }) }) })
		ran := false
		once.Do(func() { ran = true })
		return s + " | ran again " + strconv.FormatBool(ran)
	})
	show("through a mutex held with defer, and a second panic under the same lock", func() string {
		var mu sync.Mutex
		with := func(f func()) {
			mu.Lock()
			defer mu.Unlock()
			f()
		}
		a := handle(func() { with(boom) })
		b := handle(func() { with(func() { with2 := func() { quiet(index) }; with2() }) })
		return a + " || " + b
	})
	show("two handlers in one function, the second panic after the first was recovered", func() string { return twoHandlers(boom) })
	show("a goroutine per panic, eight at once, each through deferring functions", func() string {
		res := make([]string, 8)
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if g%2 == 0 {
					res[g] = handle(func() { deep(g, boom) })
				} else {
					res[g] = handle(func() { quiet(func() { mixed(g, index) }) })
				}
			}()
		}
		wg.Wait()
		return strings.Join(res, " || ")
	})
	show("the handler passes the value to a function that panics with it again, three times over", func() string {
		var r any
		for i := 0; i < 3; i++ {
			func() {
				defer func() { r = recover() }()
				if r == nil {
					quiet(boom)
				}
				quiet(func() { panic(r) })
			}()
		}
		return val(r) + " | " + handle(func() { quiet(func() { panic(r) }) })
	})
	show("errors.Is through the wrapped panics, and the value of a runtime error", func() string {
		sentinel := errors.New("sentinel")
		var got any
		func() {
			defer func() { got = recover() }()
			wrapErr := func(f func()) {
				defer func() {
					if r := recover(); r != nil {
						panic(fmt.Errorf("wrapped: %w", r.(error)))
					}
				}()
				f()
			}
			wrapErr(func() { wrapErr(func() { quiet(func() { panic(sentinel) }) }) })
		}()
		var re runtime.Error
		var got2 any
		func() {
			defer func() { got2 = recover() }()
			deep(3, index)
		}()
		e2, _ := got2.(error)
		return fmt.Sprint(errors.Is(got.(error), sentinel), " ", got, " ", errors.As(e2, &re), " ", got2)
	})
	show("5,000 panics through 20 deferring functions, each list the same", func() string {
		first := ""
		same := 0
		for i := 0; i < 5000; i++ {
			s := handle(func() { deep(20, boom) })
			if i == 0 {
				first = s
			}
			if s == first {
				same++
			}
		}
		return strconv.Itoa(same) + " " + strconv.Itoa(strings.Count(first, "deep:"))
	})
}
