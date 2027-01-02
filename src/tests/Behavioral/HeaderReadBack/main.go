// A slice or a string read out of a header the program built, `*(*string)(unsafe.Pointer(&h))`: the conversion without a
// copy between string and []byte that gin, fasthttp, beego and many others carry, each in its own spelling.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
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

// The same with a typed pointer, and reflect's under another name.
type byteSlice struct {
	data *byte
	len  int
	cap  int
}

type byteString struct {
	data *byte
	len  uint
}

type Header reflect.SliceHeader

type Tags []string

type Name string

// In package variables: a number does not keep what it names alive, in Go either.
var int32s = []int32{1, 2, 258}
var shared = []byte("shared")

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

// reflect's headers, the numbers taken from a header view, from a copy of the header, and from a pointer.
func reflectStringToBytes(s string) []byte {
	sh := (*reflect.StringHeader)(unsafe.Pointer(&s))
	bh := reflect.SliceHeader{Data: sh.Data, Len: sh.Len, Cap: sh.Len}
	b := *(*[]byte)(unsafe.Pointer(&bh))
	runtime.KeepAlive(s)
	return b
}

func reflectBytesToString(b []byte) string {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	sh := reflect.StringHeader{Data: bh.Data, Len: bh.Len}
	s := *(*string)(unsafe.Pointer(&sh))
	runtime.KeepAlive(b)
	return s
}

func reflectCopiedHeader(b []byte) string {
	bh := *(*reflect.SliceHeader)(unsafe.Pointer(&b))
	s := *(*string)(unsafe.Pointer(&reflect.StringHeader{Data: bh.Data, Len: bh.Len}))
	runtime.KeepAlive(b)
	return s
}

func reflectPointer(b []byte) string {
	p := &b[0]
	sh := &reflect.StringHeader{Data: uintptr(unsafe.Pointer(p)), Len: len(b)}
	s := *(*string)(unsafe.Pointer(sh))
	runtime.KeepAlive(p)
	return s
}

// A window: the number moved inside the array another header names.
func reflectWindow(b []byte, from, to int) string {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	sh := reflect.StringHeader{Data: bh.Data + uintptr(from), Len: to - from}
	s := *(*string)(unsafe.Pointer(&sh))
	runtime.KeepAlive(b)
	return s
}

// gin's.
func embeddedStringToBytes(s string) []byte {
	return *(*[]byte)(unsafe.Pointer(&struct {
		string
		Cap int
	}{s, len(s)}))
}

func ginBytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

// fasthttp's: a []byte's own header, filled from the string's.
func fasthttpStringToBytes(s string) (b []byte) {
	bh := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	sh := (*reflect.StringHeader)(unsafe.Pointer(&s))
	bh.Data = sh.Data
	bh.Cap = sh.Len
	bh.Len = sh.Len
	return b
}

func fieldStringToBytes(s string) []byte {
	return *(*[]byte)(unsafe.Pointer(&struct {
		s   string
		cap int
	}{s, len(s)}))
}

// Another element type over the same memory.
func int32sAsBytes(v []int32) []byte {
	h := *(*reflect.SliceHeader)(unsafe.Pointer(&v))
	h.Len *= 4
	h.Cap *= 4
	b := *(*[]byte)(unsafe.Pointer(&h))
	runtime.KeepAlive(v)
	return b
}

// The pointer carried through a call, reflect2's shape.
func pack(data unsafe.Pointer, len, cap int) unsafe.Pointer {
	return unsafe.Pointer(&sliceHeader{data, len, cap})
}

// The results kept while everything they were read from is dropped, across collections.
func collected() any {
	var texts []string
	var slices [][]byte
	for i := 0; i < 50; i++ {
		text := fmt.Sprintf("value %02d of a text too long for the stack buffer Go gives a short one", i)
		texts = append(texts, reflectBytesToString([]byte(text)), ginBytesToString([]byte(text)))
		slices = append(slices, reflectStringToBytes(text+"!"), embeddedStringToBytes(text+"!"), fasthttpStringToBytes(text+"!"))
		if i%10 == 9 {
			runtime.GC()
		}
	}
	for i := 0; i < 1000; i++ {
		garbage = make([]byte, 1000)
	}
	runtime.GC()
	good := 0
	for i := 0; i < 50; i++ {
		text := fmt.Sprintf("value %02d of a text too long for the stack buffer Go gives a short one", i)
		if texts[2*i] == text && texts[2*i+1] == text {
			good++
		}
		for _, b := range slices[3*i : 3*i+3] {
			if string(b) == text+"!" {
				good++
			}
		}
	}
	return good
}

var garbage []byte

