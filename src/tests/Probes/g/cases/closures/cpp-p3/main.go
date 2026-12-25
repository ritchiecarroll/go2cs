package main

import (
	"fmt"
	"unsafe"
)

type T struct{ n int }

func unsafeOnly(p *T) uintptr { return uintptr(unsafe.Pointer(&p)) & 0 }

func printOnly(p *T) { println("p at", &p != nil) }

func reinterpret(p *T) int { q := *(**T)(unsafe.Pointer(&p)); return q.n }

func typed(p *T) int { pp := &p; *pp = &T{n: 9}; return p.n }

func main() {
	t := &T{n: 1}
	fmt.Println(unsafeOnly(t), reinterpret(t), typed(t))
	printOnly(t)
}
