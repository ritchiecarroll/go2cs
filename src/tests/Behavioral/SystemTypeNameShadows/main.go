package main

import (
	"fmt"
	"sync"

	"go2cs/SystemTypeNameShadows/aliased"
	"go2cs/SystemTypeNameShadows/dotted"
	"go2cs/SystemTypeNameShadows/names"
	"go2cs/SystemTypeNameShadows/rooted"
)

// Action is an ordinary struct type.
type Action struct {
	Name string
	Do   func()
}

func (a Action) String() string { return "action " + a.Name }

// Perform has a func() receiver field, parameter and result.
func (a *Action) Perform(before func()) func() {
	return func() {
		before()
		a.Do()
	}
}

// Exception is raised with panic.
type Exception struct{ Code int }

func (e Exception) Error() string { return fmt.Sprint("exception ", e.Code) }

// Func has the type-parameter count of the delegate of a func() T.
type Func[T any] struct{ Call func() T }

// Named has an Action and an Exception promoted.
type Named struct {
	Action
	*Exception
	hooks map[string]func()
}

type runner interface{ Perform(func()) func() }

type step func(Action) error

func try(f func()) (err error) {
	defer func() {
		if e, ok := recover().(Exception); ok {
			err = e
		}
	}()
	f()
	return nil
}

func deferred(a Action) {
	defer a.Do()
	fmt.Println("in", a)
}

func pick[T any](fs ...func() T) []T {
	var out []T
	for _, f := range fs {
		out = append(out, Func[T]{f}.Call())
	}
	return out
}

var registry = map[string]func(){"zero": func() { fmt.Println("zero") }}

func main() {
	a := Action{Name: "one", Do: func() { fmt.Println("one done") }}
	fmt.Println(a)
	a.Do()
	a.Perform(func() { fmt.Println("before") })()
	deferred(a)

	fmt.Println(try(func() { panic(Exception{7}) }), try(func() {}))

	n := Named{Action: a, Exception: &Exception{3}, hooks: map[string]func(){"h": a.Do}}
	n.hooks["h"]()
	fmt.Println(n.Error(), n.Name)
	n.Perform(registry["zero"])()

	var r runner = &n
	r.Perform(func() { fmt.Println("through runner") })()

	var s step = func(a Action) error { return try(a.Do) }
	fmt.Println(s(Action{Do: func() { panic(Exception{9}) }}))

	fmt.Println(pick(func() int { return 1 }, func() int { return 2 }))

	ch := make(chan func(), 1)
	ch <- func() { fmt.Println("from channel") }
	(<-ch)()

	var wg sync.WaitGroup
	wg.Add(1)
	go func(f func()) {
		defer wg.Done()
		f()
	}(func() { fmt.Println("in goroutine") })
	wg.Wait()

	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		var f func()
		f()
	}()

	na := names.Action{Name: "lib"}
	fmt.Println(na.Run(func() { fmt.Println("lib run") }), names.Guard(func() { panic("x") }), names.Func[int]{Value: 5}.Get()())
	fmt.Println(dotted.Each(na, func() {}, func() { panic("y") }))

	sys := &rooted.System{Action: rooted.Action{Do: func() { panic("z") }}}
	fmt.Println(sys.Run(), rooted.Object{System: sys}.Run())
	one := func() int { return 1 }
	fmt.Println(rooted.Apply(func(n int) int { return n * 10 }, rooted.Attribute{"a": one}, rooted.Type{func(s string) { fmt.Println(s) }}, rooted.Array{one, one}))
	fmt.Println(rooted.String("text"))
	grid := rooted.ICloneable{}
	fmt.Println(grid.With(1, 5), grid)

	var report rooted.Reporter = func(n int) { fmt.Println("reported", n) }
	rooted.Report(report)

	checks := []rooted.Check{func(s string) (bool, error) { return s != "", nil }}
	fmt.Println(checks[0]("x"))

	var done rooted.Done = func() { fmt.Println("done") }
	done()

	fmt.Println(aliased.Count(2, func() { fmt.Println("counted") }), aliased.Count(1, func() { panic("c") }))
	fmt.Println(aliased.Call("v", func() { fmt.Println("called") }, func(s string) string { return s + s }))
}
