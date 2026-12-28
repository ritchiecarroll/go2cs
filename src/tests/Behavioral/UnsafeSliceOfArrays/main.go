package main

import (
	"fmt"
	"reflect"
	"sort"
	"unsafe"
)

type pair [2]int

type holder struct {
	name string
	key  [3]byte
}

// The shape of golang.org/x/sys/unix.Auxv: a flat buffer handed over as a slice of arrays.
func pairs(words []uintptr) [][2]uintptr {
	result := make([]uintptr, len(words))
	copy(result, words)
	return unsafe.Slice((*[2]uintptr)(unsafe.Pointer(&result[0])), len(words)/2)
}

func numbers(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func main() {
	vec := pairs([]uintptr{6, 4096, 16, 77})
	fmt.Println(vec, len(vec), cap(vec))
	vec = append(vec, [2]uintptr{1, 2})
	fmt.Println(vec)

	// Every store of a number or of a whole element reaches the buffer, and a store in the buffer reaches the elements.
	flat := numbers(8)
	view := unsafe.Slice((*[2]int)(unsafe.Pointer(&flat[0])), 4)
	inner := view[1][:]
	view[0][1] = 100
	view[1] = [2]int{20, 21}
	flat[6] = 60
	fmt.Println(flat, view, inner)

	view[2], view[3] = view[3], view[2]
	fmt.Println(flat, view)

	fmt.Println(copy(view[1:], view[:2]), flat)
	view = append(view[:1], [2]int{-1, -2}, [2]int{-3, -4})
	fmt.Println(flat, len(view), cap(view))

	element := &view[0]
	*element = [2]int{7, 8}
	element[0]++
	fmt.Println(flat)

	for i := range view {
		view[i][0] *= 2
	}

	var array [2]int
	for _, array = range view {
		array[0] = 0
	}

	fmt.Println(flat, array)

	ch := make(chan [2]int, 1)
	ch <- [2]int{31, 32}
	view[2] = <-ch
	reflect.ValueOf(view).Index(1).Set(reflect.ValueOf([2]int{41, 42}))
	fmt.Println(flat)

	whole := view[:4]
	sort.Slice(whole, func(i, j int) bool { return whole[i][0] > whole[j][0] })
	fmt.Println(flat, whole)
	clear(view[:2])
	fmt.Println(flat, whole)

	// From an element in the middle, over a variable of a defined array type, and of strings.
	middle := unsafe.Slice((*[2]int)(unsafe.Pointer(&flat[1])), 3)
	middle[2] = [2]int{51, 52}
	fmt.Println(flat, middle)

	p := pair{61, 62}
	named := unsafe.Slice(&p, 1)
	named[0] = pair{63, 64}
	fmt.Println(p, named, &named[0] == &p)

	texts := []string{"a", "b", "c", "d"}
	rows := unsafe.Slice((*[2]string)(unsafe.Pointer(&texts[0])), 2)
	rows[1] = [2]string{"x", "y"}
	texts[0] = "z"
	fmt.Println(texts, rows)

	// One array: a variable, a field, and an element of an array of arrays.
	a := [2]int{1, 2}
	one := unsafe.Slice(&a, 1)
	one[0] = [2]int{3, 4}
	fmt.Println(a, &one[0] == &a, &one[0][1] == &a[1])
	a = [2]int{5, 6}
	fmt.Println(one, len(one), cap(one))

	h := holder{name: "h", key: [3]byte{1, 2, 3}}
	key := unsafe.Slice(&h.key, 1)
	key[0] = [3]byte{4, 5, 6}
	fmt.Println(h)
	h = holder{name: "g", key: [3]byte{7, 8, 9}}
	fmt.Println(key, &key[0] == &h.key)

	fmt.Println(len(unsafe.Slice((*[2]int)(unsafe.Pointer(&flat[0])), 0)))
	fmt.Println(&view[1] == (*[2]int)(unsafe.Pointer(&flat[2])), unsafe.SliceData(view) == &view[0])
}
