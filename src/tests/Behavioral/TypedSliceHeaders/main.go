package main

import (
	"fmt"
	"sync"
	"unsafe"
)

// A slice's and a string's header with a pointer to an element first.
type bytesHeader struct {
	Data *byte
	Len  int
	Cap  int
}

type textHeader struct {
	Data *byte
	Len  int
}

type sliceOf[T any] struct {
	Data *T
	Len  int
	Cap  int
}

type point struct {
	X, Y int
}

type node struct {
	name string
	next *node
}

// The same shape, never a view.
type span struct {
	first *byte
	from  int
	to    int
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()

	fmt.Print(name, ": ")
	f()
}

func header[T any](s *[]T) *sliceOf[T] {
	return (*sliceOf[T])(unsafe.Pointer(s))
}

func readOf[T any](s []T) (first T, n int, c int) {
	h := header(&s)

	if h.Data != nil {
		first = *h.Data
	}

	return first, h.Len, h.Cap
}

func text(b []byte) string {
	h := (*bytesHeader)(unsafe.Pointer(&b))
	t := textHeader{h.Data, h.Len}
	return *(*string)(unsafe.Pointer(&t))
}

func bytesOf(s string) []byte {
	h := (*textHeader)(unsafe.Pointer(&s))
	b := bytesHeader{h.Data, h.Len, h.Len}
	return *(*[]byte)(unsafe.Pointer(&b))
}

type holder struct {
	id   int
	data []byte
	name string
}

func reads() {
	src := []byte("hello world")

	try("bytes", func() { fmt.Println(readOf(src)) })
	try("tail", func() { fmt.Println(readOf(src[6:9])) })
	try("ints", func() { fmt.Println(readOf([]int{7, 8, 9}[1:])) })
	try("floats", func() { fmt.Println(readOf([]float64{1.5, 2.5})) })
	try("strings", func() { fmt.Println(readOf([]string{"a", "b"})) })
	try("structs", func() { fmt.Println(readOf([]point{{1, 2}, {3, 4}}[1:])) })
	try("pointers", func() {
		p, n, c := readOf([]*node{{name: "n"}})
		fmt.Println(p.name, n, c)
	})
	try("slices", func() { fmt.Println(readOf([][]int{{1}, {2, 3}}[1:])) })
	try("nil", func() { fmt.Println(readOf[int](nil)) })
	try("empty", func() {
		s := make([]byte, 0, 4)
		h := (*bytesHeader)(unsafe.Pointer(&s))
		fmt.Println(h.Data != nil, h.Len, h.Cap)
	})
	try("copied header", func() {
		h := *(*bytesHeader)(unsafe.Pointer(&src))
		*h.Data = 'J'
		fmt.Println(string(src), h.Len, h.Cap)
		*h.Data = 'h'
	})
	try("the same element", func() {
		h := (*bytesHeader)(unsafe.Pointer(&src))
		fmt.Println(h.Data == &src[0], h.Data == unsafe.SliceData(src), h.Data == &src[1])
	})
	try("written through Data", func() {
		b := []int{1, 2, 3}
		h := header(&b)
		*h.Data = 40
		*h.Data += 2
		fmt.Println(b)
	})
	try("the next element", func() {
		h := (*bytesHeader)(unsafe.Pointer(&src))
		fmt.Println(*(*byte)(unsafe.Add(unsafe.Pointer(h.Data), 4)), string(unsafe.Slice(h.Data, 5)))
	})
	try("string", func() {
		s := "header"[1:]
		h := (*textHeader)(unsafe.Pointer(&s))
		fmt.Println(*h.Data, h.Len)
	})
	try("empty string", func() {
		s := ""
		h := (*textHeader)(unsafe.Pointer(&s))
		fmt.Println(h.Len)
	})
	try("field", func() {
		x := holder{id: 1, data: src[:5], name: "field"}
		d, n := (*bytesHeader)(unsafe.Pointer(&x.data)), (*textHeader)(unsafe.Pointer(&x.name))
		fmt.Println(*d.Data, d.Len, d.Cap, *n.Data, n.Len)
		x.data = src[6:]
		fmt.Println(*d.Data, d.Len, d.Cap)
	})
	try("element", func() {
		all := [][]byte{src[:1], src[4:7]}
		h := (*bytesHeader)(unsafe.Pointer(&all[1]))
		fmt.Println(*h.Data, h.Len, h.Cap)
	})
	try("there and back", func() {
		s := text(src)
		b := bytesOf(s)
		fmt.Println(s, len(b), cap(b), &b[0] == &src[0])
	})
}

