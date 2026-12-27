package main

import "fmt"

// A call in the operand makes Go evaluate all of it: the index is checked and the pointer read, though the length is the type's.
type grid struct {
	m  [2][5]int
	s  [][6]int
	ps [2]*[4]byte
}

func (t *grid) self() *grid { return t }

var asked string

func at(i int) int { asked += fmt.Sprint(i, ";"); return i }

func evaluated(name string, length func() int) {
	asked = ""
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, r, asked)
		}
	}()
	n := length()
	fmt.Println(name, n, asked)
}

func behindCalls() {
	t, none := &grid{s: make([][6]int, 1)}, (*grid)(nil)
	evaluated("in range", func() int { return len(t.m[at(1)]) })
	evaluated("past the end", func() int { return len(t.m[at(2)]) })
	evaluated("negative", func() int { return cap(t.m[at(-1)]) })
	evaluated("nil struct", func() int { return len(none.m[at(1)]) })
	evaluated("slice", func() int { return len(t.s[at(3)]) })
	evaluated("method", func() int { return len(t.self().m[at(4)]) })
	evaluated("pointers", func() int { return len(t.ps[at(1)]) + len(t.ps[at(2)]) })
	evaluated("two", func() int { a, b := len(t.m[at(1)]), len(none.m[at(0)]); return a + b })
	evaluated("expression", func() int { return 10*len(t.m[at(2)]) + 1 })
	evaluated("range", func() (n int) {
		for range t.m[at(7)] {
			n++
		}
		return
	})
	evaluated("no call", func() int { return len(none.m[1]) })
}
