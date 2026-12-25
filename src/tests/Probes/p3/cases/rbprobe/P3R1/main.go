// Review probe: results read out of a header, kept across collections while the header and its numbers are gone.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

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

func fill(n int, seed int64) []int64 {
	v := make([]int64, n)
	for i := range v {
		v[i] = seed*1000 + int64(i)
	}
	return v
}

// The number of an element, taken outside any header.
func exact(src []int64) []int64 {
	h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&src[0])), Len: len(src), Cap: len(src)}
	return *(*[]int64)(unsafe.Pointer(&h))
}

// The same number moved by two elements with plain arithmetic.
func offset(src []int64) []int64 {
	h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&src[0])) + 16, Len: len(src) - 2, Cap: len(src) - 2}
	return *(*[]int64)(unsafe.Pointer(&h))
}

// unsafe.Add instead of arithmetic on the number.
func added(src []int64) []int64 {
	h := reflect.SliceHeader{Data: uintptr(unsafe.Add(unsafe.Pointer(&src[0]), 16)), Len: len(src) - 2, Cap: len(src) - 2}
	return *(*[]int64)(unsafe.Pointer(&h))
}

func asBytes(src []int32) []byte {
	h := *(*reflect.SliceHeader)(unsafe.Pointer(&src))
	h.Len *= 4
	h.Cap *= 4
	return *(*[]byte)(unsafe.Pointer(&h))
}

func text(src []byte) string {
	h := reflect.StringHeader{Data: uintptr(unsafe.Pointer(&src[0])), Len: len(src)}
	return *(*string)(unsafe.Pointer(&h))
}

func textOffset(src []byte) string {
	h := reflect.StringHeader{Data: uintptr(unsafe.Pointer(&src[0])) + 3, Len: len(src) - 3}
	return *(*string)(unsafe.Pointer(&h))
}

func kept(name string, read func(src []int64) []int64, skip int) {
	show(name, func() any {
		var sources, results [][]int64
		for i := 0; i < 60; i++ {
			src := fill(40, int64(i))
			sources = append(sources, src)
			results = append(results, read(src))
			sink = append(sink[:0], make([]byte, 3000))
			if i%15 == 14 {
				runtime.GC()
			}
		}
		churn()
		good, shared := 0, 0
		for i, r := range results {
			ok := len(r) == 40-skip
			for j := range r {
				ok = ok && r[j] == int64(i)*1000+int64(j+skip)
			}
			if ok {
				good++
			}
			sources[i][skip] = -7
			if r[0] == -7 {
				shared++
			}
			r[1] = -9
			if sources[i][skip+1] == -9 {
				shared++
			}
		}
		return fmt.Sprint(good, " of 60 right, ", shared, " of 120 shared")
	})
}

func main() {
	kept("exact number kept", exact, 0)
	kept("number plus 16 kept", offset, 2)
	kept("unsafe.Add kept", added, 2)

	show("int32s as bytes kept", func() any {
		var sources [][]int32
		var results [][]byte
		for i := 0; i < 60; i++ {
			src := make([]int32, 24)
			for j := range src {
				src[j] = int32(i*100 + j)
			}
			sources = append(sources, src)
			results = append(results, asBytes(src))
			sink = append(sink[:0], make([]byte, 3000))
		}
		churn()
		good, shared := 0, 0
		for i, b := range results {
			ok := len(b) == 96 && cap(b) == 96
			for j := 0; j < 24; j++ {
				ok = ok && int(b[4*j])+int(b[4*j+1])<<8 == i*100+j
			}
			if ok {
				good++
			}
			sources[i][3] = 0x01020304
			if b[12] == 4 && b[15] == 1 {
				shared++
			}
			b[20] = 0x7f
			if sources[i][5]&0xff == 0x7f {
				shared++
			}
		}
		// The sources dropped: the results are all that is left.
		sources = nil
		churn()
		still := 0
		for i, b := range results {
			if int(b[0])+int(b[1])<<8 == i*100 && b[20] == 0x7f {
				still++
			}
		}
		return fmt.Sprint(good, " of 60 right, ", shared, " of 120 shared, ", still, " of 60 after the sources went")
	})

	show("strings kept", func() any {
		var sources [][]byte
		var results []string
		for i := 0; i < 60; i++ {
			src := []byte(fmt.Sprintf("text number %03d, long enough to live on the heap", i))
			sources = append(sources, src)
			results = append(results, text(src), textOffset(src))
			sink = append(sink[:0], make([]byte, 3000))
		}
		churn()
		good := 0
		for i := 0; i < 60; i++ {
			want := fmt.Sprintf("text number %03d, long enough to live on the heap", i)
			if results[2*i] == want {
				good++
			}
			if results[2*i+1] == want[3:] {
				good++
			}
		}
		sources[0][0] = 'T'
		return fmt.Sprint(good, " of 120 right, ", results[0][:4], " ", results[1][:4], " ", len(sources))
	})

	show("append on a view of other elements", func() any {
		src := []int32{1, 2, 3, 4}
		b := asBytes(src)[:8]
		b = append(b, 9)
		first := fmt.Sprint(src, len(b), cap(b))
		b = b[:16]
		b = append(b, 7)
		b[0] = 5
		return fmt.Sprint(first, " ", src, len(b), cap(b) >= 17)
	})

	show("one header, two results", func() any {
		one, two := []byte(fmt.Sprint("first", " array")), []byte(fmt.Sprint("second", " array"))
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&one[0])), Len: 5, Cap: 5}
		p := (*[]byte)(unsafe.Pointer(&h))
		a := *p
		h.Data, h.Len, h.Cap = uintptr(unsafe.Pointer(&two[0])), 6, 6
		b := *p
		h.Len = 3
		c := *(*[]byte)(unsafe.Pointer(&h))
		churn()
		b[0] = 'S'
		runtime.KeepAlive(one)
		return fmt.Sprint(string(a), " ", string(b), " ", string(c), " ", string(two))
	})

	// Numbers read from six headers before any is used: more than a goroutine holds.
	show("six numbers, then six headers", func() any {
		var sources []string
		var numbers []uintptr
		for i := 0; i < 6; i++ {
			s := fmt.Sprintf("source %d, long enough for the heap, and then some more", i)
			sources = append(sources, s)
			numbers = append(numbers, (*reflect.StringHeader)(unsafe.Pointer(&s)).Data)
		}
		churn()
		out := ""
		for i, n := range numbers {
			func() {
				defer func() {
					if r := recover(); r != nil {
						out += fmt.Sprint(" [", i, " refused]")
					}
				}()
				h := reflect.StringHeader{Data: n, Len: 8}
				if got := *(*string)(unsafe.Pointer(&h)); got == sources[i][:8] {
					out += fmt.Sprint(" ", i, " right")
				} else {
					out += fmt.Sprint(" ", i, " WRONG")
				}
			}()
		}
		return out
	})
}
