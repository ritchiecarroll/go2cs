package main

import (
	"fmt"
	"unsafe"
)

// Go's == and map keys ignore a blank field, and a composite literal evaluates a value for one without storing it.
type blanks struct {
	a int
	_ int
	b int
	_ string
}

type onlyBlank struct{ _ int }

type blankBox[T comparable] struct {
	v T
	_ T
}

type nested struct {
	blanks
	in  blanks
	arr [2]blanks
}

// noCompare is not comparable, though its one non-comparable field is blank.
type noCompare struct {
	n int
	_ []int
}

// sized's blank fields have a zero value that is not all zero bytes in C#: an array, and a struct that holds one.
type sized struct {
	n int
	a [2]int
}
type padded struct {
	a int
	_ sized
	_ [3]int
	b int
	_ sized
}
type paddedBox[T any] struct {
	v T
	_ sized
}

// underscored's field __ is an ordinary field beside two blank ones.
type underscored struct {
	a  int
	_  int
	__ int
	_  int
}

type underscoredEmbed struct{ underscored }

type bits struct{ a, _, b int32 }

func noted(n int) int {
	fmt.Println("evaluated", n)
	return n
}

func blankFields() {
	x := blanks{1, 7, 2, "x"}
	y := blanks{1, noted(8), 2, "y"}
	z := blanks{1, 7, 3, "x"}
	fmt.Println(x == y, x != y, x == z, x)
	fmt.Printf("%v %+v\n", y, y)

	var ax, ay any = x, y
	fmt.Println(ax == ay, ax != ay)

	keys := map[blanks]int{}
	keys[x]++
	keys[y]++
	keys[z]++
	fmt.Println(len(keys), keys[blanks{a: 1, b: 2}])

	anys := map[any]int{}
	anys[x]++
	anys[y]++
	fmt.Println(len(anys))

	fmt.Println(onlyBlank{1} == onlyBlank{2}, len(map[onlyBlank]bool{{1}: true, {2}: true}))
	fmt.Println(blankBox[string]{"v", "a"} == blankBox[string]{"v", "b"}, blankBox[string]{"v", "a"} == blankBox[string]{"w", "a"})

	n1 := nested{x, x, [2]blanks{x, y}}
	n2 := nested{y, y, [2]blanks{y, x}}
	fmt.Println(n1 == n2, len(map[nested]bool{n1: true, n2: true}))

	anon1 := struct{ a, _ int }{1, 2}
	anon2 := struct{ a, _ int }{1, 3}
	fmt.Println(anon1 == anon2, anon1)

	p1 := padded{}
	p2 := padded{a: 1, b: 2}
	p3 := padded{1, sized{5, [2]int{6, 7}}, [3]int{8, 9, 10}, 2, sized{n: 4}}
	fmt.Println(p1, *new(padded))
	fmt.Println(p2, p3, p2 == p3)
	fmt.Println(paddedBox[int]{}, paddedBox[int]{v: 1}, paddedBox[int]{1, sized{n: 3}})

	w1, w2 := underscored{1, 2, 3, 4}, underscored{1, 5, 9, 4}
	w3 := underscored{a: 1, __: 3}
	fmt.Println(w1 == w2, w1 == w3, len(map[underscored]int{w1: 1, w2: 2, w3: 3}))
	fmt.Println(w1, w2, w3)
	q := &w1.__
	*q = 7
	e := underscoredEmbed{w1}
	r := &e.__
	*r++
	fmt.Println(w1.__, e.__, e == underscoredEmbed{w1})

	// A blank field holds another value only by a write through unsafe, and == and a map key still leave it out.
	b1, b2 := bits{a: 1, b: 2}, bits{a: 1, b: 2}
	*(*int32)(unsafe.Add(unsafe.Pointer(&b1), 4)) = 9
	fmt.Println(*(*[3]int32)(unsafe.Pointer(&b1)), b1 == b2, any(b1) == any(b2), len(map[bits]bool{b1: true, b2: true}))

	defer func() { fmt.Println(recover()) }()
	var u, v any = noCompare{1, nil}, noCompare{1, nil}
	fmt.Println(u == v)
}
