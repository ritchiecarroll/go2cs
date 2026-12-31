// A method value of a pointer receiver that is kept in a variable or a field, f := t.Ptr, is a lambda in the C#, and Go has
// no frame there: runtime.Callers does not see it, its name is Go's, main.(*T).Ptr-fm, and two values of one method are
// one function. zap's NewStdLog keeps logger.Info this way, and its log lines named a function of package log.
package main

import (
	"fmt"
	"log"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

func frames(skip int) string {
	pc := make([]uintptr, 20)
	fs := runtime.CallersFrames(pc[:runtime.Callers(skip+2, pc)])
	var s []string
	for {
		f, more := fs.Next()
		if strings.HasPrefix(f.Function, "runtime.") {
			break
		}
		s = append(s, fmt.Sprintf("%s:%s:%d", f.Function, filepath.Base(f.File), f.Line))
		if !more {
			break
		}
	}
	return strings.Join(s, " < ")
}

type T struct{ n int }

func (t *T) Ptr(a int)        { t.n += a; fmt.Println("  ", t.n, frames(0)) }
func (t *T) Var(a ...int)     { t.n += len(a); fmt.Println("  ", t.n, frames(0)) }
func (t *T) None()            { t.n++; fmt.Println("  ", t.n, frames(0)) }
func (t *T) Ret(a, b int) int { fmt.Println("  ", frames(0)); return t.n + a + b }
func (t T) Val(a int)         { fmt.Println("  ", t.n+a, frames(0)) }

// Line is what zap's Logger.Info is to its standard logger: a method with "..." that finds the caller of log.Print by a
// fixed number of frames, Line, Write, output and Print.
func (t *T) Line(msg string, _ ...int) {
	if _, file, line, ok := runtime.Caller(4); ok && t != quiet {
		fmt.Println("  ", strings.TrimSpace(msg), filepath.Base(file), line)
	}
}

var quiet = &T{}

type writer struct{ f func(string, ...int) }

func (w *writer) Write(p []byte) (int, error) { w.f(string(p)); return len(p), nil }

type I interface{ Ptr(int) }

type Outer struct {
	*T
	in struct{ T }
}

type G[E any] struct{ e E }

func (g *G[E]) Set(e E) { g.e = e; fmt.Println("  ", g.e, frames(0)) }
func (g G[E]) Get(e E)  { fmt.Println("  ", e, frames(0)) }

type holder struct {
	f    func(int)
	none func()
}

func call(f func(int)) { f(1) }

func name(f any) string { return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name() }

func main() {
	t := &T{}
	fmt.Println("variable")
	f := t.Ptr
	f(1)
	call(f)
	fmt.Println("variable, ...")
	v := t.Var
	v(1, 2)
	v()
	fmt.Println("no parameter")
	n := t.None
	n()
	fmt.Println("result")
	r := t.Ret
	fmt.Println("  ", r(1, 2))
	fmt.Println("field")
	h := holder{}
	h.f = t.Ptr
	h.none = t.None
	h.f(1)
	h.none()
	h2 := holder{f: t.Ptr, none: t.None}
	h2.f(1)
	h2.none()
	fmt.Println("var declaration")
	var d func(int) = t.Ptr
	d(1)
	fmt.Println("argument")
	call(t.Ptr)
	fmt.Println("addressable value")
	var w T
	wf := w.Ptr
	wf(1)
	fmt.Println("value receiver")
	vf := t.Val
	vf(1)
	fmt.Println("interface")
	var i I = t
	ifn := i.Ptr
	ifn(1)
	call(i.Ptr)
	fmt.Println("promoted")
	o := Outer{T: t}
	of := o.Ptr
	of(1)
	oi := o.in.Ptr
	oi(1)
	po := &o
	pf := po.Ptr
	pf(1)
	fmt.Println("generic")
	g := &G[string]{}
	gs := g.Set
	gs("x")
	gg := g.Get
	gg("y")
	fmt.Println("a writer that counts frames")
	w1 := (&T{}).Line
	log.New(&writer{w1}, "", 0).Print("entry")
	for i := 0; i < 200; i++ {
		log.New(&writer{quiet.Line}, "", 0).Print("warm")
	}
	log.New(&writer{w1}, "", 0).Print("entry")
	fmt.Println("names")
	for _, x := range []any{f, v, n, r, d, wf, vf, ifn, of, oi, pf, gs, gg} {
		fmt.Println("  ", name(x))
	}
	f2 := t.Ptr
	fmt.Println("one number", reflect.ValueOf(f).Pointer() == reflect.ValueOf(f2).Pointer(), reflect.ValueOf(f).Pointer() == reflect.ValueOf(n).Pointer())
}
