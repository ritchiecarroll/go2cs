package main

// The address of a variable, or of a part of it, that a call gets while Go evaluates a defer or go statement: in
// an argument (`defer leave(enter(&state.depth))`), or in the call that yields the deferred function or its
// receiver (`defer state.open()()`, `defer later(&state.depth)()`), or in both (`defer see(x.n)(bump(&x.n))`). Go
// makes that call at the statement, on the variable itself. The converted program made it on a copy where a plain
// C# variable held the struct, so the write was lost, and it named a box that nothing declares for an array
// element and for a field of a `ref` parameter (CS0103). Every function here returns the variable as the statement
// left it.

import (
	"fmt"
	"sync"
)

type cell struct{ n int }

type pair struct {
	c cell
	k [3]int
}

type outer struct {
	pair
	name string
}

type named [2]int

type box struct{ v named }

type printer int

type shower interface{ with(n int) }

type shape interface{ next() func() }

// Lowered to `ref`: they read and write through the pointer only.
func bump(p *int, n int) int     { *p += n; return *p }
func whole(c *cell, n int) int   { c.n += n; return c.n }
func total(p *[2]int, n int) int { p[1] += n; return p[0] + p[1] }
func swap[T any](p *T, v T) T    { old := *p; *p = v; return old }
func pick(p *int) func()         { *p += 5; n := *p; return func() { fmt.Println("  pick", n) } }
func pickErr(p *int) func() error {
	*p += 5
	n := *p
	return func() error { fmt.Println("  pickErr", n); return nil }
}
func pickArg(p *int) func(int) {
	*p += 5
	n := *p
	return func(a int) { fmt.Println("  pickArg", n, a) }
}
func pickMany(p *int) func(...int) {
	*p += 5
	n := *p
	return func(a ...int) { fmt.Println("  pickMany", n, a) }
}
func pickPrinter(p *int) printer { *p += 5; return printer(*p) }
func pickCell(p *int) *cell      { *p += 5; return &cell{*p} }
func pickShower(p *int) shower   { *p += 5; return printer(*p) }
func first(s []int) func()       { s[0] += 5; n := s[0]; return func() { fmt.Println("  first", n) } }

// Keeps the pointer, so its parameter stays a pointer.
var kept *int

func keep(p *int) func()     { kept = p; *p += 5; return func() { fmt.Println("  keep", *p) } }
func hold(p *int, n int) int { kept = p; *p += n; return *p }

func (c *cell) next() func()  { c.n += 4; n := c.n; return func() { fmt.Println("  next", n) } }
func (c *cell) more() printer { c.n += 4; return printer(c.n) }
func (c *cell) close()        { fmt.Println("  close", c.n) }
func (p printer) show()       { fmt.Println("  show", int(p)) }
func (p printer) with(n int)  { fmt.Println("  with", int(p), n) }

func at(n int) int               { return n }
func show(n int)                 { fmt.Println("  show", n) }
func many(what string, n ...int) { fmt.Println("  many", what, n) }

// The arguments of defer.

func field() int {
	x := cell{1}
	defer show(bump(&x.n, 7))
	return x.n
}

func nested() int {
	x := outer{}
	defer show(bump(&x.c.n, 7) + bump(&x.k[1], 2) + bump(&x.k[at(0)], 3))
	return x.c.n + 100*x.k[1] + 10000*x.k[0]
}

func parameter(x cell) int {
	defer show(bump(&x.n, 7))
	return x.n
}

func result() (x cell) {
	defer show(bump(&x.n, 7))
	return cell{x.n + 1}
}

func (c cell) receiver() int {
	defer show(bump(&c.n, 7))
	return c.n
}

func element() int {
	b := [2]int{1, 2}
	defer show(bump(&b[at(1)], 7))
	return b[1]
}

func elementField() int {
	b := [2]pair{}
	i := 1
	defer show(bump(&b[i].k[at(1)], 7))
	i = 0
	return b[1].k[1]
}

func pointer(p *cell) int {
	defer show(bump(&p.n, 7))
	return p.n
}

func pointerElement(p *pair) int {
	defer show(bump(&p.k[at(1)], 7))
	return p.k[1]
}

func pointerArray(p *[3]int) int {
	defer show(bump(&p[at(1)], 7))
	return p[1]
}

func (c *cell) pointerReceiver() int {
	defer show(bump(&c.n, 7))
	return c.n
}

func localPointer() int {
	p := &cell{1}
	defer show(bump(&p.n, 7))
	return p.n
}

