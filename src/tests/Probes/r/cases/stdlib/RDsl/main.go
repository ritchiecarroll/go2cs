// unsafe.Slice over ONE variable of the element's own type (COORD 005734Z item 2), with n == 0 and n == 1.
package main

import (
	"fmt"
	"unsafe"
)

type holder struct{ p *int }

func arm(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n, m := 7, 8
	arm("pointer var", func() string {
		x := &n
		s := unsafe.Slice(&x, 1)
		s[0] = &m
		return fmt.Sprint(len(s), *x, *s[0])
	})
	arm("pointer field", func() string {
		st := holder{&n}
		s := unsafe.Slice(&st.p, 1)
		s[0] = &m
		return fmt.Sprint(len(s), *st.p)
	})
	arm("string var", func() string {
		str := "go"
		s := unsafe.Slice(&str, 1)
		s[0] = "cs"
		return fmt.Sprint(len(s), str)
	})
	arm("pointer struct var", func() string {
		h := holder{&n}
		s := unsafe.Slice(&h, 1)
		s[0].p = &m
		return fmt.Sprint(len(s), *h.p)
	})
	arm("pointer var n0", func() string {
		x := &n
		s := unsafe.Slice(&x, 0)
		return fmt.Sprint(len(s), cap(s), s == nil)
	})
	arm("int var", func() string {
		k := 7
		s := unsafe.Slice(&k, 1)
		s[0] = 9
		return fmt.Sprint(len(s), k)
	})
	arm("int var read", func() string {
		k := 7
		s := unsafe.Slice(&k, 1)
		k = 9
		return fmt.Sprint(s[0])
	})
	arm("int var n0", func() string {
		k := 7
		s := unsafe.Slice(&k, 0)
		return fmt.Sprint(len(s), cap(s), s == nil)
	})
}
