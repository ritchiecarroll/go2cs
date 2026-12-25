package main

import "unsafe"
import "fmt"

type LA struct{ A, B uint32 }
type tokens struct {
	Count uint32
	Arr   [1]LA
}

func (t *tokens) all() []LA { return unsafe.Slice(&t.Arr[0], int(t.Count)) }

type inner struct {
	Arr [2]LA
	N   uint32
}

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic")
		}
	}()
	fmt.Println(n, f())
}
func main() {
	buf := []byte{1, 0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0}
	tp := (*tokens)(unsafe.Pointer(&buf[0]))
	try("count", func() any { return tp.Count })
	try("all", func() any { return tp.all() })
	try("elem", func() any { return tp.Arr[0].A })
	try("set", func() any { tp.Count = 0; return buf[0] })
	try("copy", func() any { c := *tp; return c.Count })
	const (
		F float64 = iota
		G
	)
	const S = "x" + "y"
	iota := 5
	fmt.Println(F, G, iota, S)
	type W uint8
	const (
		M W = 1 << iota2
		Q
	)
	fmt.Println(M, Q)
}

const iota2 = 1
