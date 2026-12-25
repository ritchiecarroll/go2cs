package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"

	"pdprobe/alias"
	"pdprobe/dot"
	"pdprobe/gen"
	"pdprobe/kinds"
	"pdprobe/lib"
	"pdprobe/locals"
	"pdprobe/other"
)

type Handler func(string) string

func (h Handler) Invoke(s string) string { return "[" + h(s) + "]" }
func (h Handler) Clone() Handler         { return h }
func (h Handler) Method() string         { return "method" }
func (h Handler) Equals(o string) bool   { return h("") == o }
func (h Handler) GetHashCode() int       { return 77 }
func (h Handler) GetType() string        { return "type" }
func (h Handler) ToString() string       { return "tostring" }
func (h Handler) Finalize() string       { return "final" }
func (h Handler) String() string         { return "stringer" }
func (h Handler) Plain() string          { return where() }
func (h *Handler) Target(s string)       { old := *h; *h = func(x string) string { return s + old(x) } }

type Obj struct{ n int }

func (o Obj) Invoke(s string) string  { return fmt.Sprint(s, o.n, where()) }
func (o *Obj) Target() int            { o.n++; return o.n }
func (o Obj) Method() string          { return "obj method" }
func (o Obj) Clone() Obj              { return Obj{o.n + 1} }

type fieldy struct {
	Invoke func(string) string
	Target int
}
type wrap struct {
	Handler
	*Obj2
}
type Obj2 struct{ k int }

func (o *Obj2) Remove() int { return o.k }

type counter func() int

func (c counter) Invoke() string { return where() }

func where() string {
	pc, _, _, _ := runtime.Caller(1)
	n := runtime.FuncForPC(pc).Name()
	return n[strings.LastIndex(n, "/")+1:]
}

func names(v any) string {
	t := reflect.TypeOf(v)
	var s []string
	for i := 0; i < t.NumMethod(); i++ {
		s = append(s, t.Method(i).Name)
	}
	return t.String() + " " + strings.Join(s, ",")
}

func useAll[T lib.Invoker](t T, s string) string { return t.Invoke(s) }
type shout Handler

func (s shout) Invoke(x string) string { return strings.ToUpper(Handler(s).Invoke(x)) }

func reflection() {
	h := Handler(func(s string) string { return s + s })
	fmt.Println(names(h))
	fmt.Println(names(&h))
	fmt.Println(names(lib.Handler(nil)), names(&Obj{}), names(wrap{}))
	v := reflect.ValueOf(h)
	fmt.Println(v.MethodByName("Invoke").Call([]reflect.Value{reflect.ValueOf("a")})[0], v.MethodByName("ΔInvoke").IsValid(), v.Call([]reflect.Value{reflect.ValueOf("b")})[0])
	m, ok := v.Type().MethodByName("Method")
	fmt.Println(m.Name, ok, m.Type, m.Func.Call([]reflect.Value{v})[0])
	it := reflect.TypeOf((*lib.Invoker)(nil)).Elem()
	fmt.Println(it.Method(0).Name, v.Type().Implements(it), reflect.TypeOf(wrap{}).Implements(it), reflect.TypeOf(fieldy{}).Implements(it), reflect.TypeOf(fieldy{}).Field(0).Name)
	w := reflect.ValueOf(wrap{Handler: h, Obj2: &Obj2{4}})
	fmt.Println(w.MethodByName("Invoke").Call([]reflect.Value{reflect.ValueOf("c")})[0], w.MethodByName("Remove").Call(nil)[0])
	fmt.Println(reflect.ValueOf(&h).MethodByName("Target").IsValid(), v.MethodByName("Target").IsValid())
}

func main() {
	h := Handler(func(s string) string { return s + s })
	fmt.Println(h.Invoke("a"), h.Clone()("b"), h.Method(), h.Equals(""), h.GetHashCode(), h.GetType(), h.ToString(), h.Finalize(), h)
	h.Target("t")
	(&h).Target("u")
	fmt.Println(h("v"), h.Plain(), counter(nil).Invoke())
	fmt.Println(useAll(Obj{1}, "o"), shout(h).Invoke("s"))
	o := &Obj{5}
	fmt.Println(o.Invoke("x"), o.Target(), o.Method(), o.Clone(), fieldy{Invoke: h.Invoke, Target: 3}.Invoke("f"))
	var wg sync.WaitGroup
	wg.Add(3)
	c := make(chan string, 3)
	go func() { defer wg.Done(); c <- h.Invoke("1") }()
	go gi(h).Invoke(&wg, c, "2")
	g := gi(h).Invoke
	go g(&wg, c, "2")
	wg.Wait()
	close(c)
	n := 0
	for s := range c {
		n += len(s)
	}
	fmt.Println(n)
	fs := map[string]func(string) string{"i": h.Invoke, "h": h, "e": func(s string) string { return Handler.Invoke(h, s) }}
	fmt.Println(fs["i"]("1"), fs["h"]("2"), fs["e"]("3"))
	var iv lib.Invoker = &wrap{Handler: h, Obj2: &Obj2{}}
	fmt.Println(iv.Invoke("w"), wrap{Handler: h}.Handler.Method())
	func() {
		defer func() { fmt.Println("rec", recover()) }()
		var z Handler
		fmt.Println(z.Method(), z.Clone() == nil)
		z.Invoke("nil")
	}()
	fmt.Println(lib.Plain(func(i int) int { return i + 3 }).Twice(1))
	reflection()
	kinds.Run()
	alias.Run()
	locals.Run()
	dot.Run()
	gen.Run()
	other.Run()
}

type gi Handler

func (g gi) Invoke(wg *sync.WaitGroup, c chan string, s string) { defer wg.Done(); c <- g(s) }
