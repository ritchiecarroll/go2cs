package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"text/template"

	"pe/imp"
	"pe/lib"
)

type H func(string) string

func (h H) Invoke(s string) string { return "[" + h(s) + "]" + where() }
func (h H) Method() string         { return where() }
func (h H) ToString() string       { return where() }
func (h H) Plain() string          { return where() }
func (h *H) Target() string        { return where() }
func (h H) Clone() func() string   { return func() string { return where() } }

type S struct{ n int }

func (s S) ToString() string { return where() }
func (s S) Invoke() string   { return where() }

type E func() string

func (e E) Error() string        { return "E:" + e() }
func (e E) Unwrap() error        { return os.ErrNotExist }
func (e E) Is(t error) bool      { return t == os.ErrClosed }
func (e E) Remove() string       { return "rm" }
func (e E) Format(f fmt.State, c rune) { fmt.Fprint(f, "fmt-", string(c)) }

func short(n string) string { return n[strings.LastIndex(n, "/")+1:] }
func where() string {
	pc, _, _, _ := runtime.Caller(1)
	return short(runtime.FuncForPC(pc).Name())
}

type boom func()

func (b boom) Invoke() { b() }

func frames() (r []string) {
	pcs := make([]uintptr, 10)
	n := runtime.Callers(1, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fr.Next()
		if strings.HasPrefix(f.Function, "main.") {
			r = append(r, short(f.Function))
		}
		if !more {
			return
		}
	}
}

type walker func()

func (w walker) DynamicInvoke() []string { return frames() }

func main() {
	h := H(func(s string) string { return s })
	fmt.Println("invoke", h.Invoke("a"))
	fmt.Println("method", h.Method(), h.Plain(), h.Target())
	fmt.Println("tostring", h.ToString(), S{}.ToString(), S{}.Invoke())
	fmt.Println("closure", h.Clone()())
	fmt.Println("frames", walker(nil).DynamicInvoke())
	fmt.Println("values", short(runtime.FuncForPC(reflect.ValueOf(h.Invoke).Pointer()).Name()), short(runtime.FuncForPC(reflect.ValueOf(H.Invoke).Pointer()).Name()), short(runtime.FuncForPC(reflect.ValueOf(h.Plain).Pointer()).Name()))
	fmt.Println("dynamic", lib.Try(h), lib.Try(S{}), lib.Try(imp.Runner(nil)), lib.Try(func() {}))
	t := template.Must(template.New("t").Parse("{{.H.Method}} {{.S.ToString}} {{.S.Invoke}}\n"))
	fmt.Println("template", t.Execute(os.Stdout, map[string]any{"H": h, "S": S{}}))
	var e error = E(func() string { return "x" })
	fmt.Println("errors", errors.Is(e, os.ErrNotExist), errors.Is(e, os.ErrClosed), e.Error(), e, E(nil).Remove())
	fmt.Println(imp.Guard(func() { panic("p") }), imp.Runner(nil).Target())
	if len(os.Args) > 1 {
		boom(func() { panic("trace") }).Invoke()
	}
}