func slice() int {
	b := []cell{{1}, {2}}
	defer show(bump(&b[at(1)].n, 7))
	return b[1].n
}

var global pair

func ofGlobal() int {
	defer show(bump(&global.c.n, 7) + bump(&global.k[at(1)], 3))
	return global.c.n*10 + global.k[1]
}

func closureVariable() int {
	x := cell{1}
	add := func() { x.n++ }
	defer show(bump(&x.n, 7))
	add()
	return x.n
}

func insideClosure() (r int) {
	func() {
		x := cell{1}
		defer show(bump(&x.n, 7))
		r = x.n
	}()
	return
}

func variable() int {
	x := 1
	defer show(bump(&x, 7))
	return x
}

func wholeStruct() int {
	x := cell{1}
	defer show(whole(&x, 7))
	return x.n
}

func converted() int {
	x := box{}
	defer show(total((*[2]int)(&x.v), 7))
	return x.v[1]
}

func generic() int {
	x := pair{}
	defer show(swap(&x.k[1], 9))
	return x.k[1]
}

func boxed() int {
	x := pair{}
	defer show(hold(&x.c.n, 7) + bump(&x.k[2], 2))
	*kept++
	return x.c.n*10 + x.k[2]
}

func loop() int {
	sum := 0
	for i := 0; i < 3; i++ {
		x := pair{}
		defer show(bump(&x.k[i%2], i+1))
		sum += x.k[0]*10 + x.k[1]
	}
	return sum
}

func calleeForms(s shower) int {
	x := pair{}
	y := cell{1}
	defer func(a, b int) { fmt.Println("  literal", a, b) }(bump(&x.k[0], 4), bump(&x.k[at(1)], 2))
	defer s.with(bump(&x.k[0], 1))
	defer y.next()
	defer many("variadic", bump(&x.k[0], 1), x.k[0])
	defer fmt.Println("  print", bump(&x.c.n, 6))
	defer func(n int) int { return n }(bump(&x.k[2], 5))
	return x.k[0]*1000 + x.k[1]*100 + x.k[2]*10 + x.c.n
}

func builtins(m map[int]int) int {
	x := cell{1}
	defer delete(m, bump(&x.n, 7))
	return x.n
}

func nilPointer(p *cell) (r string) {
	defer func() { r = fmt.Sprint(recover() != nil) }()
	defer show(bump(&p.n, 7))
	return "no panic"
}

// The call that yields the deferred function, or its receiver.

func function() int                { x := cell{1}; defer pick(&x.n)(); return x.n }
func functionVariable() int        { x := 1; defer pick(&x)(); return x }
func functionElement() int         { x := [3]int{}; i := 1; defer pick(&x[i])(); i++; return x[1] }
func functionParameter(x cell) int { defer pick(&x.n)(); return x.n }
func functionResult() (x cell)     { defer pick(&x.n)(); return cell{x.n + 1} }
func functionPointer(p *cell) int  { defer pick(&p.n)(); return p.n }
func functionError() int           { x := cell{1}; defer pickErr(&x.n)(); return x.n }
func functionArgument() int        { x := cell{1}; defer pickArg(&x.n)(bump(&x.n, 2)); return x.n }
func functionMany() int            { x := cell{1}; defer pickMany(&x.n)(3, 4); return x.n }
func functionKept() int            { x := pair{}; defer keep(&x.k[2])(); x.k[2]++; return x.k[2] }
func functionSlice() int           { x := pair{}; defer first(x.k[1:])(); return x.k[1] }
func valueReceiver() int           { x := cell{1}; defer pickPrinter(&x.n).show(); return x.n }
func pointerResult() int           { x := cell{1}; defer pickCell(&x.n).close(); return x.n }
func interfaceResult() int         { x := cell{1}; defer pickShower(&x.n).with(bump(&x.n, 2)); return x.n }
func method() int                  { x := cell{1}; defer x.next()(); return x.n }
func methodOfField() int           { x := outer{}; defer x.c.next()(); return x.c.n }
func methodOfElement() int         { x := [2]cell{}; defer x[at(1)].next()(); return x[1].n }
func methodReceiver() int          { x := cell{1}; defer x.more().with(x.n); return x.n }
func methodInterface() int         { x := cell{1}; var s shape = &x; defer s.next()(); return x.n }
func index() int {
	x := cell{1}
	calls := map[int]func(){6: func() { fmt.Println("  six") }, 1: func() { fmt.Println("  one") }}
	defer calls[bump(&x.n, 5)]()
	return x.n
}