func stores() {
	src := []byte("hello world")
	data := (*bytesHeader)(unsafe.Pointer(&src)).Data

	try("length first", func() {
		ret := []byte{}
		h := (*bytesHeader)(unsafe.Pointer(&ret))
		h.Len = 3
		h.Cap = 8
		h.Data = data
		fmt.Println(string(ret), len(ret), cap(ret))
	})
	try("data first", func() {
		var ret []byte
		h := (*bytesHeader)(unsafe.Pointer(&ret))
		h.Data = data
		h.Len = 3
		h.Cap = 8
		fmt.Println(string(ret), len(ret), cap(ret))
	})
	try("together", func() {
		var ret []byte
		h := (*bytesHeader)(unsafe.Pointer(&ret))
		h.Data, h.Len, h.Cap = data, 4, 4
		fmt.Println(string(ret), len(ret), cap(ret))
	})
	try("whole", func() {
		var ret []byte
		h := (*bytesHeader)(unsafe.Pointer(&ret))
		*h = bytesHeader{data, 5, 11}
		fmt.Println(string(ret), len(ret), cap(ret))
	})
	try("counted", func() {
		ret := src[:2]
		h := (*bytesHeader)(unsafe.Pointer(&ret))
		h.Len++
		fmt.Println(string(ret))
		h.Len += 2
		fmt.Println(string(ret))
		h.Len--
		fmt.Println(string(ret))

		for h.Len > 1 {
			h.Len--
		}

		fmt.Println(string(ret))
	})
	try("in one expression", func() {
		var ret []byte
		(*bytesHeader)(unsafe.Pointer(&ret)).Data = data
		(*bytesHeader)(unsafe.Pointer(&ret)).Cap = 11
		(*bytesHeader)(unsafe.Pointer(&ret)).Len = 6
		(*bytesHeader)(unsafe.Pointer(&ret)).Len++
		fmt.Println(string(ret), len(ret), cap(ret))
	})
	try("structs", func() {
		all := []point{{1, 2}, {3, 4}, {5, 6}}
		var ret []point
		h := header(&ret)
		h.Data = &all[1]
		h.Len = 2
		h.Cap = 2
		ret[0].X = 30
		fmt.Println(ret, all)
	})
	try("nodes", func() {
		all := []*node{{name: "a"}, {name: "b"}}
		var ret []*node
		h := header(&ret)
		h.Data, h.Len, h.Cap = &all[0], 2, 2
		ret[1] = &node{name: "c", next: ret[0]}
		fmt.Println(all[1].name, all[1].next.name)
	})
	try("string", func() {
		var s string
		h := (*textHeader)(unsafe.Pointer(&s))
		h.Data = data
		h.Len = 5
		fmt.Println(s, len(s))
		h.Len = 2
		fmt.Println(s, len(s))
	})
	try("field", func() {
		x := &holder{}
		h := (*bytesHeader)(unsafe.Pointer(&x.data))
		h.Data, h.Len, h.Cap = data, 3, 3
		n := (*textHeader)(unsafe.Pointer(&x.name))
		n.Data, n.Len = data, 4
		fmt.Println(string(x.data), x.name)
	})
	try("returned", func() {
		f := func() []byte {
			ret := []byte{}
			h := (*bytesHeader)(unsafe.Pointer(&ret))
			h.Len = 5
			h.Cap = 8
			h.Data = data
			return ret
		}

		b := f()
		b[0] = 'H'
		fmt.Println(string(b), string(src))
		b = append(b, "!!"...)
		fmt.Println(len(b), string(src))
	})
	try("a plain struct", func() {
		s := span{data, 1, 2}
		p := &s
		p.from++
		p.to = 9
		fmt.Println(*p.first, s.from, s.to)
	})
}

// Several goroutines read one slice, and one string, through a header each and through one they share.
func shared() {
	src := []byte("shared by all")
	name := "a name"
	one := (*bytesHeader)(unsafe.Pointer(&src))
	sums := make([]int, 8)

	var wg sync.WaitGroup

	for g := range sums {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range 2000 {
				own := (*bytesHeader)(unsafe.Pointer(&src))
				t := (*textHeader)(unsafe.Pointer(&name))
				sums[g] += int(*own.Data) + own.Len + own.Cap + int(*one.Data) + one.Len + int(*t.Data) + t.Len
			}
		}()
	}

	wg.Wait()
	fmt.Println(sums)
}

func main() {
	reads()
	stores()
	shared()
}
