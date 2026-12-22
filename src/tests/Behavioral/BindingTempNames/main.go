package main

import "fmt"

// A variable whose address is taken is declared from a numbered temp of the same name, and so is a loop variable the
// loop body writes. One of the two can be in the scope of the other.

func inside(xs []any, ns []int) (fs []func() int) {
	for _, x := range xs {
		switch v := x.(type) {
		case float64:
			p := &v
			*p++
			for _, v := range ns {
				v++
				fs = append(fs, func() int { return v })
			}
			fmt.Println(v)
		case int:
			for _, v := range ns {
				v++
				fs = append(fs, func() int { return v })
			}
			fs = append(fs, func() int { v++; return v })
		case string:
			fs = append(fs, func() int { v += "x"; return len(v) })
			for v := range ns {
				v++
				fs = append(fs, func() int { v++; return v })
			}
		case [2]int:
			for _, v := range v {
				v++
				fs = append(fs, func() int { v++; return v })
			}
			p := &v
			fmt.Println(*p)
		case []int:
			for v := range v {
				v++
				fs = append(fs, func() int { v++; return v })
			}
			p := &v
			for i := range *p {
				for v := range 1 {
					v += i
					fs = append(fs, func() int { return v })
				}
			}
			fmt.Println(len(*p))
		}
	}
	return
}

func around(xs []any) (fs []func() int) {
	for _, v := range xs {
		if v == nil {
			v = 9.5
		}
		switch v := v.(type) {
		case float64:
			p := &v
			*p++
			fs = append(fs, func() int { return int(v) })
		}
	}
	for i, r := range "ab" {
		r++
		i++
		switch i := any(i).(type) {
		case int:
			q := &i
			*q++
			fs = append(fs, func() int { return i + int(r) })
		}
	}
	return
}

func received(ch chan int, ns []int) (fs []func() int) {
	for range 2 {
		select {
		case v := <-ch:
			p := &v
			*p++
			for _, v := range ns {
				v++
				fs = append(fs, func() int { return v })
			}
			fmt.Println(*p)
		}
	}
	return
}

func table(xs []any) (fs []func() int) {
	for _, x := range xs {
		if x == nil {
			x = 9.5
		}
		switch v := x.(type) {
		case float64:
			p := &v
			*p++
			fs = append(fs, func() int { return int(v) })
		case int:
			p := &v
			*p--
			fs = append(fs, func() int { return v })
		}
	}
	return
}

func receivedInLoop(ch chan int, ns []int) (n int) {
	for _, k := range ns {
		k *= 10
		select {
		case v := <-ch:
			p := &v
			*p += k
			n += v
		}
	}
	return
}

func call(fs []func() int) {
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}

func main() {
	call(inside([]any{1, "s", 2.5, [2]int{1, 2}, []int{4, 5}}, []int{1, 2}))
	call(around([]any{1.5, nil}))
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	call(received(ch, []int{1, 2}))
	call(table([]any{1.5, nil, 7}))
	ch <- 1
	ch <- 2
	fmt.Println(receivedInLoop(ch, []int{1, 2}))
}
