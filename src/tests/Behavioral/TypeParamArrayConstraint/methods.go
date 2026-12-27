package main

import "fmt"

// The zeros a method and an exported function make: no array-dims companion reaches either.

type four interface{ ~[4]byte }

type store[T four] struct{ v T }

func (c *store[T]) Asserted(x any) T { v, _ := x.(T); return v }

func (c *store[T]) AssertedOK(x any) (v T, ok bool) { v, ok = x.(T); return }

func (c *store[T]) Made() []T { return make([]T, 2) }

func (c *store[T]) Grown() []T { var s []T; s = append(s, make([]T, 2)...); return s[:2] }

func (c *store[T]) Array() [2]T { var a [2]T; return a }

func (c *store[T]) Closed() T { d := make(chan T); close(d); return <-d }

func (c *store[T]) New() *T { return new(T) }

func (c *store[T]) Switch(x any) (r T) {
	switch v := x.(type) {
	case T:
		return v
	case nil:
		var z T
		return z
	}
	return
}

func storeAll[T four](label string) {
	c := &store[T]{}
	v, ok := c.AssertedOK("x")
	fmt.Println(label, c.Asserted(1), v, ok, c.Made(), c.Grown(), c.Array(), c.Closed(), *c.New(), c.Switch(nil), c.Switch(3), c.Switch(*c.New()))
	f := func() (T, error) { var z T; return z, nil }
	g, _ := f()
	h := func(ts ...T) int { return len(ts) }
	var arr [3]T
	arr[1][2] = 5
	m := map[string][2]T{}
	fmt.Println(g, h(), arr, m["q"], len(m["q"][1]))
	s := make([]T, 1, 4)
	s = s[:3]
	s = append(s, g)
	fmt.Println(s, any(g) == any(*new(T)), g == s[2])
}

func Declared[T four]() (T, []T, map[int]T) { var v T; return v, make([]T, 1), nil }

func Missed[T four](m map[int]T) T { return m[0] }

func methodArms() {
	storeAll[[4]byte]("array")
	storeAll[addr]("named")
	fmt.Println(Declared[[4]byte]())
	fmt.Println(Declared[addr]())
	fmt.Println(Missed(map[int][4]byte{}), Missed[addr](nil))
}
