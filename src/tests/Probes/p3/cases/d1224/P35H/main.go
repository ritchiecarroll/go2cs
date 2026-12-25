// A declaration under a label, after a block that declares the same name.
package main

import "fmt"

func above(n int) (s string) {
	if n > 0 {
		err := "inner"
		s += err
		if n > 1 {
			goto skip
		}
	}
	s += "mid"
skip:
	err := "outer" + s
	return err
}

func loopAbove() (s string) {
	for i := 0; i < 2; i++ {
		v := i * 2
		s += fmt.Sprint(v)
	}
	i := 0
again:
	v := i + 100
	s += fmt.Sprint(v)
	if i++; i < 2 {
		goto again
	}
	return
}

func litAbove() int {
	f := func() int { x := 3; return x }
	n := 0
top:
	x := f() + n
	if n++; n < 2 {
		goto top
	}
	return x
}

func twoLabels(n int) string {
	{
		a, b := 1, 2
		_ = a + b
	}
first:
	a := n
second:
	var b = a * 2
	if n++; n < 3 {
		goto first
	}
	if b < 0 {
		goto second
	}
	return fmt.Sprint(a, b)
}

func switches(x any) string {
	switch v := x.(type) {
	case int:
		v++
		x = v
	case string:
		v += "!"
		x = v
	}
	for _, v := range []int{1} {
		_ = v
	}
	k := 0
out:
	v := fmt.Sprint(x, k)
	if k++; k < 2 {
		goto out
	}
	return v
}

func captured() []string {
	var fs []func() string
	{
		w := "blk"
		fs = append(fs, func() string { return w })
	}
	i := 0
more:
	w := fmt.Sprint("w", i)
	fs = append(fs, func() string { return w })
	if i++; i < 2 {
		goto more
	}
	var out []string
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func main() {
	fmt.Println(1, above(0), above(1), above(2))
	fmt.Println(2, loopAbove(), litAbove(), twoLabels(0))
	fmt.Println(3, switches(1), switches("s"), switches(2.5), captured())
}
