// A loop variable that a func literal of the loop's condition or post captures. Go gives each iteration a copy of its
// own, made before the post runs, and the post and the condition run on that copy.
package main

import "fmt"

type T struct{ n int }

func (t T) val() int   { return t.n }
func (t *T) inc(k int) { t.n += k }

func ok(f func() int, lim int) bool { return f() < lim }

func do(f func()) { f() }

func structCond() {
	for t := (T{0}); ok(func() int { return t.n }, 30); t.n += 10 {
		fmt.Println(t.n)
	}
}

func structCondCaptured() {
	var fs []func() int
	for t := (T{0}); ok(func() int { return t.n }, 30); t.n += 10 {
		fs = append(fs, func() int { t.n++; return t.n })
	}
	for _, f := range fs {
		fmt.Println(f(), f())
	}
}

func structPost() {
	for t := (T{0}); t.n < 30; do(func() { t.n += 10 }) {
		fmt.Println("post", t.n)
	}
}

func structInitLit() {
	for t, g := (T{0}), 1; ok(t.val, 3); t.inc(g) {
		fmt.Println("mv", t.n)
	}
}

func arr() {
	for a := [2]int{0, 5}; ok(func() int { return a[0] }, 3); a[0]++ {
		p := &a
		p[1]++
		fmt.Println(a)
	}
}

func whileForm() {
	t := T{0}
	for ok(func() int { return t.n }, 3) {
		t.n++
	}
	fmt.Println("while", t)
}

func intCond() {
	for i := 0; ok(func() int { return i }, 3); i++ {
		fmt.Println(i)
	}
}

func continued() {
	var fs []func() int
	for i, t := 0, (T{1}); ok(func() int { return t.n }, 200); i, t.n = i+1, t.n*3 {
		if i%2 == 1 {
			t.n++
			continue
		}
		fs = append(fs, func() int { return i*1000 + t.n })
		t.n += 2
	}
	for _, f := range fs {
		fmt.Println(f())
	}
}

func nested() {
outer:
	for t := (T{0}); ok(func() int { return t.n }, 3); do(func() { t.n++ }) {
		for u := (T{t.n}); ok(func() int { return u.n + t.n }, 9); do(func() { u.n += 2 }) {
			switch {
			case u.n == 3:
				continue
			case u.n > 4:
				continue outer
			}
			fmt.Println("nested", t.n, u.n)
		}
	}
}

func sliceCond() {
	for s := []int{}; ok(func() int { return len(s) }, 3); s = append(s, len(s)) {
		fmt.Println(s)
	}
}

// The post writes the next iteration's copy, so a closure saved by the condition keeps its own.
func savedInCond() {
	var fs []func() int
	keep := func(f func() int) bool { fs = append(fs, f); return f() < 2 }
	for t := (T{0}); keep(func() int { return t.n }); t.n++ {
		t.n += 0
	}
	for _, f := range fs {
		fmt.Println("saved", f())
	}
}

// A variable of a basic type has a copy for each iteration too, boxed or not.
func savedBasic() {
	var fs []func() int
	keep := func(f func() int, lim int) bool { fs = append(fs, f); return f() < lim }
	show := func(name string) {
		fmt.Print("saved ", name)
		for _, f := range fs {
			fmt.Print(" ", f())
		}
		fmt.Println()
		fs = nil
	}
	for i := 0; keep(func() int { return i }, 2); i++ {
	}
	show("int")
	for i := 0; keep(func() int { return i }, 2); i++ {
		if i == 1 {
			i += 5
		}
	}
	show("int written")
	for i := 0; i < 3; keep(func() int { return i }, 0) {
		i++
	}
	show("post")
	for s := "a"; keep(func() int { return len(s) }, 3); s += "b" {
		fs = append(fs, func() int { return 10 * len(s) })
	}
	show("string")
	for i, j := 0, 10; keep(func() int { return i + j }, 13); i, j = i+2, j-1 {
		q := &j
		_ = q
	}
	show("pair")
	for i := 0; i < 5; func() { i++; fs = append(fs, func() int { return i }) }() {
		if i%2 == 0 {
			continue
		}
		fs = append(fs, func() int { return 100 + i })
	}
	show("post write")
outer:
	for i := 0; keep(func() int { return i }, 3); i++ {
		for j := 0; keep(func() int { return 10*i + j }, 100); j++ {
			if j == i {
				continue outer
			}
			if i == 2 {
				break outer
			}
		}
	}
	show("nested")
}

func forClauses() {
	structCond()
	structCondCaptured()
	structPost()
	structInitLit()
	arr()
	whileForm()
	intCond()
	continued()
	nested()
	sliceCond()
	savedInCond()
	savedBasic()
}
