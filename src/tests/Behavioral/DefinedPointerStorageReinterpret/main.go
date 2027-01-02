// A defined pointer type's storage, read and written as a plain pointer: `(**int)(&pt)` with `type PT *int`, and the
// reverse, `(*PT)(&ip)` with `ip *int`. Go converts the two pointer types to each other because their underlying
// types are identical, and every arm aliases the one variable.
//
// RED at this commit: go2cs emits `Ꮡpt.Reinterpret<PT, ж<nint>>()`, and golib refuses it, because the
// generated PT is a class that wraps its box rather than a value type over it, so every arm panics. COORD
// ruled the direction 2026-12-15: PT becomes a single-field struct over ж<nint> that implements ICorePointer,
// plus golib's Holds mirror. This row turns green with that cut.
package main

import (
	"fmt"
	"os"
	"unsafe"
)

type PT *int

// done is a channel type of its own, whose storage is read as a plain channel's.
type done chan int

func setPT(p *PT, v *int) { *p = v }

func arm(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	if shape := os.Getenv("DEFINED_PTR_CHILD"); shape != "" {
		finalizerChild(shape)
		return
	}

	n, m := 7, 8
	var pt PT = &n
	var ip *int = &n

	arm("direct read", func() string { return fmt.Sprint(**(**int)(&pt)) })
	arm("unsafe read", func() string { return fmt.Sprint(**(**int)(unsafe.Pointer(&pt))) })
	arm("stored read", func() string { q := (**int)(unsafe.Pointer(&pt)); return fmt.Sprint(**q) })
	arm("direct write", func() string { *(**int)(&pt) = &m; r := *pt; pt = &n; return fmt.Sprint(r) })
	arm("stored write", func() string { q := (**int)(&pt); *q = &m; r := *pt; pt = &n; return fmt.Sprint(r) })
	arm("reverse read", func() string { return fmt.Sprint(*(*(*PT)(unsafe.Pointer(&ip)))) })
	arm("reverse write", func() string { *(*PT)(&ip) = &m; r := *ip; ip = &n; return fmt.Sprint(r) })
	arm("stored reverse", func() string {
		q := (*PT)(&ip)
		*q = &m
		r := *ip
		*q = nil
		z := ip == nil
		ip = &n
		return fmt.Sprint(r, z, **q)
	})
	arm("handed reverse", func() string { setPT((*PT)(&ip), &m); r := *ip; ip = &n; return fmt.Sprint(r) })
	arm("channel", func() string {
		c := make(chan int)
		q := (*done)(&c)
		*q = make(chan int, 3)
		return fmt.Sprint(cap(c), cap(*(*chan int)(q)))
	})
	arm("alias seen", func() string { q := (**int)(&pt); pt = &m; r := **q; pt = &n; return fmt.Sprint(r) })

	finalizerArm()
	nilArm()
	equalityArm()
	assertArm()
	reflectArm()
	holderArm()
	layoutArm()
	keptArm()
	genericArm()
	collectArm()
	childArm("nil")
	childArm("twice")
}
