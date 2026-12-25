package main

import "fmt"

type digest interface{ [4]byte | [8]byte }

type block[T digest] struct{ sum T }

func (b *block[T]) at(i int) *byte { return &b.sum[i] }

func clear[T digest](d *T) {
	p := &(*d)[0]
	*p = 0
}

func local[T digest](d T) T {
	p := &d[1]
	*p = 9
	return d
}

func main() {
	d := [4]byte{1, 2, 3, 4}
	clear(&d)
	fmt.Println(d, local(d))
	b := block[[8]byte]{sum: [8]byte{5, 6}}
	*b.at(1) = 7
	fmt.Println(b.sum)
}
