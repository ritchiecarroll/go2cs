package main

import (
	"fmt"
	"unsafe"
)

type T struct{ X int }

func main() {
	// 1. map stored nil
	m := map[string]int{"a": 1}
	*(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil
	fmt.Println("map nil:", m == nil, len(m))

	// 2. map non-nil store: m2 aliases m3
	m2 := map[string]int{"a": 1}
	m3 := map[string]int{"b": 2}
	*(*unsafe.Pointer)(unsafe.Pointer(&m2)) = *(*unsafe.Pointer)(unsafe.Pointer(&m3))
	m3["c"] = 3
	fmt.Println("map alias:", len(m2), m2["b"], m2["c"])

	// 3. map store through a pointer obtained elsewhere (json-iterator shape: ptr unsafe.Pointer to a map field)
	type S struct{ M map[string]int }
	s := S{M: map[string]int{"x": 1}}
	var p unsafe.Pointer = unsafe.Pointer(&s.M)
	*(*unsafe.Pointer)(p) = nil
	fmt.Println("field map nil:", s.M == nil)

	// 4. chan
	c := make(chan int, 1)
	*(*unsafe.Pointer)(unsafe.Pointer(&c)) = nil
	fmt.Println("chan nil:", c == nil)

	// 5. func
	f := func() int { return 1 }
	*(*unsafe.Pointer)(unsafe.Pointer(&f)) = nil
	fmt.Println("func nil:", f == nil)

	// 6. pointer
	q := &T{X: 1}
	*(*unsafe.Pointer)(unsafe.Pointer(&q)) = nil
	fmt.Println("ptr nil:", q == nil)

	// 7. slice: only the data word is stored; len and cap stay
	sl := []int{1, 2, 3}
	*(*unsafe.Pointer)(unsafe.Pointer(&sl)) = nil
	fmt.Println("slice data nil:", unsafe.SliceData(sl) == nil, len(sl), cap(sl), sl == nil)

	// 8. pointer non-nil store
	q2 := &T{X: 1}
	q3 := &T{X: 7}
	*(*unsafe.Pointer)(unsafe.Pointer(&q2)) = unsafe.Pointer(q3)
	fmt.Println("ptr alias:", q2.X, q2 == q3)

	// 9. map read through the same word: load copies the map
	m4 := map[string]int{"k": 9}
	m5 := *(*map[string]int)(unsafe.Pointer(&m4))
	m5["z"] = 1
	fmt.Println("map load alias:", len(m4), m4["z"])
}
