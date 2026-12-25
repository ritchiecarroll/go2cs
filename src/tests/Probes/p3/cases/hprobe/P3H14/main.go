package main

// Programs that are right in Go and that reach the point where the hold on a header number is lost. Each round keeps
// its source slice alive, so Go prints 0 bad and 0 refused on every line. A round is bad when the receiver does not
// share its bytes with the source, and refused when the store panics.

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

var others [4][]byte
var size int

func shares(b, data []byte) bool {
	if len(b) != len(data) || len(b) < 8 {
		return false
	}
	data[1] = 0x77
	if b[1] != 0x77 {
		return false
	}
	b[2] = 0x66
	return data[2] == 0x66
}

func fresh(i int) []byte {
	data := make([]byte, size+i%8)
	data[0] = byte(i)
	return data
}

func finish(b *[]byte, d uintptr, n int) {
	(*reflect.SliceHeader)(unsafe.Pointer(b)).Data = d
	(*reflect.SliceHeader)(unsafe.Pointer(b)).Len = n
	(*reflect.SliceHeader)(unsafe.Pointer(b)).Cap = n
}

// The number waits in a local while four other headers are read.
func fifth(i int) bool {
	data := fresh(i)
	var b []byte
	d := (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
	n := 0
	for j := range others {
		n += (*reflect.SliceHeader)(unsafe.Pointer(&others[j])).Len
	}
	runtime.GC()
	finish(&b, d, len(data))
	return n == 32 && shares(b, data)
}

// The number waits while the Data of four other headers is read and compared, never stored.
func fifthData(i int) bool {
	data := fresh(i)
	var b []byte
	d := (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
	n := 0
	for j := range others {
		if (*reflect.SliceHeader)(unsafe.Pointer(&others[j])).Data != 0 {
			n++
		}
	}
	runtime.GC()
	finish(&b, d, len(data))
	return n == 4 && shares(b, data)
}

// The same, and the stored number is five past the one read.
func fifthPlus(i int) bool {
	data := fresh(i)
	var b []byte
	d := (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
	n := 0
	for j := range others {
		if (*reflect.SliceHeader)(unsafe.Pointer(&others[j])).Data != 0 {
			n++
		}
	}
	runtime.GC()
	finish(&b, d+5, len(data)-5)
	if n != 4 || len(b) != len(data)-5 {
		return false
	}
	data[6] = 0x55
	return b[1] == 0x55
}

// The number is stored at once, then four other numbers are read, then a second header takes the same number.
func storedThenAgain(i int) bool {
	data := fresh(i)
	var b, c []byte
	d := (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data
	finish(&b, d, len(data))
	n := 0
	for j := range others {
		if (*reflect.SliceHeader)(unsafe.Pointer(&others[j])).Data != 0 {
			n++
		}
	}
	runtime.GC()
	finish(&c, d, len(data))
	return n == 4 && shares(b, data) && shares(c, data)
}

// One goroutine reads the number and ends; the caller stores it.
func readElsewhere(i int) bool {
	data := fresh(i)
	var b []byte
	ch := make(chan uintptr, 1)
	go func() { ch <- (*reflect.SliceHeader)(unsafe.Pointer(&data)).Data }()
	d := <-ch
	runtime.Gosched()
	runtime.GC()
	finish(&b, d, len(data))
	return shares(b, data)
}

// The number is kept in a struct beside the slice it came from, and used later.
type buffer struct {
	keep []byte
	addr uintptr
}

func newBuffer(i int) *buffer {
	bf := &buffer{keep: fresh(i)}
	bf.addr = (*reflect.SliceHeader)(unsafe.Pointer(&bf.keep)).Data
	return bf
}

func keptInStruct(i int) bool {
	bufs := make([]*buffer, 6)
	for j := range bufs {
		bufs[j] = newBuffer(i + j)
	}
	runtime.GC()
	ok := true
	for _, bf := range bufs {
		var b []byte
		finish(&b, bf.addr, len(bf.keep))
		ok = ok && shares(b, bf.keep)
	}
	return ok
}

// Five numbers read into locals, then stored.
func fiveLocals(i int) bool {
	var data [5][]byte
	var b [5][]byte
	var d [5]uintptr
	for j := range data {
		data[j] = fresh(i + j)
		d[j] = (*reflect.SliceHeader)(unsafe.Pointer(&data[j])).Data
	}
	runtime.GC()
	ok := true
	for j := range data {
		finish(&b[j], d[j], len(data[j]))
		ok = ok && shares(b[j], data[j])
	}
	return ok
}

type kind struct {
	name string
	f    func(int) bool
}

func round(k kind, i int) (ok bool, refused bool, why string) {
	defer func() {
		if r := recover(); r != nil {
			ok, refused, why = false, true, fmt.Sprint(r)
		}
	}()
	return k.f(i), false, ""
}

func main() {
	for j := range others {
		others[j] = make([]byte, 8)
	}

	kinds := []kind{
		{"fifth", fifth}, {"fifth data", fifthData}, {"fifth plus", fifthPlus}, {"stored then again", storedThenAgain},
		{"read elsewhere", readElsewhere}, {"kept in struct", keptInStruct}, {"five locals", fiveLocals},
	}

	for _, sz := range []int{24, 200000} {
		size = sz
		rounds := 200
		if sz > 1000 {
			rounds = 40
		}
		for _, k := range kinds {
			bad, refused := 0, 0
			first := ""
			for i := 0; i < rounds; i++ {
				ok, r, why := round(k, i)
				if r {
					refused++
					if first == "" {
						first = why
					}
				} else if !ok {
					bad++
				}
			}
			fmt.Println(k.name, "size", sz, "bad rounds:", bad, "refused rounds:", refused)
			if first != "" {
				if len(first) > 200 {
					first = first[:200]
				}
				fmt.Println("  first refusal:", first)
			}
		}
	}
}
