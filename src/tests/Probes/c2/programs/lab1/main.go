package main

import (
	"errors"
	"fmt"
)

func try(n int) error {
	if n < 2 {
		return errors.New("again")
	}
	return nil
}

// flock's try: an err in a block above the label, and one that the labeled statement declares.
func lock(open bool) (int, error) {
	n := 0
	if !open {
		err := try(5)
		if err != nil {
			return 0, err
		}
		if err := try(6); err != nil {
			return 0, err
		}
	}
retry:
	err := try(n)
	if err != nil {
		n++
		goto retry
	}
	return n, err
}

func nested(limit int) (out []int) {
	for i := range 2 {
		if i == 1 {
			total := 100
			out = append(out, total)
		}
		func() {
			last := -1
			out = append(out, last)
		}()
	again:
		total, last := len(out)+i, limit
		if total < last {
			out = append(out, total)
			goto again
		}
	}
	return out
}

func varLabel() string {
	{
		s := "inner"
		_ = s
	}
	k := 0
first:
second:
	var s string
	s += "x"
	if k++; k < 3 {
		if k == 1 {
			goto first
		}
		goto second
	}
	return fmt.Sprint(s, k)
}

func closure() []int {
	var fs []func() int
	k := 0
	for _, v := range []int{7} {
		fs = append(fs, func() int { return v })
	}
loop:
	v := k * 10
	fs = append(fs, func() int { v++; return v })
	if k++; k < 3 {
		goto loop
	}
	var out []int
	for _, f := range fs {
		out = append(out, f(), f())
	}
	return out
}

func looped() (n int) {
	if n == 0 {
		x := 4
		n += x
	}
outer:
	for x := 0; x < 3; x++ {
		for {
			if x == 1 {
				continue outer
			}
			n += x
			break
		}
	}
	return n
}

func main() {
	fmt.Println(lock(true))
	fmt.Println(lock(false))
	fmt.Println(nested(5))
	fmt.Println(varLabel(), closure(), looped())
}
