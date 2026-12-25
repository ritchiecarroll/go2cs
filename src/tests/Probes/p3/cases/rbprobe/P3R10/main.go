// Review probe: slices and strings in C memory, and pointers to slices and strings in Go memory reached by arithmetic.
package main

import (
	"fmt"
	"os"
	"reflect"
	"syscall"
	"unsafe"
)

type node struct {
	id   int64
	name string
	next uintptr
}

type pt struct{ x, y int64 }

type holder struct {
	id   int64
	data []byte
	name string
}

var gholder *holder
var gs []byte

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

//go:noinline
func bytesAt(n uintptr, l, c int) []byte {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]byte)(unsafe.Pointer(&h))
}

//go:noinline
func textAt(n uintptr, l int) string {
	h := reflect.StringHeader{Data: n, Len: l}
	return *(*string)(unsafe.Pointer(&h))
}

func main() {
	mem, err := syscall.Mmap(-1, 0, 1<<16, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		fmt.Println("mmap:", err)
		return
	}
	base := uintptr(unsafe.Pointer(&mem[0]))
	copy(mem[100:], "native bytes here")

	numbers := len(os.Args) < 2
	if numbers {
		show("01 C bytes by a number", func() any {
			v := bytesAt(base+100, 12, 17)
			v[0] = 'N'
			return fmt.Sprint(string(v), " ", string(mem[100:106]), " ", cap(v))
		})
		show("02 C text by a number", func() any { return textAt(base+107, 5) })
	}
	show("03 a slice header in C memory, read as a slice", func() any {
		hp := (*reflect.SliceHeader)(unsafe.Pointer(base + 4096))
		hp.Data, hp.Len, hp.Cap = base+100, 6, 12
		s := *(*[]byte)(unsafe.Pointer(hp))
		return fmt.Sprint(string(s), " ", cap(s))
	})
	show("04 a slice stored in C memory and read back", func() any {
		p := (*[]byte)(unsafe.Pointer(base + 5000))
		*p = mem[107:112]
		return string(*p)
	})
	show("05 a string stored in C memory and read back", func() any {
		p := (*string)(unsafe.Pointer(base + 8192))
		*p = "stored"
		return *p
	})
	show("06 a string read from zeroed C memory", func() any {
		p := (*string)(unsafe.Pointer(base + 12288))
		return fmt.Sprint(len(*p), " ", *p == "")
	})
	show("07 a slice read from zeroed C memory", func() any {
		p := (*[]byte)(unsafe.Pointer(base + 12400))
		return fmt.Sprint(len(*p), " ", *p == nil)
	})
	show("08 a struct with a string field in C memory", func() any {
		np := (*node)(unsafe.Pointer(base + 16384))
		np.id = 7
		np.next = base
		id := np.id
		np.name = "n"
		return fmt.Sprint(id, " ", np.name)
	})
	show("09 a struct with a string field in zeroed C memory, read", func() any {
		np := (*node)(unsafe.Pointer(base + 20000))
		return fmt.Sprint(np.id, " ", len(np.name), " ", np.next)
	})
	show("10 a struct without pointers in C memory", func() any {
		p := (*pt)(unsafe.Pointer(base + 24576))
		p.x, p.y = 3, 4
		return fmt.Sprint(*p)
	})
	show("11 a pointer to a Go slice through unsafe.Pointer", func() any {
		gs = []byte("go slice")
		q := (*[]byte)(unsafe.Pointer(&gs))
		r := (*[]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&gs))))
		return string(*q) + " " + string(*r)
	})
	show("12 a slice field of a Go struct by offset", func() any {
		gholder = &holder{1, []byte("field bytes"), "field name"}
		q := (*[]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(gholder)) + unsafe.Offsetof(gholder.data)))
		*q = (*q)[:5]
		return string(*q) + " " + string(gholder.data)
	})
	show("13 a string field of a Go struct by unsafe.Add", func() any {
		gholder = &holder{1, []byte("field bytes"), "field name"}
		q := (*string)(unsafe.Add(unsafe.Pointer(gholder), unsafe.Offsetof(gholder.name)))
		*q = *q + "!"
		return *q + " " + gholder.name
	})
	show("14 an element of a []string by unsafe.Add", func() any {
		ss := []string{"a", "bb", "ccc"}
		q := (*string)(unsafe.Add(unsafe.Pointer(&ss[0]), unsafe.Sizeof(ss[0])*2))
		return *q
	})
	show("15 an element of a [][]byte by a number", func() any {
		bb := [][]byte{[]byte("x"), []byte("yy"), []byte("zzz")}
		q := (*[]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&bb[0])) + unsafe.Sizeof(bb[0])))
		return string(*q)
	})
	if numbers {
		show("16 three words in a Go array, read as a slice", func() any {
			var words [3]uintptr
			words[0], words[1], words[2] = base+100, 6, 6
			return string(*(*[]byte)(unsafe.Pointer(&words)))
		})
	}
	show("17 a Go slice of C memory, its header written to Go memory", func() any {
		var h reflect.SliceHeader
		p := (*[]byte)(unsafe.Pointer(&h))
		*p = mem[100:106]
		return fmt.Sprint(h.Data == base+100, " ", h.Len, " ", h.Cap > 0)
	})
}