func main() {
	b := []byte("hello world")
	s := fmt.Sprint("hello ", "gopher")
	words := []string{"a", "b", "c"}
	numbers := []*int{new(int), new(int)}

	show("reflect string to bytes", func() any { v := reflectStringToBytes(s); return fmt.Sprint(string(v), len(v), cap(v)) })
	show("reflect bytes to string", func() any { return reflectBytesToString(b) })
	show("reflect copied header", func() any { return reflectCopiedHeader(b) })
	show("reflect pointer", func() any { return reflectPointer(b) })
	show("reflect window", func() any { return reflectWindow(b, 6, 11) })
	show("embedded string", func() any { v := embeddedStringToBytes(s); return fmt.Sprint(string(v), len(v), cap(v)) })
	show("gin bytes to string", func() any { return ginBytesToString(b) })
	show("fasthttp string to bytes", func() any { v := fasthttpStringToBytes(s); return fmt.Sprint(string(v), len(v), cap(v)) })
	show("string field", func() any { return string(fieldStringToBytes(s)) })
	show("empty string", func() any {
		return fmt.Sprint(len(embeddedStringToBytes("")), len(fasthttpStringToBytes("")), len(reflectStringToBytes("")), len(ginBytesToString(nil)))
	})
	show("empty headers", func() any {
		var sh reflect.StringHeader
		var bh reflect.SliceHeader
		text, bytes := *(*string)(unsafe.Pointer(&sh)), *(*[]byte)(unsafe.Pointer(&bh))
		return fmt.Sprint(text == "", len(bytes), cap(bytes), bytes == nil)
	})
	show("int32s as bytes", func() any { return int32sAsBytes(int32s) })

	show("own string", func() any {
		h := stringHeader{unsafe.Pointer(&b[1]), 4}
		return *(*string)(unsafe.Pointer(&h))
	})
	show("own named string", func() any {
		h := stringHeader{unsafe.Pointer(&b[6]), 5}
		n := *(*Name)(unsafe.Pointer(&h))
		return fmt.Sprintf("%T %s", n, n)
	})
	show("own string inside", func() any {
		h := stringHeader{unsafe.Add(unsafe.Pointer(&b[0]), 6), 5}
		return *(*string)(unsafe.Pointer(&h))
	})
	show("own bytes", func() any {
		h := sliceHeader{unsafe.Pointer(&b[1]), 4, 6}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(string(v), len(v), cap(v))
	})
	show("typed pointer", func() any {
		h := byteSlice{&b[1], 4, 6}
		v := *(*[]byte)(unsafe.Pointer(&h))
		t := byteString{&v[1], 3}
		return fmt.Sprint(string(v), cap(v), " ", *(*string)(unsafe.Pointer(&t)))
	})
	show("defined header", func() any {
		h := Header(*(*reflect.SliceHeader)(unsafe.Pointer(&b)))
		h.Len = 5
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("own nil", func() any {
		var h sliceHeader
		return *(*[]byte)(unsafe.Pointer(&h)) == nil
	})

	// The slice shares the array, strings and pointers too.
	show("own strings", func() any {
		h := sliceHeader{unsafe.Pointer(&words[1]), 1, 2}
		v := *(*[]string)(unsafe.Pointer(&h))
		v[0] = "Z"
		v = append(v, "N")
		return fmt.Sprint(v, words)
	})
	show("append past the capacity", func() any {
		h := sliceHeader{unsafe.Pointer(&words[0]), 2, 2}
		v := *(*[]string)(unsafe.Pointer(&h))
		v[0] = "A"
		v = append(v, "past")
		v[1] = "copy"
		return fmt.Sprint(v, words)
	})
	show("write through reflect.SliceHeader", func() any {
		h := *(*reflect.SliceHeader)(unsafe.Pointer(&shared))
		h.Len, h.Cap = 3, 3
		v := *(*[]byte)(unsafe.Pointer(&h))
		v[1] = 'H'
		v = append(v, '-')
		v[2] = '*'
		return fmt.Sprint(string(v), " ", string(shared))
	})
	show("own named strings", func() any {
		h := sliceHeader{unsafe.Pointer(&words[0]), 3, 3}
		v := *(*Tags)(unsafe.Pointer(&h))
		return fmt.Sprintf("%T %v", v, v)
	})
	show("own pointers", func() any {
		h := sliceHeader{unsafe.Pointer(&numbers[0]), 2, 2}
		v := *(*[]*int)(unsafe.Pointer(&h))
		*v[1] = 7
		return fmt.Sprint(len(v), *numbers[1])
	})
	show("string shares bytes", func() any {
		t := reflectBytesToString(shared)
		shared[0] = 'S'
		return t
	})

	// The pointer follows the header.
	show("header changed", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 2, 11}
		p := (*[]byte)(unsafe.Pointer(&h))
		first := string(*p)
		h.len = 5
		return first + " " + string(*p)
	})

	show("carried bytes", func() any { return string(*(*[]byte)(pack(unsafe.Pointer(&b[0]), 5, 11))) })
	show("carried strings", func() any { return *(*[]string)(pack(unsafe.Pointer(&words[0]), 3, 3)) })
	show("carried string", func() any {
		p := unsafe.Pointer(&stringHeader{unsafe.Pointer(&b[0]), 5})
		return *(*string)(p)
	})
	show("collected", collected)

	// A string and an int, the fields of an ordinary struct: a pointer to a string is its first field, not a header.
	show("first field, carried", func() any {
		v := inner{"a", 1}
		setString(unsafe.Pointer(&v), "b")
		return fmt.Sprint(v, *(*string)(unsafe.Pointer(&v)))
	})
	show("carried pointer follows", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 2, 11}
		p := unsafe.Pointer(&h)
		v := (*[]byte)(p)
		first := string(*v)
		h.data, h.len, h.cap = unsafe.Pointer(&b[6]), 5, 5
		return first + " " + string(*v)
	})

	// A number the program computes from an address it took.
	show("computed", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])) + 6, Len: 3, Cap: 5}
		v := *(*[]byte)(unsafe.Pointer(&h))
		runtime.GC()
		s := reflect.StringHeader{Data: uintptr(unsafe.Pointer(&b[10])) - 1, Len: 2}
		return string(v) + " " + string(v[:5]) + " " + *(*string)(unsafe.Pointer(&s))
	})
	show("computed, many", func() any {
		sum := 0
		for i := range 60 {
			source := make([]byte, 16)
			source[8] = byte(i)
			h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&source[0])) + 8, Len: 8, Cap: 8}
			v := *(*[]byte)(unsafe.Pointer(&h))
			v[1] = 1
			sum += int(v[0]) + int(source[9])
		}
		return sum
	})

	// The words as uintptrs, in a struct and in an array.
	show("three words", func() any {
		data := uintptr(unsafe.Pointer(&b[0]))
		w := threeWords{data, 5, 11}
		a := [3]uintptr{data, 4, 11}
		s := [2]uintptr{data, 3}
		return string(*(*[]byte)(unsafe.Pointer(&w))) + " " + string(*(*[]byte)(unsafe.Pointer(&a))) + " " + *(*string)(unsafe.Pointer(&s))
	})
	show("first field, direct", func() any {
		v := inner{"a", 1}
		*(*string)(unsafe.Pointer(&v)) = "c"
		p := (*string)(unsafe.Pointer(&v))
		v.S += "d"
		return fmt.Sprint(v, *p)
	})

	capacities()
	// One string has one number, wherever it is kept.
	local, owned := pkgText, &holder{1, pkgMade}
	for _, p := range []*string{&local, &pkgText, &pkgMade, &pkgHolder.name, &pkgList[1], &owned.name} {
		show("one number", func() any {
			h := (*reflect.StringHeader)(unsafe.Pointer(p))
			w := reflect.StringHeader{Data: h.Data + 2, Len: 2}
			return fmt.Sprint(h.Data == numberOf(*p), " ", *(*string)(unsafe.Pointer(&w)))
		})
	}
	show("kept", func() any {
		n := (*reflect.StringHeader)(unsafe.Pointer(&pkgMade)).Data
		seen := map[uintptr]string{n: "found"}
		for range 3 {
			runtime.GC()
		}
		return seen[numberOf(pkgMade)] + " " + seen[numberOf(owned.name)] + " " + unsafe.String((*byte)(unsafe.Pointer(n)), 4)
	})
	show("shares a buffer", func() any {
		buf := []byte("buffer")
		pkgText = unsafe.String(&buf[0], 6)
		h := (*reflect.StringHeader)(unsafe.Pointer(&pkgText))
		n := h.Data
		buf[0] = 'B'
		return fmt.Sprint(h.Data == n, n == uintptr(unsafe.Pointer(&buf[0])), " ", pkgText)
	})
}

type holder struct {
	n    int
	name string
}

var (
	pkgText   = "a text in a package variable"
	pkgMade   = strings.Repeat("made", 3)
	pkgHolder = holder{1, "in a field"}
	pkgList   = [2]string{"zero", "in an array"}
)

func numberOf(s string) uintptr { return uintptr(unsafe.Pointer(unsafe.StringData(s))) }

type threeWords struct{ data, len, cap uintptr }

type inner struct {
	S string
	K int
}

func setString(p unsafe.Pointer, s string) { *(*string)(p) = s }
