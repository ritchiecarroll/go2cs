package main

import "fmt"

// An assertion matches a value's dynamic type exactly. An array's length is part of its type, at any depth, and a
// func type matches no other func type, whatever its results implement.

type quad [4]int

type item struct {
	n    int
	tags [2]string
}

type named func() error

type fail struct{}

func (fail) Error() string { return "fail" }

func catch(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "panics:", r)
		}
	}()

	f()
	fmt.Println(label, "returned")
}

func arrays() {
	m := map[string]any{"id": [16]byte{1}, "sum": [32]byte{2}}
	id, isID := m["sum"].([16]byte)
	fmt.Println(isID, len(id))
	sum, isSum := m["sum"].([32]byte)
	fmt.Println(isSum, sum[0], len(sum))

	var v any = [3]int{1, 2, 3}

	if a, ok := v.([4]int); !ok {
		fmt.Println("not [4]int", a)
	}

	if a, ok := v.([3]int); ok {
		a[0] = 9
		fmt.Println("[3]int", a, v)
	}

	catch("v.([4]int)", func() { fmt.Println(v.([4]int)) })
	catch("v.([3]int)", func() { fmt.Println(v.([3]int)) })
	catch("v.(string)", func() { fmt.Println(v.(string)) })

	// The zero value a failed assertion leaves has the asserted length.
	pair, ok := v.([2]any)
	fmt.Println(pair, ok)
	grid, ok := v.([2][3]string)
	fmt.Printf("%q %v\n", grid, ok)
	items, ok := v.([2]item)
	fmt.Printf("%q %v\n", items[1].tags, ok)

	var q any = quad{1, 2, 3, 4}
	_, isArray := q.([4]int)
	_, isQuad := q.(quad)
	fmt.Println(isArray, isQuad)

	var empty any
	none, ok := empty.([2]bool)
	fmt.Println(none, ok)
	catch("nil.([2]bool)", func() { fmt.Println(empty.([2]bool)) })
}

func nested() {
	report := func(name string, got ...bool) { fmt.Println(name, got) }

	var g any = [2][4]int{{1}, {2}}
	_, a := g.([2][4]int)
	_, b := g.([2][3]int)
	_, c := g.([3][4]int)
	report("[2][4]int", a, b, c)

	var s any = [][3]int{{1, 2, 3}}
	_, a = s.([][3]int)
	_, b = s.([][2]int)
	report("[][3]int", a, b)

	s = [][3]int{}
	_, a = s.([][3]int)
	_, b = s.([][2]int)
	report("empty [][3]int", a, b)

	s = [][3]int(nil)
	_, a = s.([][3]int)
	_, b = s.([][2]int)
	report("nil [][3]int", a, b)

	s = [][][3]int{{{1}}}
	_, a = s.([][][3]int)
	_, b = s.([][][2]int)
	report("[][][3]int", a, b)

	s = [][]int{{1}, {2}}
	_, a = s.([][]int)
	report("[][]int", a)

	var p any = &[3]int{1, 2, 3}
	_, a = p.(*[3]int)
	_, b = p.(*[2]int)
	report("*[3]int", a, b)

	p = (*[3]int)(nil)
	_, a = p.(*[3]int)
	_, b = p.(*[2]int)
	report("nil *[3]int", a, b)

	var mv any = map[string][3]int{"a": {1}}
	_, a = mv.(map[string][3]int)
	_, b = mv.(map[string][2]int)
	report("map[string][3]int", a, b)

	mv = map[[2]int]bool{}
	_, a = mv.(map[[2]int]bool)
	_, b = mv.(map[[3]int]bool)
	report("map[[2]int]bool", a, b)

	mv = map[[2]int][3]int{{1}: {2}}
	_, a = mv.(map[[2]int][3]int)
	_, b = mv.(map[[2]int][2]int)
	_, c = mv.(map[[3]int][3]int)
	report("map[[2]int][3]int", a, b, c)

	var ch any = make(chan [3]int, 1)
	_, a = ch.(chan [3]int)
	_, b = ch.(chan [2]int)
	report("chan [3]int", a, b)

	var st any = struct{ a [3]int }{[3]int{1, 2, 3}}
	_, a = st.(struct{ a [3]int })
	_, b = st.(struct{ a [2]int })
	report("struct{ a [3]int }", a, b)

	catch("[][3]int", func() { fmt.Println(any([][3]int{{1}}).([][2]int)) })
	catch("*[3]int", func() { fmt.Println(any(new([3]int)).(*[2]int)) })
	catch("map[string][3]int", func() { fmt.Println(any(map[string][3]int{}).(map[string][2]int)) })
}

