package main

import (
	"errors"
	"fmt"
	"strings"
)

type T struct {
	n   int
	err error
}

func (t *T) step() bool { t.n++; return t.n < 4 }
func f1(x int) (r string) {
	switch y := x * 2; {
	case y > 10 && x != 9:
		r += "big "
		fallthrough
	case y == 4:
		r += "four "
		if x == 7 {
			break
		}
		r += "after "
		fallthrough
	default:
		r += "def "
	case y < 0:
		r += "neg "
		return r + "ret"
	}
	return r + "end"
}
func f2(s string) (out []string) {
scan:
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case ' ':
			continue scan
		case '#':
			break scan
		case '"':
			j := i + 1
			for ; j < len(s); j++ {
				if s[j] == '\\' {
					j++
					continue
				}
				if s[j] == '"' {
					out = append(out, s[i:j+1])
					i = j
					continue scan
				}
			}
			out = append(out, "unterminated")
			return
		default:
			j := i
			for j < len(s) && !strings.ContainsRune(" #\"", rune(s[j])) {
				j++
			}
			out = append(out, s[i:j])
			i = j - 1
		}
	}
	return out
}
func f3(n int) (s string) {
	i := 0
loop:
	if i < n {
		s += fmt.Sprint(i)
		i++
		if i == 3 {
			goto done
		}
		goto loop
	}
	s += "full"
done:
	return s + "!"
}
func f4() (s string) {
	for i, j := 0, 10; i < j; i, j = i+1, j-2 {
		defer func() { s += fmt.Sprint("|", i, j) }()
		if i == 2 {
			continue
		}
		s += fmt.Sprint(i+j, ",")
	}
	return s
}
func f5(k int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			switch x := r.(type) {
			case error:
				err = errors.Join(err, x)
			case string:
				err = errors.New("str:" + x)
			default:
				panic(fmt.Sprint("re:", x))
			}
		}
	}()
	defer func() {
		if k == 3 {
			defer func() { recover() }()
			panic("swallowed")
		}
	}()
	switch k {
	case 0:
		return errors.New("plain")
	case 1:
		panic("one")
	case 2:
		panic(errors.New("two"))
	case 3:
		err = errors.New("three")
		return
	case 4:
		var a []int
		_ = a[k]
	case 5:
		panic(5)
	}
	return nil
}
func f6(m map[string]int) (tot int) {
	for k, v := range m {
		if k == "skip" {
			continue
		}
		if v < 0 {
			delete(m, k)
			continue
		}
		tot += v
	}
	return
}
func f7(xs []int) string {
	var b strings.Builder
	for i := range xs {
		if i > 0 {
			b.WriteString(",")
		}
		switch x := xs[i]; {
		case x == 0:
			b.WriteString("z")
		case x&1 == 1:
			if x > 5 {
				b.WriteString("O")
				break
			}
			b.WriteString("o")
		case x < 0:
			b.WriteString("-")
		default:
			b.WriteByte(byte('0' + x))
		}
	}
	return b.String()
}
func f8(a any) (res string) {
	switch v := a.(type) {
	case int:
		if v > 5 {
			res = "gt"
			break
		}
		for {
			v++
			if v > 5 {
				break
			}
		}
		res = fmt.Sprint(v)
	case string, []byte:
		switch w := v.(type) {
		case string:
			res = w + "!"
		case []byte:
			res = string(w) + "?"
		}
	case interface{ step() bool }:
		n := 0
		for v.step() {
			n++
		}
		res = fmt.Sprint("steps", n)
	case error, fmt.Stringer:
		_, isErr := v.(error)
		res = fmt.Sprint("iface", isErr)
	}
	return
}
func f9() (x int, s string) {
	x, s = 1, "a"
	{
		x, y := 5, 6
		x += y
		s += fmt.Sprint(x)
	}
	if x := x + 10; x > 10 {
		s += fmt.Sprint(x)
		x := "inner"
		s += x
	} else if y := x; y > 0 {
		s += "no"
	}
	for x := x; x < 3; x++ {
		x := x * 10
		s += fmt.Sprint(x)
	}
	x, z := 7, 8
	return x + z, s
}
func f10() string {
	fs := map[string]func(...int) int{}
	fs["sum"] = func(a ...int) (t int) {
		for _, v := range a {
			t += v
		}
		return
	}
	fs["rec"] = func(a ...int) int {
		if len(a) == 0 {
			return 0
		}
		return a[0]*2 + fs["rec"](a[1:]...)
	}
	return fmt.Sprint(fs["sum"](1, 2, 3), fs["rec"](1, 2, 3), fs["sum"]())
}
func f11() (r []int) {
	x := 0
	inc := func() int { x++; return x }
	r = append(r, inc(), inc(), x)
	a := []int{0, 0, 0, 0, 0}
	a[inc()] = inc()
	r = append(r, a...)
	x, y := inc(), inc()
	r = append(r, x, y)
	if v := inc(); v > 0 && inc() > 0 || inc() > 0 {
		r = append(r, x)
	}
	p := &x
	*p++
	func() { *p *= 2; x++ }()
	r = append(r, x, *p)
	return
}
func f12(n int) (s string) {
	for {
		for {
			n++
			if n%2 == 0 {
				break
			}
			if n > 7 {
				return s
			}
			s += fmt.Sprint(n)
		}
		s += "."
		select {
		default:
			if n > 4 {
				break
			}
			s += "s"
		}
	}
}

func main() {
	for _, x := range []int{2, 7, 9, 6, -1, 0} {
		fmt.Println(x, f1(x))
	}
	for _, s := range []string{`a "b c" d # e`, `"x\"y" z`, `"oops`, "", "a\"b\"c"} {
		fmt.Printf("%q\n", f2(s))
	}
	fmt.Println(f3(2), f3(5), f4())
	for k := range 7 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("escaped", r)
				}
			}()
			fmt.Println(k, f5(k))
		}()
	}
	m := map[string]int{"a": 1, "skip": 5, "neg": -1, "b": 2}
	fmt.Println(f6(m), len(m), f7([]int{0, 1, 7, 4, -2, -3}))
	fmt.Println(f8(9), f8(2), f8("s"), f8([]byte("b")), f8(&T{}), f8(errors.New("")), f8(1.5) == "")
	fmt.Println(f9())
	fmt.Println(f10(), f11(), f12(0))
}
