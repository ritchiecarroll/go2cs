package main

import (
	"fmt"
	"iter"
)

type c struct{ n int }

func (x c) get() int { return x.n }

func system(f func()) { f() }

// The shape of runtime.ReadTrace: the label stands on the declaration.
func labelOnDecl() (buf []int) {
	n := 0
	var keep []func() bool
top:
	var park bool
	system(func() {
		n++
		park = n < 3
		buf = append(buf, n)
	})
	keep = append(keep, func() bool { return park })
	if park {
		goto top
	}
	for _, k := range keep {
		fmt.Print(k(), " ")
	}
	return buf
}

func twoLabelsOneStmt() {
	var fs []func() int
	i := 0
a:
b:
	x := i
	fs = append(fs, func() int { return x })
	i++
	if i == 1 {
		goto a
	}
	if i < 4 {
		goto b
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func endLabel(n int) {
	i := 0
	var fs []func() int
again:
	x := i
	fs = append(fs, func() int { x += 10; return x })
	i++
	if i < n {
		goto again
	}
	for _, f := range fs {
		fmt.Print(f(), " ", f(), " ")
	}
	if n > 2 {
		goto end
	}
	fmt.Print("small ")
end:
	// A comment before the end.
}

// An unnamed variable declaration and a group.
func group() {
	i := 0
	var fs []func() string
again:
	var (
		a    = i
		b, _ = i * 2, 0
		s    string
	)
	const k = 5
	type pair struct{ x, y int }
	p := pair{a, b}
	fs = append(fs, func() string { s += "z"; return fmt.Sprint(a, b, s, k, p) })
	if i++; i < 3 {
		goto again
	}
	for _, f := range fs {
		f()
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func overFunc() {
	pass := 0
	var fs []func() int
again:
	base := pass * 100
	for v := range seq(5) {
		fs = append(fs, func() int { return base + v })
		if v == 2 && pass < 2 {
			pass++
			goto again
		}
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func inLiteral() func() int {
	return func() int {
		i := 0
		sum := 0
		var fs []func() int
	again:
		x := i
		fs = append(fs, func() int { return x })
		i++
		if i < 4 {
			goto again
		}
		for _, f := range fs {
			sum = sum*10 + f()
		}
		return sum
	}
}

func generic[T any](vs ...T) (out []T) {
	i := 0
	var fs []func() T
again:
	v := vs[i]
	fs = append(fs, func() T { return v })
	i++
	if i < len(vs) {
		goto again
	}
	for _, f := range fs {
		out = append(out, f())
	}
	return
}

func inLoopAndSwitch() {
	var fs []func() int
	for o := 0; o < 2; o++ {
		i := 0
	again:
		switch y := i * 10; {
		case i < 2:
			j := 0
		inner:
			z := y + j
			fs = append(fs, func() int { return o*1000 + z })
			j++
			if j < 2 {
				goto inner
			}
			i++
			goto again
		default:
			if o == 0 {
				continue
			}
			break
		}
		g := c{o}
		fs = append(fs, g.get)
		if i++; i < 5 {
			goto again
		}
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func shared() {
	total := 0
	i := 0
	var fs []func()
again:
	step := i
	{
		step := step * 2
		fs = append(fs, func() { total += step })
	}
	fs = append(fs, func() { total += step * 100; step++ })
	i++
	if i < 4 {
		goto again
	}
	for _, f := range fs {
		f()
	}
	for _, f := range fs {
		f()
	}
	fmt.Println(total)
}

func addressed() {
	i := 0
	var ps []*int
	var fs []func() int
again:
	x, y := i, [2]int{i, i}
	ps = append(ps, &x, &y[1])
	fs = append(fs, func() int { return x + y[1] })
	y[0]++
	i++
	if i < 3 {
		goto again
	}
	for _, p := range ps {
		*p += 7
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func deferIn() (r int) {
	i := 1
again:
	x := i
	defer func() { r = r*10 + x }()
	i++
	if i < 5 {
		goto again
	}
	return 9
}

// Written before the label, read in the loop, written again after the literal.
func snapshot() {
	v := 1
	i := 0
	var fs []func() int
again:
	v *= 3
	fs = append(fs, func() int { return v })
	i++
	if i < 3 {
		goto again
	}
	fmt.Println(fs[0](), fs[2]())
}

func snapshotStruct() {
	v := c{1}
	i := 0
	var fs []func() int
again:
	v.n += 5
	m := v.get
	fs = append(fs, func() int { return v.get()*100 + m() })
	i++
	if i < 3 {
		goto again
	}
	fmt.Println(fs[0](), fs[1](), fs[2]())
}

func main() {
	fmt.Println(labelOnDecl())
	twoLabelsOneStmt()
	endLabel(3)
	fmt.Println()
	endLabel(2)
	fmt.Println()
	group()
	overFunc()
	fmt.Println(inLiteral()())
	fmt.Println(generic("a", "b", "c"), generic(1, 2))
	inLoopAndSwitch()
	shared()
	addressed()
	fmt.Println(deferIn())
	snapshot()
	snapshotStruct()
}
