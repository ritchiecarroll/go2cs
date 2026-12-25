package main

import (
	"errors"
	"fmt"
)

var G = 1

func do(f func()) int         { f(); return 1 }
func do2(f func()) (int, int) { f(); return 1, 2 }
func wrap(f func()) any       { f(); return 3 }
func put(s []int, i int)      { s[i] += 100 }
func try(f func()) error      { f(); return nil }
func fail(f func()) error     { f(); return errors.New("inner") }

// forward: a literal inside the shadow's own initialiser writes the OUTER variable
func forward() {
	x := 1
	{
		x := do(func() { x = 5 })
		_ = x
	}
	fmt.Println("block", x)
	y := 1
	if y := do(func() { y = 5 }); y > 0 {
		fmt.Println("if inner", y)
	}
	z := 1
	for z := do(func() { z = 9 }); z < 2; z++ {
	}
	w := 1
	switch w := do(func() { w = 3 }); w {
	case 1:
		fmt.Println("switch inner", w)
	}
	fmt.Println("headers", y, z, w)
	a, b := 1, 1
	{
		a, b := do2(func() { a, b = 5, 6 })
		_, _ = a, b
	}
	fmt.Println("two", a, b)
	v := 1
	{
		var v = do(func() { v = 7 })
		var u int = do(func() { v += 10 })
		var v2 = v
		fmt.Println("var inner", v, u, v2)
	}
	fmt.Println("var", v)
	t := 1
	switch t := wrap(func() { t = 7 }).(type) {
	case int:
		fmt.Println("type switch inner", t)
	}
	k := 1
	switch k2 := do(func() { k = 8 }); q := any(k2).(type) {
	case int:
		fmt.Println("type switch init", q, k)
	}
	fmt.Println("type switch", t, k)
	G := do(func() { G = 5 })
	fmt.Println("package var shadow", G)
	m := 1
	{
		m := 2
		{
			m := do(func() { m = 30 })
			fmt.Println("three levels inner", m)
		}
		fmt.Println("three levels mid", m)
	}
	fmt.Println("three levels outer", m)
}

func showG() { fmt.Println("package var", G) }

// reverse: every write here must reach the SHADOW
func reverse() {
	x := 1
	{
		x := 2
		x = 3
		f := func() { x += 4 }
		f()
		g := func() int { x *= 10; return x }
		fmt.Println("block shadow", g(), x)
	}
	fmt.Println("block outer", x)
	if x := 2; x > 0 {
		x = 5
		func() { x++ }()
		fmt.Println("if body", x)
	}
	if x := 2; x > 5 {
		fmt.Println("no")
	} else {
		x = 8
		func() { x++ }()
		fmt.Println("else", x)
	}
	if x := 2; x > 5 {
	} else if y := x + 1; y > 0 {
		x = y * 10
		func() { x, y = x+1, y+1 }()
		fmt.Println("else if", x, y)
	} else {
		x = -1
	}
	fmt.Println("after ifs", x)
	sum := 0
	i := 100
	for i := 0; i < 3; i++ {
		func() { i += 0; sum += i }()
	}
	for i := 0; i < 6; func() { i += 2 }() {
		sum += 10
	}
	for i := 0; i < 3; i = i + do(func() { sum += 1000 }) {
		i := i * 2
		i++
		sum += i * 100
	}
	fmt.Println("for", sum, i)
	switch x := 2; x {
	case 2:
		x = 9
		func() { x++ }()
		fmt.Println("switch body", x)
	}
	switch v := any(x).(type) {
	case int:
		v = 5
		func() { v++ }()
		fmt.Println("type switch body", v)
	}
	fmt.Println("after switches", x)
	{
		x := func() int { x = 5; return 7 }()
		func() { x = 9 }()
		h := func() { x++ }
		h()
		fmt.Println("mixed shadow", x)
	}
	fmt.Println("mixed outer", x)
	{
		x := func() int { x := 50; x++; return x }()
		y := func(x int) int { x = 5; return x + 1 }(2)
		fmt.Println("own x", x, y)
	}
	fmt.Println("own x outer", x)
	var fs []func() int
	{
		x := 10
		fs = append(fs, func() int { x++; return x })
	}
	x = 100
	fmt.Println("stored", fs[0](), fs[0](), x)
	xs := []int{4, 5}
	j, v := -1, -1
	for j, v := range xs {
		v += 10
		func() { j += 100 }()
		fmt.Println("range body", j, v)
	}
	fmt.Println("range outer", j, v)
}

// nothing declared in the header: the outer variable is the only one
func headers() {
	s := []int{1, 2, 3}
	i := 1
	if s[i] = 5; s[i] > 0 {
		fmt.Println("if assign", s)
	}
	if put(s, i); s[i] > 100 {
		fmt.Println("if call", s)
	}
	x := 1
	if x++; x > 1 {
		x += 10
	}
	switch x = x * 2; x {
	case 24:
		x++
	}
	for x = 0; x < 3; x++ {
	}
	if do(func() { x += 5 }); x > 0 {
		func() { x *= 2 }()
	}
	switch func() { i = 2 }(); i {
	case 2:
		s[i]++
	}
	fmt.Println("headers", x, i, s)
}

// the idiom: an inner err declared by a call whose literal sets the function's named result
func named(inner bool) (err error) {
	call := try
	if inner {
		call = fail
	}
	if err := call(func() { err = errors.New("outer") }); err != nil {
		return fmt.Errorf("wrapped %w", err)
	}
	return
}

func namedCount() (n int, err error) {
	for i := 0; i < 3; i++ {
		if n, err := do2(func() { n += 10 }); err > n {
			_ = n
		}
	}
	if _, err := 1, fail(func() { err = errors.New("set by literal") }); err != nil {
		n++
	}
	return
}

func sel() {
	ch := make(chan int, 1)
	v := 1
	ch <- 7
	select {
	case v := <-ch:
		v += 1
		func() { v *= 2 }()
		fmt.Println("select body", v)
	default:
		v = -5
	}
	select {
	case v := <-ch:
		_ = v
	default:
		v = 50
		func() { v++ }()
	}
	fmt.Println("select outer", v)
}

func main() {
	forward()
	showG()
	reverse()
	headers()
	fmt.Println("named", named(false), named(true))
	fmt.Println(namedCount())
	sel()
}
