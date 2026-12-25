// Does the answer for one plain word depend on what else had its number taken nearby? A large []uintptr (its own
// region of the collector's memory) is read and written as an unsafe.Pointer through numbers that no conversion of
// a pointer made (the slice header's Data, reflect's Pointer of the first element plus 8), before and after the
// numbers of eight large neighbours are taken by the ordinary conversion.
package main

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"unsafe"
)

var sink uintptr

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func forms(when string, big []uintptr) {
	hdr := func() *unsafe.Pointer {
		return (*unsafe.Pointer)(unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&big)).Data + 8))
	}
	rp := func() *unsafe.Pointer {
		return (*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(big).Pointer() + 8))
	}
	big[1] = 11
	show(when+", slice header Data plus 8, atomic load", func() string { return fmt.Sprint(uintptr(atomic.LoadPointer(hdr()))) })
	show(when+", slice header Data plus 8, atomic store", func() string {
		atomic.StorePointer(hdr(), unsafe.Pointer(uintptr(22)))
		return fmt.Sprint(big[1])
	})
	big[1] = 11
	show(when+", slice header Data plus 8, load", func() string { return fmt.Sprint(uintptr(*hdr())) })
	show(when+", reflect Pointer of the slice plus 8, atomic load", func() string { return fmt.Sprint(uintptr(atomic.LoadPointer(rp()))) })
	show(when+", reflect Pointer of the slice plus 8, store", func() string {
		*rp() = unsafe.Pointer(uintptr(33))
		return fmt.Sprint(big[1])
	})
}

func main() {
	big := make([]uintptr, 1<<16)
	forms("before", big)
	var others [8][]uintptr
	for i := range others {
		others[i] = make([]uintptr, 1<<16)
		sink += uintptr(unsafe.Pointer(&others[i][0])) & 1
	}
	forms("after the numbers of eight neighbours", big)
	sink += uintptr(unsafe.Pointer(&big[0])) & 1
	forms("after its own number", big)
	fmt.Println(len(others), sink)
}
