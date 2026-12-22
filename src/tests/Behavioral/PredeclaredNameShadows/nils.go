package main

import "fmt"

func early(p *int) (bool, string) {
	isNil := p == nil
	nil := "s"
	return isNil, nil
}

func param(nil int, p *int) (int, bool) { return nil + 1, p != &nil }

func result() (nil error) {
	if nil == fmt.Errorf("x") {
		return
	}
	return
}

func constant() int {
	const nil = 4
	return nil * 2
}

func nilsInside(p *int) string {
	s := ""
	for nil := 0; nil < 2; nil++ {
		s += fmt.Sprint(nil)
	}
	if nil, ok := map[int]int{1: 2}[1]; ok {
		s += fmt.Sprint(nil)
	}
	f := func() int { nil := 5; nil++; return nil }
	if p == nil {
		s += "nil"
	}
	return s + fmt.Sprint(f())
}

func boxed() int {
	nil := 1
	q := &nil
	*q = 6
	return nil
}

func boolean() (bool, int) {
	t := true
	true := 3
	return t, true
}

func nils() {
	fmt.Println(early(nil))
	x := 1
	fmt.Println(early(&x))
	fmt.Println(param(3, &x))
	fmt.Println(result() == nil, constant(), nilsInside(nil), boxed())
	fmt.Println(boolean())
}
