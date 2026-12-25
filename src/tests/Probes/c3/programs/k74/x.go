package main

import "fmt"

func h1(xs []any, ns []int) (fs []func() int) {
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

func init() {
	for _, g := range h1([]any{1, "s", 2.5, [2]int{1, 2}, []int{4, 5}}, []int{1, 2}) {
		fmt.Print(g(), " ")
	}
	fmt.Println()
}

func h3(xs []any) (fs []func() int) {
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

func init() {
	for _, g := range h3([]any{1.5, nil}) {
		fmt.Print(g(), " ")
	}
	fmt.Println()
}

func h4(ch chan int, ns []int) (fs []func() int) {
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

func init() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	for _, g := range h4(ch, []int{1, 2}) {
		fmt.Print(g(), " ")
	}
	fmt.Println()
}
