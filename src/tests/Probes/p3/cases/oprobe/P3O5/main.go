// Review probe: KnownIssues says a local variable may take a predeclared name. Each function uses the predeclared
// name first and then declares a local of that name.
package main

import "fmt"

func types() string {
	var a int = 1
	var b string = "b"
	var c error = fmt.Errorf("c")
	var d any = 2.5
	var e bool = true
	var f byte = 'f'
	var g rune = 'g'
	var h float64 = 1.5
	var i uint8 = 8
	var j uintptr = 9
	int := a + 1
	string := b + "!"
	error := c.Error()
	any := fmt.Sprint(d)
	bool := !e
	byte := f + 1
	rune := g + 1
	float64 := h * 2
	uint8 := i + 1
	uintptr := j + 1
	p := &int
	*p += 10
	string += "?"
	return fmt.Sprint(int, string, error, any, bool, byte, rune, float64, uint8, uintptr)
}

func funcs() string {
	xs := append([]int(nil), 1, 2)
	n := len(xs) + cap(xs[:1])
	m := make(map[string]int)
	q := new(int)
	lo, hi := min(1, 2), max(1, 2)
	cp := copy(xs, []int{9})
	delete(m, "k")
	ch := make(chan int)
	close(ch)
	clear(m)
	z := complex(1, 2)
	append := n + 1
	len := append + 1
	cap := len + 1
	make := cap + 1
	new := make + *q
	min := lo
	max := hi
	copy := cp
	delete := "d"
	close := func() string { return "closed" }
	clear := []int{1}
	complex := real(z)
	real := imag(z)
	imag := complex + real
	len++
	return fmt.Sprint(append, len, cap, make, new, min, max, copy, delete, close(), clear, complex, real, imag)
}

func values() (out string) {
	t, f := true, false
	const (
		a = 0
		b = 1
	)
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("recovered ", r)
		}
	}()
	true := "yes"
	false := 0
	iota := a + b
	recover := "not the builtin"
	print := func(s string) string { return "<" + s + ">" }
	println := print("p")
	if t && !f {
		panic := fmt.Sprint(true, false, iota, recover, println)
		out = panic
	}
	panic("really")
}

func params(int string, string int, len []bool, error func() error, any ...any) string {
	return fmt.Sprint(int, string, len[0], error(), any)
}

func named() (int float64, string []byte, nil2 error) {
	int = 1.5
	string = append(string, 's')
	return
}

type T struct{ int, string, len, error, any int }

func (t T) sum() int { return t.int + t.string + t.len + t.error + t.any }

func loops() string {
	s := ""
	for int, string := range []string{"a", "b"} {
		s += fmt.Sprint(int, string)
	}
	for len := 0; len < 2; len++ {
		s += fmt.Sprint(len)
	}
	if error, any := fmt.Errorf("e"), 3; any > 2 {
		s += error.Error()
	}
	switch int := len(s); {
	case int > 3:
		s += fmt.Sprint(" long ", int)
	}
	return s
}

func main() {
	fmt.Println("01", types())
	fmt.Println("02", funcs())
	fmt.Println("03", values())
	fmt.Println("04", params("i", 2, []bool{true}, func() error { return nil }, 1, "a"))
	fmt.Println(named())
	fmt.Println("06", T{1, 2, 3, 4, 5}.sum(), T{int: 1, any: 2}.sum(), loops())
}
