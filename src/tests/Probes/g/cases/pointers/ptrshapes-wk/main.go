package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"sync/atomic"
	"unsafe"
)

type pub struct {
	P unsafe.Pointer
}

func setVia(a *unsafe.Pointer, v unsafe.Pointer) { *a = v }

func main() {
	x, y := 1, 2

	// A write through the conversion held in a variable first (outside the GO2CS2027 gate).
	var ip *int
	a := (*unsafe.Pointer)(unsafe.Pointer(&ip))
	*a = unsafe.Pointer(&x)
	fmt.Println("held conversion store:", ip == &x)

	// The conversion handed to a function.
	var jp *int
	setVia((*unsafe.Pointer)(unsafe.Pointer(&jp)), unsafe.Pointer(&y))
	fmt.Println("conversion passed to a function:", jp == &y)

	// Workaround: atomic.Pointer[T].
	var ap atomic.Pointer[int]
	ap.Store(&x)
	old := ap.Swap(&y)
	fmt.Println("atomic.Pointer Store/Swap:", old == &x, ap.Load() == &y)
	fmt.Println("atomic.Pointer CompareAndSwap:", ap.CompareAndSwap(&y, &x), ap.Load() == &x, ap.CompareAndSwap(&y, &y))

	// reflect: SetPointer on an unsafe.Pointer field, and the Value.Set workaround.
	var s pub
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("SetPointer: panic:", r)
			}
		}()
		reflect.ValueOf(&s).Elem().Field(0).SetPointer(unsafe.Pointer(&x))
		fmt.Println("SetPointer:", s.P == unsafe.Pointer(&x))
	}()
	var t pub
	reflect.ValueOf(&t).Elem().Field(0).Set(reflect.ValueOf(unsafe.Pointer(&y)))
	fmt.Println("Value.Set of an unsafe.Pointer:", t.P == unsafe.Pointer(&y))

	// S1 and its workaround: element pointers compared with element pointers.
	arr := [4]int32{1, 2, 3, 4}
	fmt.Println("S1 element 0 vs the array:", &arr[0] == (*int32)(unsafe.Pointer(&arr)))
	pa := &arr
	fmt.Println("S1 workaround, element vs element of the array pointer:", &arr[0] == &pa[0])

	q := (*int32)(unsafe.Pointer(&arr))
	*q = 9
	fmt.Println("S1 read and write through the converted pointer:", arr[0] == 9, *q == 9)
	st := &struct{ A, B int64 }{1, 2}
	fmt.Println("S1 struct first field vs the struct:", &st.A == (*int64)(unsafe.Pointer(st)))

	// S2 workaround: encoding/binary over the bytes.
	b := []byte{1, 2, 3, 4, 5}
	fmt.Println("S2 workaround:", binary.LittleEndian.Uint32(b[1:]))

	// Reverse store and its workaround.
	var up unsafe.Pointer
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("reverse store: panic:", r)
			}
		}()
		*(**int)(unsafe.Pointer(&up)) = &x
		fmt.Println("reverse store:", up == unsafe.Pointer(&x))
	}()
	var uq unsafe.Pointer
	uq = unsafe.Pointer(&x)
	fmt.Println("reverse store workaround:", uq == unsafe.Pointer(&x))
}
