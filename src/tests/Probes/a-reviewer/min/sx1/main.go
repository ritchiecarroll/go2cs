// Syntax that gofmt keeps and people rarely write, part 1: parentheses in every place, comma-ok forms behind
// parentheses, labels, empty cases, odd if, for and switch headers. One line a group.
package main

import (
	"fmt"
	"strings"
)

type T struct{ n int }

func (t T) get() int  { return t.n }
func (t *T) inc()     { t.n++ }
func (t T) get2() int { return t.n * 2 }

type PT (int)

func add(a int, b int) int             { return a + b }
func two() (int, string)               { return 7, "s" }
func apply(f func(int) int, v int) int { return (f)(v) }

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	try("calls in parentheses", func() string {
		v := T{3}
		p := &v
		f := func(x int) int { return x + 1 }
		a := (f)(1)
		b := (v.get)()
		c := (*p).get()
		(&v).inc()
		(p.inc)()
		d := (fmt.Sprint)(1, 2)
		e := (func() int { return 3 })()
		g := (T.get)(v)
		(*T).inc(&v)
		h := (len)("abc") + (cap)([]int{1})
		i := (v).get2()
		return fmt.Sprint(a, b, c, d, e, g, h, i, v.n, apply((f), (2)))
	})
	try("conversions in parentheses", func() string {
		x := 65
		bs := ([]byte)("ab")
		sl := []int{1, 2}
		var t T
		return fmt.Sprint((int)(x), (float64)(3)/2, (*int)(nil) == nil, bs, (string)(bs), (string)(rune(x)), (func() int)(nil) == nil,
			(chan int)(nil) == nil, (T)(t), (*T)(&t) == &t, (int)(x), (map[string]int)(nil) == nil, (interface{})(x), ([2]int)(sl), (PT)(x), (any)(nil) == nil)
	})
	try("types in parentheses", func() string {
		var x (int) = 1
		var p *(int) = &x
		xs := [](int){1, 2}
		m := map[(string)](int){"a": 1}
		var f (func(int) int) = func(a int) int { return a * 2 }
		var c (chan (int)) = make((chan int), 1)
		c <- 4
		s := struct{ f (int) }{5}
		q := new((int))
		mk := make(([]int), 2)
		var a any = x
		kind := ""
		switch a.(type) {
		case (int):
			kind = "int"
		case (string), (*int):
			kind = "other"
		}
		v, ok := a.((int))
		return fmt.Sprint(x, *p, xs, m, f(3), <-c, s.f, *q, mk, kind, v, ok, add(1, 2))
	})
	try("range expressions in parentheses", func() string {
		xs := []int{5, 6}
		m := map[string]int{"k": 1}
		ch := make(chan int, 2)
		ch <- 1
		ch <- 2
		close(ch)
		var sb strings.Builder
		for i := range xs {
			fmt.Fprint(&sb, i)
		}
		for i := range 3 {
			fmt.Fprint(&sb, i)
		}
		for k, v := range m {
			fmt.Fprint(&sb, k, v)
		}
		for v := range ch {
			fmt.Fprint(&sb, v)
		}
		var i, v int
		for (i), (v) = range xs {
			fmt.Fprint(&sb, i, v)
		}
		for _, r := range "héy" {
			fmt.Fprint(&sb, string(r))
		}
		for i := range [2]int{} {
			fmt.Fprint(&sb, i)
		}
		for _, w := range []T{{1}, {2}} {
			fmt.Fprint(&sb, w.n)
		}
		return sb.String()
	})
	try("composite literals in conditions", func() string {
		t := T{1}
		var l []string
		if (T{1} == t) {
			l = append(l, "eq")
		}
		if t == (T{1}) {
			l = append(l, "eq2")
		}
		if v := (T{2}); v.n == 2 {
			l = append(l, "init")
		}
		switch (T{1}) {
		case t:
			l = append(l, "switch")
		}
		for _, v := range []T{{4}} {
			l = append(l, fmt.Sprint(v.n))
		}
		for i := (T{0}); i.n < 2; i.n++ {
			l = append(l, "loop")
		}
		if (struct{ a int }{1}) == (struct{ a int }{1}) {
			l = append(l, "anon")
		}
		if len([]int{1, 2}) == 2 && ([2]int{1, 2}) == [2]int{1, 2} {
			l = append(l, "arr")
		}
		return strings.Join(l, ",")
	})
	try("targets and operands in parentheses", func() string {
		x, y := 1, 2
		p := &x
		a := []int{1, 2, 3}
		s := &T{1}
		m := map[string]int{"k": 1}
		(x) = 5
		(x)++
		(*p)++
		(x) += 1
		(a[0]) = 9
		(a[(1)]) <<= 2
		(s.n) = 2
		(s).n++
		(m["k"])++
		(m)["j"] = 3
		x, (y) = x+1, 20
		z := &(x)
		w := *(&x) + (*(&y))
		neg := -(x) + (+(y))
		not := !(x > y)
		sl := (a)[(1):(3)]
		return fmt.Sprint(x, y, a, s.n, m, *z, w, neg, not, sl, (x), (a)[0], (s).n, (p) == z)
	})
	try("comma-ok forms behind parentheses", func() string {
		m := map[string]int{"k": 1}
		ch := make(chan int, 1)
		ch <- 5
		var a any = "s"
		v1, ok1 := (m["k"])
		v2, ok2 := (m)["x"]
		v3, ok3 := (<-ch)
		close(ch)
		v4, ok4 := <-(ch)
		v5, ok5 := (a.(string))
		v6, ok6 := (a).(int)
		var v7 int
		var ok7 bool
		v7, ok7 = (m["k"])
		(v7), (ok7) = m["zz"]
		if v, ok := (m["k"]); ok {
			v7 += v
		}
		q, r := (two())
		return fmt.Sprint(v1, ok1, v2, ok2, v3, ok3, v4, ok4, v5, ok5, v6, ok6, v7, ok7, q, r)
	})
	try("statements with parentheses", func() string {
		ch := make(chan int, 2)
		var l []string
		f := func(s string) { l = append(l, s) }
		func() {
			defer (f)("deferred")
			defer (func() { l = append(l, "closure") })()
			f("body")
		}()
		done := make(chan bool)
		go (func() { ch <- (1); done <- (true) })()
		<-(done)
		ch <- (2)
		var v int
		select {
		case (v) = <-(ch):
			f(fmt.Sprint("recv", v))
		}
		select {
		case w := (<-ch):
			f(fmt.Sprint("recv", w))
		default:
			f("none")
		}
		r := func() (int, int) { return (1), (2) }
		a, b := r()
		if a < b {
			f("lt")
		}
		switch a {
		case (1), (5):
			f("one")
		}
		for a < 3 {
			a++
		}
		return strings.Join(l, ",") + fmt.Sprint(a, b, T{(1)}, []int{(1), (2)}, map[string]int{("a"): (1)})
	})
	try("labels", func() string {
		var l []string
		i := 0
	Top:
		{
			i++
			if i < 3 {
				goto Top
			}
		}
		l = append(l, fmt.Sprint("block", i))
	Outer:
		for a := 0; a < 3; a++ {
		Inner:
			for b := 0; b < 3; b++ {
				switch {
				case b == 1:
					continue Inner
				case a == 1:
					continue Outer
				case a == 2:
					break Outer
				}
				l = append(l, fmt.Sprint(a, b))
			}
		}
	B:
		for j := 0; j < 5; j++ {
			if j == 1 {
				continue B
			}
			if j == 3 {
				break B
			}
			l = append(l, fmt.Sprint("j", j))
		}
		k := 0
	Sw:
		switch k {
		case 0:
			for {
				k++
				if k > 2 {
					break Sw
				}
			}
		}
		ch := make(chan int, 1)
		ch <- 1
	Sel:
		select {
		case <-ch:
			if k > 0 {
				break Sel
			}
			l = append(l, "not reached")
		}
		T := 5
		goto End
	End:
		l = append(l, fmt.Sprint("end", k, T))
		if k < 4 {
			k = 10
			goto Last
		}
		l = append(l, "skipped")
	Last:
		return strings.Join(l, ",")
	})
	try("empty cases and odd switches", func() string {
		var l []string
		x := 2
		var a any = 2.5
		switch x {
		}
		switch {
		}
		switch a.(type) {
		}
		switch x {
		case 1:
		case 2:
		default:
			l = append(l, "default")
		}
		switch x {
		default:
			l = append(l, "default first")
		case 2:
			l = append(l, "two")
			fallthrough
		case 3:
		case 4:
			l = append(l, "four")
		}
		switch v := a.(type) {
		default:
			_ = v
			l = append(l, fmt.Sprintf("%T", v))
		case int, string:
			l = append(l, fmt.Sprintf("basic %v", v))
		case nil:
		}
		switch y := x * 2; {
		case y > 3:
			l = append(l, "init only")
		}
		switch y := x; y {
		}
		switch x := x + 1; x {
		case 3:
			l = append(l, "shadow")
		}
		switch {
		case true:
		}
		switch true {
		case x > 1:
			l = append(l, "switch true")
		}
		switch a := a.(type) {
		case float64:
			l = append(l, fmt.Sprint(a+1))
		}
		select {
		default:
		}
		switch x {
		case 1, 2, 3:
			l = append(l, "list")
			fallthrough
		default:
			l = append(l, "fell")
		}
		return strings.Join(l, ",")
	})
	try("if and for headers", func() string {
		var l []string
		f := func() int { return 3 }
		if x := f(); x > 2 {
			l = append(l, "init")
		} else if y := x * 2; y > 100 {
			l = append(l, "no")
		} else if x, z := y+1, x; x > z {
			l = append(l, fmt.Sprint("chain", x, y, z))
		} else {
			l = append(l, fmt.Sprint(x, y, z))
		}
		if x := 1; true {
			l = append(l, fmt.Sprint(x))
		}
		if _, ok := map[int]int{}[1]; !ok {
			l = append(l, "miss")
		}
		i := 0
		for i < 2 {
			i++
		}
		for ; i < 4; i++ {
		}
		for j := 0; ; j++ {
			if j > 1 {
				l = append(l, fmt.Sprint("j", j))
				break
			}
		}
		for k := 0; k < 2; {
			k++
			i += k
		}
		for ; ; i++ {
			if i > 8 {
				break
			}
		}
		for {
			break
		}
		for range 2 {
			i++
		}
		for i := range 2 {
			i := i * 10
			l = append(l, fmt.Sprint(i))
		}
		for i, j := 0, 10; i < j; i, j = i+1, j-1 {
			if i == 4 {
				l = append(l, fmt.Sprint(i, j))
			}
		}
		for i := 0; i < 3; i++ {
			for i := 0; i < 2; i++ {
				_ = i
			}
			if i == 2 {
				l = append(l, "nested shadow")
			}
		}
		return strings.Join(l, ",") + fmt.Sprint(" ", i)
	})
}
