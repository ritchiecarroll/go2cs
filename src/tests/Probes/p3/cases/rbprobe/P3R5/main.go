// Review probe: the pointer to a header carried through an unsafe.Pointer variable, and results that outlive everything.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

type stringHeader struct {
	data unsafe.Pointer
	len  int
}

var sink [][]byte

func churn() {
	for i := 0; i < 3000; i++ {
		sink = append(sink[:0], make([]byte, 2048))
	}
	runtime.GC()
	runtime.GC()
}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

//go:noinline
func viaNumber(n uintptr, l int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: l}
	return *(*[]byte)(unsafe.Pointer(&h))
}

//go:noinline
func textViaNumber(n uintptr, l int) string {
	h := reflect.StringHeader{Data: n, Len: l}
	return *(*string)(unsafe.Pointer(&h))
}

func main() {
	b := []byte("hello world")

	show("01 carried pointer follows the header", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 2, 11}
		u := unsafe.Pointer(&h)
		p := (*[]byte)(u)
		first := string(*p)
		h.len = 5
		return first + " " + string(*p)
	})
	show("02 carried string pointer follows the header", func() any {
		h := stringHeader{unsafe.Pointer(&b[0]), 2}
		u := unsafe.Pointer(&h)
		p := (*string)(u)
		first := *p
		h.len, h.data = 5, unsafe.Pointer(&b[6])
		return first + " " + *p
	})
	show("03 store through the carried pointer", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		u := unsafe.Pointer(&h)
		p := (*[]byte)(u)
		*p = (*p)[:3]
		return fmt.Sprint(h.len, " ", string(*p))
	})
	show("04 two pointers to one header", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		p, q := (*[]byte)(unsafe.Pointer(&h)), (*[]byte)(unsafe.Pointer(&h))
		*p = (*p)[:2]
		return fmt.Sprint(p == q, " ", string(*q))
	})
	show("05 number through a call, kept", func() any {
		good := 0
		var results [][]byte
		var texts []string
		for i := 0; i < 40; i++ {
			src := []byte(fmt.Sprintf("source number %02d, long enough to live on the heap in Go as well", i))
			results = append(results, viaNumber(uintptr(unsafe.Pointer(&src[0]))+7, len(src)-7))
			texts = append(texts, textViaNumber(uintptr(unsafe.Pointer(&src[0]))+7, len(src)-7))
			runtime.KeepAlive(src)
			if i%8 == 7 {
				churn()
			}
		}
		churn()
		for i := 0; i < 40; i++ {
			want := fmt.Sprintf("source number %02d, long enough to live on the heap in Go as well", i)[7:]
			if string(results[i]) == want {
				good++
			}
			if texts[i] == want {
				good++
			}
		}
		return fmt.Sprint(good, " of 80")
	})
	show("06 number of a number", func() any {
		src := []byte(fmt.Sprint("abcdefgh", "ijklmnop"))
		v := viaNumber(uintptr(unsafe.Pointer(&src[0]))+4, 8)
		w := viaNumber(uintptr(unsafe.Pointer(&v[0]))+2, 4)
		w[0] = 'X'
		return string(v) + " " + string(w) + " " + string(src)
	})
	show("07 write through a number result after a collection", func() any {
		src := make([]int64, 64)
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&src[0])) + 8, Len: 8, Cap: 8}
		v := *(*[]int64)(unsafe.Pointer(&h))
		churn()
		for i := range v {
			v[i] = int64(i + 1)
		}
		churn()
		return fmt.Sprint(src[:10], v)
	})
}
