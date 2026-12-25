// A type parameter constrained to a func type.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"sync"

	"fp1/lib"
)

type Op func(int) int

func (o Op) Name() string    { return "op" }
func (o Op) Twice(x int) int { return o(o(x)) }

type Namer interface{ Name() string }

type Parse func(string) (int, error)
type Sum func(...int) int
type Seq func(yield func(int) bool)
type Hook func()

func (h Hook) Tag() string { return "hook" }

func double(x int) int { return 2 * x }
func inc(x int) int    { return x + 1 }

func sum(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func viaNamer[F ~func(int) int](f F) string {
	if n, ok := any(f).(Namer); ok {
		return n.Name()
	}
	return "none"
}

func kind[F ~func(int) int](f F) string {
	switch g := any(f).(type) {
	case Op:
		return "Op" + fmt.Sprint(g(1))
	case func(int) int:
		return "func" + fmt.Sprint(g(1))
	}
	return "other"
}

func deferred[F ~func()](f F, log *[]string) {
	defer f()
	*log = append(*log, "body")
}

func guard[F ~func()](f F) {
	defer f()
	panic("boom")
}

func guardIndirect[F ~func()](f F) {
	defer func() { f() }()
	panic("boom")
}

func spawn[F ~func()](f F, n int) {
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f()
		}()
	}
	wg.Wait()
}

func spawnDirect[F ~func()](f F) {
	go f()
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	return fmt.Sprint(lib.Apply(double, 3), lib.Apply(Op(double), 3), lib.Apply(func(x int) int { return x * x }, 3), lib.ApplyNamed(Op(inc), 3), lib.Outer(double, 1), lib.Outer(Op(inc), 1))
}

func u0002() string {
	var nilOp Op
	var nilFn func(int) int
	return fmt.Sprint(lib.IsNil(nilOp), lib.IsNil(nilFn), lib.IsNil(double), lib.IsNil(Op(double)), lib.IsNil[Op](nil), lib.Keep(nilOp) == nil, lib.Keep(nilFn) == nil, lib.Keep(double) == nil,
		lib.ToPlain(nilOp) == nil, lib.ToPlain(Op(double)) == nil, lib.FromPlain[Op](nil) == nil, lib.FromPlain[Op](double) == nil, lib.Zero[Op]() == nil, lib.Zero[func(int) int]() == nil)
}

func u0003() string {
	var nilOp Op
	var nilFn func(int) int
	return fmt.Sprint(lib.AsAny(nilOp) == nil, lib.AsAny(nilFn) == nil, lib.AsAny(double) == nil, fmt.Sprintf("%T %T %T", lib.AsAny(nilOp), lib.AsAny(nilFn), lib.AsAny(Op(double))))
}

func u0004() string {
	return fmt.Sprint(lib.TypeName(double), "|", lib.TypeName(Op(double)), "|", fmt.Sprintf("%T|%T|%T|%T", lib.Keep(Op(double)), lib.ToPlain(Op(double)), lib.FromPlain[Op](double), lib.Compose(Op(double), Op(inc))))
}

func u0005() string {
	k := lib.Keep(Op(double))
	c := lib.Compose(Op(double), Op(inc))
	return fmt.Sprint(k.Twice(3), k.Name(), c.Twice(1), c.Name(), viaNamer(Op(double)), viaNamer(double), viaNamer(lib.Keep(Op(inc))), kind(Op(double)), kind(double), kind(lib.ToPlain(Op(double))), kind(lib.FromPlain[Op](inc)))
}

func u0006() string {
	n, err := lib.Call2(strconv.Atoi, "42")
	_, err2 := lib.Call2(Parse(strconv.Atoi), "x")
	bad := func(s string) (int, error) { return len(s), errors.New("bad " + s) }
	return fmt.Sprint(lib.CallVar(sum), lib.CallVar(Sum(sum)), n, err, err2 != nil, lib.Call2Named(bad, "abc"), lib.Call2Named(Parse(bad), "z"))
}

func u0007() string {
	seq := func(yield func(int) bool) {
		for i := 1; i <= 4; i++ {
			if !yield(i * i) {
				return
			}
		}
	}
	pairs := func(yield func(int, string) bool) {
		for i, s := range []string{"a", "b", "c"} {
			if !yield(i, s) {
				return
			}
		}
	}
	ticks := func(yield func() bool) {
		for i := 0; i < 3; i++ {
			if !yield() {
				return
			}
		}
	}
	return fmt.Sprint(lib.Collect(seq), lib.Collect(Seq(seq)), lib.FirstTwo(pairs), lib.Count(ticks))
}

func u0008() string {
	log := []string{}
	deferred(func() { log = append(log, "deferred") }, &log)
	deferred(Hook(func() { log = append(log, "hook") }), &log)
	var mu sync.Mutex
	n := 0
	spawn(func() { mu.Lock(); n++; mu.Unlock() }, 5)
	done := make(chan string)
	spawnDirect(Hook(func() { done <- "direct" }))
	return fmt.Sprint(log, n, <-done)
}

func u0009() string {
	out := ""
	guard(func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("recovered ", r)
		}
	})
	guard(Hook(func() {
		if r := recover(); r != nil {
			out += fmt.Sprint(" hook ", r)
		}
	}))
	return out
}

func u0010() string {
	guardIndirect(func() {
		if r := recover(); r != nil {
			fmt.Println("WRONG: recovered one frame down")
		}
	})
	return "not reached"
}

func u0011() string {
	h := lib.NewHolder(double)
	r := fmt.Sprint(h.Run(1))
	h.Set(inc)
	r += fmt.Sprint(" ", h.Run(1), len(h.S))
	ho := lib.NewHolder(Op(double))
	ho.Set(Op(inc))
	var zero lib.Holder[Op]
	return r + fmt.Sprint(" ", ho.Run(2), ho.F.Twice(1), ho.M["k"].Name(), ho.S[0].Twice(1), zero.F == nil, zero.M["x"] == nil, fmt.Sprintf("%T", ho.F))
}

func u0012() string {
	add := 10
	c := lib.Compose(func(x int) int { return x + add }, double)
	add = 20
	c2 := lib.Compose(c, c)
	return fmt.Sprint(c(1), c2(1), lib.Through(double, 4), lib.Through(Op(inc), 4), lib.Through(c, 0))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
}