func switches(v any) string {
	switch x := v.(type) {
	case [2]int:
		return fmt.Sprint("[2]int ", x)
	case [3]int:
		return fmt.Sprint("[3]int ", x)
	case [2][2]int:
		return fmt.Sprint("[2][2]int ", x)
	case [2][3]int:
		return fmt.Sprint("[2][3]int ", x)
	case [][2]int:
		return fmt.Sprint("[][2]int ", len(x))
	case [][3]int:
		return fmt.Sprint("[][3]int ", len(x))
	case *[2]int:
		return fmt.Sprint("*[2]int ", x[1])
	case *[3]int:
		return fmt.Sprint("*[3]int ", x[1])
	case map[string][2]int, map[string][3]int:
		return fmt.Sprintf("map %d", len(x.(map[string][3]int)))
	case map[[2]int]bool:
		return "map[[2]int]bool"
	case map[[3]int]bool:
		return "map[[3]int]bool"
	}

	return "none"
}

func funcs() {
	var f any = func() error { return fail{} }
	_, a := f.(func() any)
	_, b := f.(func() error)
	_, c := f.(named)
	fmt.Println("func() error", a, b, c)

	var g any = func(any) {}
	_, a = g.(func(error))
	_, b = g.(func(any))
	fmt.Println("func(any)", a, b)

	var n any = named(func() error { return nil })
	_, a = n.(named)
	_, b = n.(func() error)
	fmt.Println("named", a, b)

	// An array's length is part of a signature too.
	var s any = func([3]int) [2]bool { return [2]bool{true} }
	_, a = s.(func([3]int) [2]bool)
	_, b = s.(func([4]int) [2]bool)
	_, c = s.(func([3]int) [1]bool)
	fmt.Println("func([3]int) [2]bool", a, b, c)

	switch f := s.(type) {
	case func([4]int) [2]bool:
		fmt.Println("func([4]int) [2]bool")
	case func([3]int) [2]bool:
		fmt.Println("func([3]int) [2]bool", f([3]int{}))
	}

	catch("s.(func([4]int) [2]bool)", func() { fmt.Println(s.(func([4]int) [2]bool)([4]int{})) })
	catch("f.(func() any)", func() { fmt.Println(f.(func() any)()) })

	for _, v := range []any{f, g, n, func() any { return 1 }, func(error) {}, (func() error)(nil)} {
		switch x := v.(type) {
		case func() any:
			fmt.Println("func() any", x())
		case func(error):
			x(nil)
			fmt.Println("func(error)")
		case func(any):
			x(nil)
			fmt.Println("func(any)")
		case func() error:
			fmt.Println("func() error", x == nil)
		case named:
			fmt.Println("named", x())
		}
	}
}

