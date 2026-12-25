package main

import "fmt"

func cmpTilde[P interface {
	~*[3]int
	comparable
}](p, q P) (s int) {
	if p == q {
		s = 1000
	}
	for _, v := range p {
		s += v
	}
	return
}

func cmpExact[P interface {
	*[3]int
	comparable
}](p, q P) (s int) {
	if p == q {
		s = 2000
	}
	for i, v := range p {
		s += i + v
	}
	return
}

func main() {
	d := [3]int{7, 2, 9}
	fmt.Println(cmpTilde(&d, &d), cmpExact(&d, &d))
}