func indexReceiver() int {
	x := cell{1}
	b := []printer{6: 66, 1: 11}
	defer b[bump(&x.n, 5)].show()
	return x.n
}

// The callee reads the variable, in a call of its own or as the func value that it is, and an argument gets its address.

type table struct {
	n     int
	c     cell
	funcs [2]func(int)
	many  func(...int)
}

func (t *table) up(n int) int { t.n += n; return t.n }

func see(n int) func(int) { return func(a int) { fmt.Println("  see", n, a) } }
func newTable() table {
	return table{n: 1, funcs: [2]func(int){see(10), see(11)}, many: func(a ...int) { fmt.Println("  many", a) }}
}

func calleeReads() int {
	x := cell{1}
	defer see(x.n)(bump(&x.n, 5))
	return x.n
}

func calleeReadsArray() [3]int {
	x := [3]int{1, 2, 3}
	defer see(x[0])(bump(&x[at(1)], 5))
	return x
}

func calleeReadsMethod(x table) int {
	defer see(x.n)(x.up(5))
	return x.n
}

func calleeReadsElement() (int, int) {
	x := pair{}
	defer see(x.c.n)(bump(&x.k[at(1)], 5))
	defer x.c.next()()
	return x.k[1], x.c.n
}

func calleeOfTable() int {
	x := newTable()
	defer x.funcs[at(1)](bump(&x.n, 5))
	defer x.funcs[at(x.n)-6](x.up(5))
	x.funcs = [2]func(int){}
	return x.n
}

func calleeField() int {
	x := newTable()
	defer x.many(bump(&x.n, 5), x.n)
	x.many = nil
	return x.n
}

func goCalleeReads() int {
	x := cell{1}
	done := make(chan int)
	go sendTo(done, x.n)(bump(&x.n, 5))
	return <-done*10 + x.n
}

func sendTo(done chan int, n int) func(int) { return func(a int) { done <- n*10 + a } }

// A guard: the call locks the mutex of the variable, and the function it yields unlocks it. TryLock tells which mutex it was.

type store struct {
	mu    sync.Mutex
	count int
}

func (s *store) lock() func()     { s.mu.Lock(); s.count++; return s.mu.Unlock }
func guard(mu *sync.Mutex) func() { mu.Lock(); return mu.Unlock }
func trace(s *store, name string) func() {
	s.count += len(name)
	return func() { fmt.Println("  trace", name, s.count) }
}

func guardLocal() string {
	var s store
	defer s.lock()()
	return fmt.Sprint(s.count, s.mu.TryLock())
}

func guardParameter(p store) string {
	defer p.lock()()
	return fmt.Sprint(p.count, p.mu.TryLock())
}

func guardResult() (kept store) {
	defer kept.lock()()
	kept.count = kept.count*10 + map[bool]int{true: 1, false: 2}[kept.mu.TryLock()]
	return
}

func guardLoop() string {
	seen := ""
	for i := 0; i < 3; i++ {
		var each store
		each.count = i
		defer each.lock()()
		defer trace(&each, "loop")()
		seen += fmt.Sprint(each.count, each.mu.TryLock(), " ")
	}
	return seen
}

func guardField() string {
	var field store
	defer guard(&field.mu)()
	return fmt.Sprint(field.mu.TryLock())
}

func guardFree() string {
	var free store
	func() { defer free.lock()() }()
	return fmt.Sprint(free.count, free.mu.TryLock())
}

func guardElement() string {
	var all [2]store
	defer all[at(1)].lock()()
	return fmt.Sprint(all[1].count, all[1].mu.TryLock(), all[0].mu.TryLock())
}

// go: each goroutine sends once, and the function receives it before it returns.

var sent = make(chan int)

func send(n int)           { sent <- n }
func sender(p *int) func() { *p += 5; n := *p; return func() { sent <- n } }
func senderInt(p *int) func(int) int {
	*p += 5
	n := *p
	return func(a int) int { sent <- n + a; return a }
}
func (c *cell) spawn() func() { c.n += 4; n := c.n; return func() { sent <- n } }
func (p printer) send()       { sent <- int(p) }

