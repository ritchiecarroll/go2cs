package main

import "fmt"

func inc(p *int) { *p++ }

func f(x any, xs []int) (fs []func() int) {
	switch v := x.(type) {
	case int:
		inc(&v)
		for _, n := range xs {
			n += v
			fs = append(fs, func() int { return n })
		}
		fmt.Println("int", v)
	case string:
		p := &v
		*p += "!"
		for i, n := range xs {
			n += i
			i++
			fs = append(fs, func() int { return n * i })
		}
		for i := range 2 {
			i += 10
			fs = append(fs, func() int { return i })
		}
		fmt.Println(v)
	}
	return
}

func main() {
	for _, x := range []any{1, "s"} {
		for _, g := range f(x, []int{1, 2, 3}) {
			fmt.Print(g(), " ")
		}
		fmt.Println()
	}
}