func as[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

func kind[T any](v any) bool {
	switch v.(type) {
	case T:
		return true
	}

	return false
}

// Lengths behind a defined empty interface, a direct one, and more than one hop.
type box interface{}

func deep() {
	var b box = [][]map[[2]int]*[3]int{nil, {nil, {{1}: {4, 5, 6}}}}
	_, a := b.([][]map[[2]int]*[3]int)
	_, c := b.([][]map[[2]int]*[4]int)
	_, d := b.([][]map[[1]int]*[3]int)
	fmt.Println("deep", a, c, d)
	var keyed any = map[[2]int][3]int{}
	catch("map[[2]int][3]int", func() { fmt.Println(keyed.(map[[1]int][3]int)) })

	var p any = [2]*[3]int{nil, {1}}
	_, a = p.([2]*[3]int)
	_, c = p.([2]*[2]int)
	q, d := p.([3]*[3]int)
	fmt.Println("[2]*[3]int", a, c, d, len(q))

	var n any = [2]quad{{1}, {2}}
	_, a = n.([2]quad)
	m, c := n.([3]quad)
	fmt.Println("[2]quad", a, c, m)
}

func generic() {
	_, a := as[func() any](func() error { return nil })
	_, b := as[func() error](func() error { return nil })
	fmt.Println(a, b, kind[func() any](func() error { return nil }), kind[func() error](func() error { return nil }))

	x, isFour := as[[4]int]([3]int{1, 2, 3})
	y, isThree := as[[3]int]([3]int{1, 2, 3})
	fmt.Println(x, isFour, y, isThree, kind[[4]int]([3]int{}), kind[[3]int]([3]int{}), kind[[2][2]int]([2][3]int{}))
	z, isInt := as[int](5)
	e, isError := as[error](fail{})
	fmt.Println(z, isInt, e, isError)
}

type holder[T any] struct{ v T }

func (h holder[T]) get() T { return h.v }

func first[T any]() any { return make([]T, 2)[0] }

func twoOf[T any]() any { return make([]T, 2) }

// A zero array no site gave a length: it still asserts to its own type, and to an array of that length.
func zeros() {
	report := func(name string, v any) {
		a, ok := v.([3]int)
		fmt.Println(name, a, ok, v.([3]int))
	}

	ch := make(chan [3]int)
	close(ch)
	report("closed receive", <-ch)
	v, open := <-ch
	report("comma-ok receive", v)

	select {
	case w := <-ch:
		report("select receive", w)
	}

	report("generic field", holder[[3]int]{}.get())
	report("generic element", first[[3]int]())
	rows, ok := twoOf[[3]int]().([][3]int)
	fmt.Println(open, len(rows), ok)
}

func pass[T any](f T) any { return f }

func each[T any](fs ...T) []T { return fs }

func funcType(v any) string {
	switch v.(type) {
	case func() error:
		return "func() error"
	case func() any:
		return "func() any"
	case func() (int, error):
		return "func() (int, error)"
	case func() (any, error):
		return "func() (any, error)"
	case func() func() error:
		return "func() func() error"
	case func() int:
		return "func() int"
	case func() fail:
		return "func() fail"
	}

	return "none"
}

// A func literal's type is the one it declares, whatever its returns hold.
func literals() {
	concrete := func() error { return fail{} }
	pointer := func() error { return &fail{} }
	wider := func() any { return error(fail{}) }
	constant := func() any { return 5 }
	pair := func() (int, error) { return 1, fail{} }
	both := func() (any, error) { return "x", error(fail{}) }
	outer := func() func() error { return func() error { return &fail{} } }
	own := func() fail { return fail{} }

	for _, v := range []any{concrete, pointer, wider, constant, pair, both, outer, outer(), own} {
		fmt.Println(funcType(v))
	}

	_, isError := any(pointer).(func() error)
	_, isAny := any(wider).(func() any)
	_, crossed := any(wider).(func() error)
	fmt.Println(isError, isAny, crossed)

	fmt.Println(funcType(pass(func() error { return &fail{} })), funcType(pass(func() any { return error(fail{}) })))
	fmt.Println(funcType(pass(func() int { return 1 })), funcType(pass(func() (int, error) { return 1, &fail{} })))

	for _, f := range each(func() any { return &fail{} }, func() any { return 1 }) {
		fmt.Println(funcType(f))
	}

	field := holder[func() error]{concrete}
	fmt.Println(funcType(field.v), funcType(field.get()))
}

func main() {
	arrays()
	nested()

	for _, v := range []any{[3]int{1}, [2]int{2}, [4]int{}, [2][3]int{}, [2][2]int{}, [2][4]int{}, [][3]int{{1}}, [][2]int{}, [][4]int{{1}},
		&[3]int{1, 2}, &[2]int{1, 3}, map[string][3]int{"a": {}}, map[[3]int]bool{}, map[[2]int]bool{{1}: true}} {
		fmt.Println(switches(v))
	}

	funcs()
	deep()
	generic()
	zeros()
	literals()
	failures()
}
