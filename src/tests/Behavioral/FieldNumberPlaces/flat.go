package main

import (
	"fmt"
	"unsafe"
)

// A matrix walked flat from its first element, each in a variable that nothing else has asked the address of.
type matrix [3][4]int

type record struct {
	name string
	v    [2]int32
	n    int32
}

func fill(m *matrix) *matrix {
	for i := range m {
		for j := range m[i] {
			m[i][j] = i*4 + j
		}
	}
	return m
}

func walk(p *int) (sum int) {
	for i := 0; i < 12; i++ {
		sum = sum*3 + *(*int)(unsafe.Add(unsafe.Pointer(p), i*8))
	}
	return sum
}

var pkgMatrix matrix

func flatWalks() {
	var local matrix
	fmt.Println("flat", walk(&fill(&local)[0][0]), walk(&fill(&pkgMatrix)[0][0]), walk(&fill(new(matrix))[0][0]))

	rows := make([][4]int, 3)
	copy(rows, fill(new(matrix))[:])
	fmt.Println("rows of a slice", walk(&rows[0][0]))

	in := new(struct {
		name string
		m    matrix
	})
	fill(&in.m)
	fmt.Println("in a struct", walk(&in.m[0][0]))

	m := fill(new(matrix))
	*(*int)(unsafe.Add(unsafe.Pointer(&m[0][1]), 32)) = 100
	fmt.Println("stored", m[1][1], *(*int)(unsafe.Add(unsafe.Pointer(&m[2][0]), -8)))

	names := new([3][2]string)
	names[1][1] = "x"
	fmt.Println("strings", *(*string)(unsafe.Add(unsafe.Pointer(&names[0][1]), 32)))

	cube := new([2][2][2]int32)
	cube[1][0][1] = 9
	fmt.Println("cube", *(*int32)(unsafe.Add(unsafe.Pointer(&cube[0][0][0]), 20)))

	// From the array in one element of a slice to the next element.
	cells := []record{{n: 1}, {name: "next", n: 2}}
	size := int(unsafe.Sizeof(cells[0]))
	fmt.Println("cells", *(*int32)(unsafe.Add(unsafe.Pointer(&cells[0].v[1]), size+4)), *(*string)(unsafe.Add(unsafe.Pointer(&cells[0].n), size-24)))
}
