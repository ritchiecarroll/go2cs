// reflect.ValueOf(f).Pointer() is one number per function: the same whenever and wherever it is asked, so a program can
// compare two funcs by it and key a table on it. Under Native AOT each read gave a new number.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"FuncPointerIdentity/other"
)

type server struct{ name string }

func (s *server) Open() string  { return s.name + " open" }
func (s *server) Close() string { return s.name + " close" }
func (s server) Name() string   { return s.name }

type opener interface{ Open() string }

type handler func() string

func start() string { return "start" }
func stop() string  { return "stop" }

// begin has start's body: the two are one piece of machine code to a compiler that folds, and two functions to Go.
func begin() string { return "start" }

func same[T any](x T) T { return x }

// counter and adder are not inlined: Go gives each inlined copy of a literal a function of its own.
//
//go:noinline
func counter(n int) func() int { return func() int { n++; return n } }

//go:noinline
func adder() func(int) int { return func(x int) int { return x + 1 } }

func pc(f any) uintptr { return reflect.ValueOf(f).Pointer() }

func name(f any) string { return runtime.FuncForPC(pc(f)).Name() }

// word is the func value's own machine word, the pointer to its closure.
func word(f func() string) uintptr { return *(*uintptr)(unsafe.Pointer(&f)) }

type cell[X any] struct{ x X }

func (c cell[X]) Get() X  { return c.x }
func (c *cell[X]) Reset() {}

type node struct {
	server
	cell[int]
}

type namer interface{ Name() string }

func elsewhere(s server) uintptr { return pc(s.Name) }

// methodValues compares the values of a value-receiver method, which C# has as a lambda at each place, and of methods an
// embedded field promotes: Go runs every method value of one method through one function.
func methodValues() {
	a, b := server{"a"}, server{"b"}
	n := node{a, cell[int]{1}}
	f := a.Name
	fmt.Println("value receiver:", pc(a.Name) == pc(a.Name), pc(a.Name) == pc(b.Name), pc(f) == elsewhere(b), pc((&a).Name) == pc(f), pc(a.Name) == pc(server.Name))
	fmt.Println("promoted:", pc(n.Name) == pc(a.Name), pc(n.Open) == pc(a.Open), pc(n.Open) == pc(a.Close), pc(n.Reset) == pc(n.cell.Reset))

	s, t, u := cell[int]{1}, cell[int]{2}, cell[string]{"s"}
	fmt.Println("generic:", pc(s.Get) == pc(t.Get), pc(n.Get) == pc(s.Get), pc(s.Get) == pc(u.Get), pc(s.Reset) == pc(t.Reset), pc(s.Reset) == pc(u.Reset))
	fmt.Println("expression:", pc(namer.Name) == pc(namer.Name), pc((*server).Name) == pc((*server).Name), pc((*server).Name) == pc(server.Name), pc(cell[int].Get) == pc(cell[string].Get))
	fmt.Println("names:", name(a.Name), name(n.Name), name(s.Get), name(u.Get), name(namer.Name))
	fmt.Println("printed:", fmt.Sprintf("%p", a.Name) == fmt.Sprintf("%p", b.Name), f(), n.Name(), t.Get())

	list := []func() string{a.Name, b.Name, f}
	fmt.Println("in a list:", pc(list[0]) == pc(list[1]), pc(list[0]) == pc(list[2]), list[0](), list[1]())

	d, e := time.Second, time.Minute
	g := other.Label("x")
	fmt.Println("another package's:", pc(d.String) == pc(e.String), pc(g.Text) == other.TextOf("y"), name(d.String), name(g.Text))
}

type anything interface{}

type (
	short = map[string]other.Label
	pair  struct {
		cell[byte]
		other.Pub
	}
)

type tag[X any] struct{}

func (tag[X]) Get() {}

func localA() (uintptr, uintptr) {
	type key int
	k, l := cell[key]{1}, cell[key]{2}
	return pc(k.Get), pc(l.Get)
}

func localB(nested bool) uintptr {
	type key int
	if nested {
		type key int
		return pc(cell[key]{1}.Get)
	}
	return pc(cell[key]{1}.Get)
}

func inside[T any](x T) (uintptr, string) {
	type key struct{ x T }
	c := cell[key]{key{x}}
	return pc(c.Get), fmt.Sprint(c.Get())
}

