package main

import (
	"fmt"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

type onePtr struct{ P *int }

func word(i interface{}) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).data }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	n := 7
	m := map[string]int{"a": 1}
	// direct: json-iterator's onePtrEncoder, what a true LikePtr makes a caller do.
	try("map direct", func() string { p := word(m); return fmt.Sprint((*(*map[string]int)(unsafe.Pointer(&p)))["a"]) })
	try("array direct", func() string { p := word([1]*int{&n}); return fmt.Sprint(*(*(*[1]*int)(unsafe.Pointer(&p)))[0]) })
	try("struct direct", func() string { p := word(onePtr{&n}); return fmt.Sprint(*(*(*onePtr)(unsafe.Pointer(&p))).P) })
	try("func direct", func() string { p := word(func() int { return n }); return fmt.Sprint((*(*func() int)(unsafe.Pointer(&p)))()) })
	try("chan direct", func() string { c := make(chan int, 1); c <- 7; p := word(c); return fmt.Sprint(<-*(*chan int)(unsafe.Pointer(&p))) })
	for _, z := range []struct {
		name string
		v    interface{}
	}{{"map", map[int]int(nil)}, {"chan", (chan int)(nil)}, {"func", (func())(nil)}, {"array", [1]*int{}}, {"struct", onePtr{}}} {
		fmt.Printf("nil %s word is nil: %v\n", z.name, word(z.v) == nil)
	}
	// indirect, what a false LikePtr makes a caller do. Only go2cs's words allow it, so only a converted run takes it.
	if word(map[int]int(nil)) != nil {
		try("map indirect", func() string { return fmt.Sprint((*(*map[string]int)(word(m)))["a"]) })
		try("array indirect", func() string { return fmt.Sprint(*(*(*[1]*int)(word([1]*int{&n})))[0]) })
		try("struct indirect", func() string { return fmt.Sprint(*(*(*onePtr)(word(onePtr{&n}))).P) })
		try("chan indirect", func() string { c := make(chan int, 1); c <- 7; return fmt.Sprint(<-*(*chan int)(word(c))) })
		try("func indirect", func() string { return fmt.Sprint((*(*func() int)(word(func() int { return n })))()) })
	}
}
