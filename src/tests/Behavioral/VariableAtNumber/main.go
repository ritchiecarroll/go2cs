// VariableAtNumber reads and writes variables at addresses that are numbers, `*(*T)(unsafe.Pointer(n))` with n a uintptr,
// as a C library converted to Go does with all its memory. Each is emitted as `@unsafe.Pointer.At<T>(n)`, a C# ref to the variable.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type point struct {
	X, Y int32
}

func (p point) sum() int32 { return p.X + p.Y }

func (p *point) move(d int32) { p.X += d }

type record struct {
	Flags uint8
	At    point
	Next  uintptr
	Size  float64
}

type number int64

type named struct {
	Name  string
	Count int32
}

func load(p uintptr) int32 { return *(*int32)(unsafe.Pointer(p)) }

func store(p uintptr, v int32) { *(*int32)(unsafe.Pointer(p)) = v }

func bump(p uintptr) int32 {
	*(*int32)(unsafe.Pointer(p))++
	*(*int32)(unsafe.Pointer(p)) += 10

	return *(*int32)(unsafe.Pointer(p))
}

func show(values ...any) { fmt.Println(values...) }

func fields(p uintptr) {
	(*record)(unsafe.Pointer(p)).Flags |= 4
	(*record)(unsafe.Pointer(p)).At.X = 7
	(*(*record)(unsafe.Pointer(p))).At.Y = 8
	(*record)(unsafe.Pointer(p)).Size = float64((*record)(unsafe.Pointer(p)).At.X) / 2

	fmt.Println((*record)(unsafe.Pointer(p)).Flags, (*record)(unsafe.Pointer(p)).At, (*record)(unsafe.Pointer(p)).At.sum(), (*record)(unsafe.Pointer(p)).Size)
}

// A chain: the number in one variable is the address of the next.
func chain(p uintptr) int32 {
	return (*record)(unsafe.Pointer((*record)(unsafe.Pointer(p)).Next)).At.X
}

func copies(p uintptr) {
	c := *(*point)(unsafe.Pointer(p))
	c.X = 100
	fmt.Println(c, *(*point)(unsafe.Pointer(p)))

	*(*point)(unsafe.Pointer(p)) = c
	c.Y = 200
	fmt.Println(c, *(*point)(unsafe.Pointer(p)))
}

func methods(p uintptr) {
	(*point)(unsafe.Pointer(p)).move(5)
	fmt.Println((*point)(unsafe.Pointer(p)).sum(), (*(*point)(unsafe.Pointer(p))).sum())

	y := &(*point)(unsafe.Pointer(p)).Y
	*y = -1
	fmt.Println(*(*point)(unsafe.Pointer(p)))
}

// Each operand is read where it stands: the call behind it changes the variable.
func order(p uintptr) {
	show(*(*int32)(unsafe.Pointer(p)), bump(p), *(*int32)(unsafe.Pointer(p)))

	defer fmt.Println("deferred", *(*int32)(unsafe.Pointer(p)))
	store(p, 1)

	read := func() int32 { return *(*int32)(unsafe.Pointer(p)) }
	store(p, 2)
	fmt.Println(read())
}

func swap(p, q uintptr) {
	*(*int32)(unsafe.Pointer(p)), *(*int32)(unsafe.Pointer(q)) = *(*int32)(unsafe.Pointer(q)), *(*int32)(unsafe.Pointer(p))
}

func sumOf(p uintptr, n int) (total int32) {
	for i := 0; i < n; i++ {
		total += *(*int32)(unsafe.Pointer(p + uintptr(i)*4))
	}

	return total
}

// The conversion of a pointer that Go moves keeps the pointer.
func moved(p unsafe.Pointer, off uintptr) int32 {
	return *(*int32)(unsafe.Pointer(uintptr(p) + off))
}

func kinds(p uintptr) {
	*(*number)(unsafe.Pointer(p)) = -3
	fmt.Println(*(*number)(unsafe.Pointer(p)), *(*uint8)(unsafe.Pointer(p)), *(*int64)(unsafe.Pointer(p)) == -3)

	if *(*bool)(unsafe.Pointer(p + 7)) {
		fmt.Println("the last byte is set")
	}

	switch *(*int16)(unsafe.Pointer(p)) {
	case -3:
		fmt.Println("minus three")
	}
}

func recovered(what string, f func()) {
	defer func() { fmt.Println(what, recover()) }()
	f()
}

func main() {
	values := []int32{1, 2, 3, 4}
	p := uintptr(unsafe.Pointer(&values[0]))

	store(p, 5)
	fmt.Println(load(p), bump(p+4), values)
	swap(p, p+8)
	fmt.Println(values, sumOf(p, len(values)), moved(unsafe.Pointer(&values[0]), 12))
	order(p)
	runtime.KeepAlive(values)

	first, second := record{}, record{At: point{X: 42}}
	first.Next = uintptr(unsafe.Pointer(&second))
	fields(uintptr(unsafe.Pointer(&first)))
	fmt.Println(chain(uintptr(unsafe.Pointer(&first))), first.At, first.Flags)
	runtime.KeepAlive(&second)

	pt := point{1, 2}
	copies(uintptr(unsafe.Pointer(&pt)))
	methods(uintptr(unsafe.Pointer(&pt)))
	fmt.Println(pt)

	var word int64 = 1
	kinds(uintptr(unsafe.Pointer(&word)))
	fmt.Println(word)

	holder := named{"a", 3}
	n := uintptr(unsafe.Pointer(&holder))
	(*named)(unsafe.Pointer(n)).Count++
	(*named)(unsafe.Pointer(n)).Name += "b"
	fmt.Println(*(*named)(unsafe.Pointer(n)), (*named)(unsafe.Pointer(n)).Name, holder)
	runtime.KeepAlive(&holder)

	recovered("read at nil:", func() { fmt.Println(load(0)) })
	recovered("store at nil:", func() { store(0, 1) })
	recovered("field at nil:", func() { fmt.Println((*record)(unsafe.Pointer(uintptr(0))).At.Y) })
}
