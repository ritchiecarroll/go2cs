// Declarations under a label, and names declared again inside.
package main

import "fmt"

func short() (n int) {
	i := 0
L:
	x := i * 2
	n += x
	if i++; i < 3 {
		goto L
	}
	{
		x := 100
		n += x
	}
	return
}

func vars() string {
	s := ""
	i := 0
Again:
	var x, y = i, "y"
	s += fmt.Sprint(x, y)
	for j := 0; j < 2; j++ {
		x := j + 10
		y := x * 2
		s += fmt.Sprint(x, y)
	}
	if i++; i < 2 {
		goto Again
	}
	return s
}

func loops() string {
	s := ""
Outer:
	for i := 0; i < 3; i++ {
		x := i
	Inner:
		for j := 0; j < 3; j++ {
			x := j * 10
			switch {
			case j == 1:
				continue Inner
			case i == 2:
				break Outer
			}
			s += fmt.Sprint(x)
		}
		s += fmt.Sprint(x)
	}
	x := "end"
	return s + x
}

func block() int {
	total := 0
Blk:
	{
		v := 1
		total += v
	}
	if total < 2 {
		goto Blk
	}
	v := 5
	if v > 0 {
		v := v * 2
		total += v
	}
	return total + v
}

func typed() string {
	n := 0
Top:
	type pair struct{ a, b int }
	const k = 3
	p := pair{n, k}
	n++
	if n < 2 {
		goto Top
	}
	f := func() string {
		p := pair{9, 9}
		return fmt.Sprint(p)
	}
	return fmt.Sprint(p) + f()
}

func closures() []int {
	var fs []func() int
	i := 0
Loop:
	v := i * i
	fs = append(fs, func() int { return v })
	if i++; i < 3 {
		goto Loop
	}
	var out []int
	for _, f := range fs {
		v := f()
		out = append(out, v)
	}
	return out
}

func sel() string {
	ch := make(chan int, 1)
	ch <- 4
	s := ""
Wait:
	select {
	case v := <-ch:
		s += fmt.Sprint(v)
		goto Wait
	default:
		v := "none"
		s += v
	}
	v := s
	return v
}

func main() {
	fmt.Println(1, short(), vars())
	fmt.Println(2, loops(), block())
	fmt.Println(3, typed(), closures(), sel())
}
