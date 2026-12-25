// Review probe: x++ whose operand needs declarations ahead of it, in places where "ahead" is not the statement before.
package main

import "fmt"

type box struct {
	at    int
	calls int
}

func (b *box) bump() int { b.at++; b.calls++; return 1 }

type obj struct{ n int }

func (o obj) Get() int { return o.n }

var kept []func() int

func store(f func() int) int { kept = append(kept, f); return 0 }

func try(f func() bool) int {
	if f() {
		return 0
	}
	return 1
}

func main() {
	xs := make([]int, 8)
	b := &box{}

	// 01 else-if init: the operand's call must not run when the first branch is taken.
	for _, c := range []bool{true, false} {
		if c {
			fmt.Println("01 first branch")
		} else if xs[b.at+b.bump()]++; xs[1] > 0 {
			fmt.Println("01 second branch", xs)
		}
	}
	fmt.Println("01 calls", b.calls)

	// 02 the same with +=, for comparison.
	b = &box{}
	xs = make([]int, 8)
	for _, c := range []bool{true, false} {
		if c {
			fmt.Println("02 first branch")
		} else if xs[b.at+b.bump()] += 1; xs[1] > 0 {
			fmt.Println("02 second branch", xs)
		}
	}
	fmt.Println("02 calls", b.calls)

	// 03 a labeled x++ reached by goto.
	b = &box{}
	xs = make([]int, 8)
	n := 0
again:
	xs[b.at+b.bump()]++
	n++
	if n < 3 {
		goto again
	}
	fmt.Println("03", xs, b.calls)

	// 04 a labeled x += 1 reached by goto.
	b = &box{}
	xs = make([]int, 8)
	n = 0
more:
	xs[b.at+b.bump()] += 1
	n++
	if n < 3 {
		goto more
	}
	fmt.Println("04", xs, b.calls)

	// 05 else-if init with a method value's receiver copy and a captured variable.
	o := obj{1}
	wants := []int{1, 2, 4}
	for i := range wants {
		if i == 0 {
			fmt.Println("05 zero")
		} else if xs[store(o.Get)+try(func() bool { return wants[i] == i+1 })]++; xs[0] > 100 {
			fmt.Println("05 never")
		}
		o.n += 10
	}
	fmt.Print("05 kept")
	for _, f := range kept {
		fmt.Print(" ", f())
	}
	fmt.Println(" ", xs)

	// 06 a for post in a loop with continue, break and a label.
	b = &box{}
	xs = make([]int, 8)
outer:
	for i := 0; i < 4; xs[b.at+b.bump()]++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				i++
				continue outer
			}
			if i == 3 {
				break outer
			}
		}
	}
	fmt.Println("06", xs, b.calls)

	// 07 a case body, a default body and a select body.
	b = &box{}
	xs = make([]int, 8)
	ch := make(chan int, 1)
	ch <- 1
	switch b.at {
	case 0:
		xs[b.at+b.bump()]++
		fallthrough
	default:
		xs[b.at+b.bump()]--
	}
	select {
	case <-ch:
		xs[b.at+b.bump()]++
	}
	fmt.Println("07", xs, b.calls)

	// 08 the pointer forms.
	b = &box{}
	arr := [8]int{}
	p := &arr
	p[b.at+b.bump()]++
	(*p)[b.at+b.bump()]++
	q := &arr[b.at+b.bump()]
	*q++
	fmt.Println("08", arr, b.calls)

	// 09 an if with an else whose init holds the statement, inside a func literal that is deferred.
	b = &box{}
	xs = make([]int, 8)
	func() {
		defer func() {
			if xs[b.at+b.bump()]++; xs[1] == 1 {
				fmt.Println("09 deferred", xs)
			} else if xs[b.at+b.bump()]--; true {
				fmt.Println("09 never")
			}
		}()
	}()
	fmt.Println("09 calls", b.calls)
}