// instances compares the instances of one generic type, which are different types to Go also where C# has one: arrays by
// length, channels by direction, any and a defined empty interface. One type written in two ways is one instance.
func instances() {
	fmt.Println("arrays:", pc(tag[[3]int]{}.Get) == pc(tag[[4]int]{}.Get), pc(tag[[3]int]{}.Get) == pc(tag[[3]int]{}.Get), pc(tag[*[3]int]{}.Get) == pc(tag[*[4]int]{}.Get))
	fmt.Println("channels:", pc(tag[chan int]{}.Get) == pc(tag[<-chan int]{}.Get), pc(tag[chan int]{}.Get) == pc(tag[chan<- int]{}.Get), pc(tag[<-chan int]{}.Get) == pc(tag[<-chan int]{}.Get),
		pc(tag[chan (<-chan int)]{}.Get) == pc(tag[chan<- (chan int)]{}.Get))
	fmt.Println("empty interfaces:", pc(tag[any]{}.Get) == pc(tag[anything]{}.Get), pc(tag[any]{}.Get) == pc(tag[interface{}]{}.Get))
	fmt.Println("two spellings:", pc(tag[byte]{}.Get) == pc(tag[uint8]{}.Get), pc(tag[[]rune]{}.Get) == pc(tag[[]int32]{}.Get), pc(tag[short]{}.Get) == pc(tag[map[string]other.Label]{}.Get),
		pc(pair{}.Get) == pc(cell[uint8]{}.Get))
	fmt.Println("funcs:", pc(tag[func(a int) error]{}.Get) == pc(tag[func(b int) (err error)]{}.Get), pc(tag[func(...int)]{}.Get) == pc(tag[func([]int)]{}.Get),
		pc(tag[func([3]int)]{}.Get) == pc(tag[func([4]int)]{}.Get))
	fmt.Println("structs:", pc(tag[struct{ a int }]{}.Get) == pc(tag[struct{ a int }]{}.Get), pc(tag[struct{ a int }]{}.Get) == pc(tag[struct{ b int }]{}.Get), pc(tag[tag[[3]int]]{}.Get) == pc(tag[tag[[4]int]]{}.Get))

	a, b := localA()
	fmt.Println("local types:", a == b, a == localB(false), localB(false) == localB(true), localB(true) == localB(true))
	_, x := inside(1)
	_, y := inside("s")
	fmt.Println("a generic function's local type:", x, y)

	p, q := other.Pub{}, pair{}
	h := p.H
	fmt.Println("another package's unexported type:", h(), pc(p.H) == pc(q.H), pc(p.H) == pc(other.Second{}.H), pc(p.Plain) == pc(q.Plain), q.Plain(), name(p.H), name(p.Plain))
}

func main() {
	f, g := start, start
	fmt.Println("plain:", pc(f) == pc(g), pc(start) == pc(start), pc(start) != 0)
	fmt.Println("different:", pc(start) == pc(stop), pc(start) == pc(begin), pc(stop) == pc(begin))

	a, b := &server{"a"}, &server{"b"}
	fmt.Println("method value:", pc(a.Open) == pc(a.Open), pc(a.Open) == pc(b.Open))
	fmt.Println("methods differ:", pc(a.Open) == pc(a.Close), pc(a.Open) == pc((*server).Open))
	fmt.Println("method expression:", pc((*server).Open) == pc((*server).Open), pc((*server).Open) == pc((*server).Close), pc(server.Name) == pc(server.Name))

	var i, j opener = a, b
	fmt.Println("through an interface:", pc(i.Open) == pc(j.Open))

	methodValues()
	instances()

	open, inst := other.Taken()
	fmt.Println("another package:", pc(open) == pc(other.Open), pc(strings.ToUpper) == pc(strings.ToUpper), pc(strings.ToUpper) == pc(strings.ToLower))
	fmt.Println("instantiation:", pc(inst) == pc(other.Same[int]), pc(same[int]) == pc(same[int]), pc(same[string]) == pc(same[string]), pc(same[int]) == pc(same[string]))

	c, d := counter(1), counter(10)
	fmt.Println("closure:", pc(c) == pc(d), pc(adder()) == pc(adder()), c(), d(), c())

	h := handler(start)
	fmt.Println("defined func type:", pc(h) == pc(start), pc(handler(stop)) == pc(h))

	table := map[uintptr]string{}
	for _, f := range []func() string{start, stop, begin, other.Open, a.Open, a.Close} {
		table[pc(f)] = name(f)
	}
	fmt.Println("table:", len(table), table[pc(start)], table[pc(stop)], table[pc(begin)], table[pc(other.Open)], table[pc(b.Open)], table[pc(b.Close)])

	first := pc(start)
	stable := true
	for k := range 200 {
		if k%50 == 0 {
			runtime.GC()
		}
		stable = stable && pc(start) == first && pc(b.Close) == pc(a.Close)
	}
	fmt.Println("stable:", stable, runtime.FuncForPC(first).Name(), runtime.FuncForPC(first) == runtime.FuncForPC(pc(start)))

	fmt.Println("names:", name(start), name(a.Open), name((*server).Open), name(server.Name), name(other.Open), name(strings.ToUpper))

	v := reflect.ValueOf(start)
	fmt.Println("printed:", fmt.Sprintf("%p", start) == fmt.Sprintf("%p", f), fmt.Sprintf("%p", start) == fmt.Sprintf("%#x", pc(start)), uintptr(v.UnsafePointer()) == v.Pointer())

	m := reflect.ValueOf(a)
	fmt.Println("reflect method:", m.Method(1).Pointer() == reflect.ValueOf(b).Method(1).Pointer(), m.MethodByName("Open").Pointer() == m.MethodByName("Open").Pointer())

	fmt.Println("word:", word(start) == word(f), word(start) == word(stop), word(start) == word(begin))

	var none func()
	fmt.Println("nil:", pc(none))
}
