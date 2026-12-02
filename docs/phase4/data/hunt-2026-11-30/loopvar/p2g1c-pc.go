package main

import "fmt"

func bump(p *int) { *p += 10 }

func concreteCopy(start [2]int) [][2]int {
	var fs []func() [2]int
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		copy(a[1:], []int{a[1] + 10})
	}
	var out [][2]int
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func concretePtr(start [2]int) [][2]int {
	var fs []func() [2]int
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		bump(&a[1])
	}
	var out [][2]int
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

type cell struct{ i, n int }

func structPtr() []cell {
	var fs []func() cell
	for c := (cell{}); c.i < 3; c.i++ {
		fs = append(fs, func() cell { return c })
		bump(&c.n)
	}
	var out []cell
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func rangeElem() [2]int {
	var a [2]int
	for a[1] = range 4 {
	}
	return a
}

func main() {
	fmt.Println("concrete copy:", concreteCopy([2]int{0, 5}))
	fmt.Println("concrete ptr:", concretePtr([2]int{0, 5}))
	fmt.Println("struct ptr:", structPtr())
	fmt.Println("range elem:", rangeElem())
}
