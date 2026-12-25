// The struct and array views over a defined pointer type the fold refuses (COORD 005734Z items 3 and 4).
package main

import (
	"fmt"
	"unsafe"
)

type PT *int

type withPT struct {
	a PT
	b int
}

type withIP struct {
	a *int
	b int
}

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
	arm("struct view var", func() string {
		w := withPT{PT(&n), 5}
		v := (*withIP)(unsafe.Pointer(&w))
		return fmt.Sprint(*v.a, v.b)
	})
	arm("struct view elem", func() string {
		s := []withPT{{PT(&n), 5}}
		v := (*withIP)(unsafe.Pointer(&s[0]))
		return fmt.Sprint(*v.a, v.b)
	})
	arm("struct view back", func() string {
		w := withIP{&n, 5}
		v := (*withPT)(unsafe.Pointer(&w))
		return fmt.Sprint(*v.a, v.b)
	})
	arm("array view", func() string {
		a := [2]PT{PT(&n), PT(&m)}
		v := (*[2]*int)(unsafe.Pointer(&a))
		return fmt.Sprint(*v[0], *v[1])
	})
	arm("array view elem", func() string {
		s := []PT{PT(&n), PT(&m)}
		v := (*[2]*int)(unsafe.Pointer(&s[0]))
		return fmt.Sprint(*v[0], *v[1])
	})
	arm("scalar only var", func() string {
		w := withPT{PT(&n), 5}
		v := (*withIP)(unsafe.Pointer(&w))
		return fmt.Sprint(v.b)
	})
	arm("scalar only back", func() string {
		w := withIP{&n, 5}
		v := (*withPT)(unsafe.Pointer(&w))
		return fmt.Sprint(v.b)
	})
	arm("write then read", func() string {
		w := withPT{PT(&n), 5}
		v := (*withIP)(unsafe.Pointer(&w))
		v.a = &m
		v.b = 6
		return fmt.Sprint(*w.a, w.b)
	})
	arm("field address", func() string {
		w := withPT{PT(&n), 5}
		v := (*withIP)(unsafe.Pointer(&w))
		p := &v.b
		return fmt.Sprint(*p)
	})
	arm("inline read", func() string {
		w := withPT{PT(&n), 5}
		return fmt.Sprint((*withIP)(unsafe.Pointer(&w)).b)
	})
	arm("scalar write", func() string {
		w := withPT{PT(&n), 5}
		v := (*withIP)(unsafe.Pointer(&w))
		v.b = 6
		return fmt.Sprint(w.b)
	})
}