func goField() int { x := cell{1}; go send(bump(&x.n, 7)); return x.n*100 + <-sent }
func goNested(x outer) int {
	go send(bump(&x.c.n, 7) + bump(&x.k[at(2)], 1))
	return x.c.n*100 + <-sent + x.k[2]
}
func goElement() int        { b := [2]int{1, 2}; go send(bump(&b[at(1)], 7)); return b[1]*100 + <-sent }
func goPointer(p *cell) int { go send(bump(&p.n, 7)); return p.n*100 + <-sent }
func goLiteral() int {
	x := cell{1}
	go func(n int) { sent <- n }(bump(&x.n, 7))
	return x.n*100 + <-sent
}
func goFunction() int { x := cell{1}; go sender(&x.n)(); return x.n*100 + <-sent }
func goArgument() int { x := cell{1}; go senderInt(&x.n)(bump(&x.n, 2)); return x.n*100 + <-sent }
func goMethod() int   { x := cell{1}; go x.spawn()(); return x.n*100 + <-sent }
func goReceiver() int { x := outer{}; go x.c.more().send(); return x.c.n*100 + <-sent }

func main() {
	fmt.Println("field", field())
	fmt.Println("nested", nested())
	fmt.Println("parameter", parameter(cell{1}))
	fmt.Println("result", result())
	fmt.Println("receiver", cell{1}.receiver())
	fmt.Println("element", element())
	fmt.Println("elementField", elementField())
	fmt.Println("pointer", pointer(&cell{1}))
	fmt.Println("pointerElement", pointerElement(&pair{}))
	fmt.Println("pointerArray", pointerArray(&[3]int{}))
	fmt.Println("pointerReceiver", (&cell{1}).pointerReceiver())
	fmt.Println("localPointer", localPointer())
	fmt.Println("slice", slice())
	fmt.Println("ofGlobal", ofGlobal())
	fmt.Println("closureVariable", closureVariable())
	fmt.Println("insideClosure", insideClosure())
	fmt.Println("variable", variable())
	fmt.Println("wholeStruct", wholeStruct())
	fmt.Println("converted", converted())
	fmt.Println("generic", generic())
	fmt.Println("boxed", boxed())
	fmt.Println("loop", loop())
	fmt.Println("calleeForms", calleeForms(printer(3)))

	m := map[int]int{8: 1, 1: 2}
	fmt.Println("builtins", builtins(m), m)
	fmt.Println("nilPointer", nilPointer(nil))

	fmt.Println("function", function())
	fmt.Println("functionVariable", functionVariable())
	fmt.Println("functionElement", functionElement())
	fmt.Println("functionParameter", functionParameter(cell{1}))
	fmt.Println("functionResult", functionResult())
	fmt.Println("functionPointer", functionPointer(&cell{1}))
	fmt.Println("functionError", functionError())
	fmt.Println("functionArgument", functionArgument())
	fmt.Println("functionMany", functionMany())
	fmt.Println("functionKept", functionKept())
	fmt.Println("functionSlice", functionSlice())
	fmt.Println("valueReceiver", valueReceiver())
	fmt.Println("pointerResult", pointerResult())
	fmt.Println("interfaceResult", interfaceResult())
	fmt.Println("method", method())
	fmt.Println("methodOfField", methodOfField())
	fmt.Println("methodOfElement", methodOfElement())
	fmt.Println("methodReceiver", methodReceiver())
	fmt.Println("methodInterface", methodInterface())
	fmt.Println("index", index())
	fmt.Println("indexReceiver", indexReceiver())

	fmt.Println("calleeReads", calleeReads())
	fmt.Println("calleeReadsArray", calleeReadsArray())
	fmt.Println("calleeReadsMethod", calleeReadsMethod(table{n: 1}))
	fmt.Println(calleeReadsElement())
	fmt.Println("calleeOfTable", calleeOfTable())
	fmt.Println("calleeField", calleeField())

	result := guardResult()
	fmt.Println("guardLocal", guardLocal())
	fmt.Println("guardParameter", guardParameter(store{count: 4}))
	fmt.Println("guardResult", result.count, result.mu.TryLock())
	fmt.Println("guardLoop", guardLoop())
	fmt.Println("guardField", guardField())
	fmt.Println("guardFree", guardFree())
	fmt.Println("guardElement", guardElement())

	fmt.Println("goField", goField())
	fmt.Println("goNested", goNested(outer{}))
	fmt.Println("goElement", goElement())
	fmt.Println("goPointer", goPointer(&cell{1}))
	fmt.Println("goLiteral", goLiteral())
	fmt.Println("goFunction", goFunction())
	fmt.Println("goCalleeReads", goCalleeReads())
	fmt.Println("goArgument", goArgument())
	fmt.Println("goMethod", goMethod())
	fmt.Println("goReceiver", goReceiver())
}
