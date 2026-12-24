package main

import (
	"fmt"
	"runtime"
)

// What a recovery handler reads of the panic it stopped: runtime.Callers names the runtime function that raised each kind of
// runtime error, then the panicking functions with the lines they stopped at, and a printed stack holds them after `panic(...)`,
// between the deferred function and the function that deferred it. A web framework's recoverer logs one or the other. Lines
// are printed for this program's own frames; the runtime's differ between platforms.
type (
	pnode struct {
		n    int
		next *pnode
	}
	pname  string
	pcode  int32
	pshape interface{ Area() int }
)

func pdigits(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return pdigits(n/10) + string(rune('0'+n%10))
}

func pcallers(skip int) (out string) {
	pcs := make([]uintptr, 64)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(skip+2, pcs)])
	for {
		f, more := frames.Next()
		if len(f.Function) > 5 && f.Function[:5] == "main." {
			out += " " + f.Function[5:] + ":" + pdigits(f.Line)
		} else if len(f.Function) > 8 && f.Function[:8] == "runtime." && f.Function != "runtime.main" && f.Function != "runtime.goexit" {
			out += " " + f.Function[8:]
		}
		if !more {
			return out
		}
	}
}

// pprinted is the function names and the lines of a printed stack, from the caller's frame down.
func pprinted() (out string) {
	text := stackText()
	line, name := "", ""
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			line += string(text[i])
			continue
		}
		if len(line) > 0 && line[0] == '\t' && name != "" {
			from, to := 0, len(line)
			for j := range len(line) {
				if line[j] == ':' {
					from = j
				} else if line[j] == ' ' && to == len(line) && from > 0 {
					to = j
				}
			}
			out += " " + name + line[from:to]
		} else if len(line) > 5 && line[:5] == "main." && !hasSub(line, "main.stackText(") && !hasSub(line, "main.pprinted(") {
			name = line[5:]
			for j := len(name) - 1; j > 0; j-- {
				if name[j] == '(' {
					name = name[:j]
					break
				}
			}
			line = ""
			continue
		} else if len(line) > 6 && line[:6] == "panic(" {
			out += " panic"
		}
		line, name = "", ""
	}
	return out
}

func pshow(what string, r any) {
	fmt.Println(what+":", r)
	fmt.Println("  callers:" + pcallers(1))
	fmt.Println("  printed:" + pprinted())
}

func pkind(what string, f func()) {
	defer func() { pshow(what, recover()) }()
	f()
}

func (p *pnode) pwalk(depth int) int {
	if depth == 0 {
		return []int{1}[p.n]
	}
	return p.pwalk(depth - 1)
}

func pset[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

func ptwice() {
	defer func() { pshow("second panic", recover()) }()
	defer func() {
		var s []int
		_ = s[3]
	}()
	panic("first")
}

func pagain() {
	defer func() { pshow("raised again", recover()) }()
	defer func() {
		r := recover()
		pshow("recovered first", r)
		panic(r)
	}()
	(&pnode{n: 5}).pwalk(2)
}

func pstill() {
	defer func() { recover() }()
	defer pshow("not recovered yet", nil)
	var x any = 1.5
	_ = x.(pshape)
}

func pafter() {
	func() {
		defer func() { recover() }()
		var c chan int
		close(c)
	}()
	pshow("after the recovery", nil)
	defer func() { pshow("no panic", recover()) }()
}

func phelper(r any) {
	if r != nil {
		pshow("in a helper", r)
	}
}

func pviaHelper() {
	defer func() { phelper(recover()) }()
	(&pnode{}).next.n++
}

func (p *pnode) prec() { pshow("in a method", recover()) }

func pmethod() {
	p := &pnode{n: 7}
	defer p.prec()
	p.pwalk(1)
}

func panicFrames() {
	s, a, str := []int{1, 2}, [3]int{}, "abc"
	n, neg := 5, -1
	var x, nx any = 1, nil
	var e, ne error = fmt.Errorf("x"), nil

	pkind("index", func() { fmt.Println(s[n]) })
	pkind("negative index", func() { s[neg] = 1 })
	pkind("array index", func() { fmt.Println(a[n]) })
	pkind("string index", func() { fmt.Println(str[n]) })
	pkind("slice bound", func() { fmt.Println(s[:n]) })
	pkind("slice order", func() { fmt.Println(s[n-3 : n-4]) })
	pkind("string bound", func() { fmt.Println(str[n:]) })
	pkind("slice to array", func() { fmt.Println([3]int(s)) })
	pkind("shift", func() { fmt.Println(1 << neg) })
	pkind("assertion", func() { fmt.Println(x.(string)) })
	pkind("assertion of nil", func() { fmt.Println(nx.(string)) })
	pkind("assertion of an error", func() { fmt.Println(e.(*pfail)) })
	pkind("assertion to an interface", func() { fmt.Println(x.(pshape)) })
	pkind("nil to an interface", func() { fmt.Println(ne.(pshape)) })
	pkind("map of strings", func() { var m map[pname]int; m["a"] = 1 })
	pkind("map of ints", func() { var m map[int]string; m[1] += "a" })
	pkind("map of codes", func() { var m map[pcode]bool; m[1] = true })
	pkind("map of pointers", func() { var m map[*int]int; m[&n] = 1 })
	pkind("map of floats", func() { var m map[float64]int; m[1] = 1 })
	pkind("map of any", func() { var m map[any]int; m[1] = 1 })
	pkind("generic map", func() { pset(nil, "k", 1) })
	pkind("close", func() { c := make(chan int); close(c); close(c) })
	pkind("close of nil", func() { var c chan int; close(c) })
	pkind("send", func() { c := make(chan int); close(c); c <- 1 })
	pkind("make", func() { fmt.Println(len(make([]int, neg))) })
	pkind("make a capacity", func() { fmt.Println(len(make([]int, 1, neg))) })
	pkind("make a channel", func() { fmt.Println(len(make(chan int, neg))) })
	pkind("nil pointer", func() { var p *pnode; fmt.Println(p.next) })
	pkind("division", func() { fmt.Println(n / (neg + 1)) })
	pkind("explicit", func() { panic(e) })
	pkind("three calls down", func() { (&pnode{n: 9}).pwalk(3) })
	ptwice()
	pagain()
	pstill()
	pafter()
	pviaHelper()
	pmethod()
	done := make(chan bool)
	go func() {
		defer close(done)
		pagain()
	}()
	<-done
}

type pfail struct{}

func (*pfail) Error() string { return "fail" }
