package main

import (
	"fmt"
	"sync"
)

// A go or defer statement whose argument is a VALUE (a named string, a struct, an int, a slice) passed to an
// interface parameter: the argument is evaluated at the statement and converted at the call, as Go does.

type Invoker interface{ Invoke() error }

type removeAll string

func (r removeAll) Invoke() error {
	fmt.Println("invoke", string(r))
	return nil
}

type point struct{ X, Y int }

func (p point) Invoke() error {
	fmt.Println("invoke point", p.X, p.Y)
	return nil
}

func AppendInvoke(into *error, invoker Invoker) {
	if err := invoker.Invoke(); err != nil {
		*into = err
	}
}

// echo has one interface parameter and nothing constant at its call sites, so the method-group form is the
// one taken at base.
func echo(v any) { fmt.Println("deferred", v) }

// multierr's ExampleAppendInvoke shape: a named string passed to an interface parameter by defer. AppendInvoke
// is exported so its pointer parameter stays a box, as multierr's does.
func run(dir string) (err error) {
	defer AppendInvoke(&err, removeAll(dir))
	fmt.Println("running in", dir)
	return nil
}

func deferValues() {
	n := 7
	s := []int{1, 2}
	p := point{3, 4}
	defer echo(n)
	defer echo(s)
	defer echo(p)
	n, s, p = 70, nil, point{}
	fmt.Println("changed", n, s, p)
}

func goValues() {
	var wg sync.WaitGroup
	wg.Add(1)
	x := 7
	go reportValue(&wg, x)
	wg.Wait()

	var err error
	wg.Add(1)
	go func() {
		defer wg.Done()
		AppendInvoke(&err, point{5, 6})
	}()
	wg.Wait()

	wg.Add(1)
	go invokeAndDone(&wg, point{8, 9})
	wg.Wait()
}

func reportValue(wg *sync.WaitGroup, v any) {
	defer wg.Done()
	fmt.Println("go any", v)
}

func invokeAndDone(wg *sync.WaitGroup, invoker Invoker) {
	defer wg.Done()
	invoker.Invoke()
}

func invokeNow(invoker Invoker) { invoker.Invoke() }

type count int

// A type parameter is a value at the CLR: a constrained one passes the T itself, so its method group fails the same
// way. The unconstrained deferAny is already converted to object at base and is kept as the control.
func deferApprox[T ~int](t T) {
	defer echo(t)
	t++
	fmt.Println("approx now", int(t))
}

func deferInvoker[S Invoker](s S) { defer invokeNow(s) }

func deferAny[T any](t T) { defer echo(t) }

func goTypeParams[T ~int, S Invoker](t T, s S) {
	var wg sync.WaitGroup
	wg.Add(1)
	go reportValue(&wg, t)
	wg.Wait()

	wg.Add(1)
	go invokeAndDone(&wg, s)
	wg.Wait()
}

func main() {
	fmt.Println(run("tmp"))
	deferValues()
	goValues()
	deferApprox(count(11))
	deferInvoker(point{1, 2})
	deferAny(point{13, 14})
	goTypeParams(count(12), removeAll("gen"))

	genericCallees()
}
