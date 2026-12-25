package main

import "fmt"

type In struct{ X int }
type S struct {
	A *In
	B []*In
	M map[string]*In
}

func main() {
	i := &In{1}
	fmt.Printf("%v %+v\n", i, i)
	s := &S{}
	fmt.Printf("%v %+v\n", s, s)
	pp := &i
	fmt.Println(*pp == i, (*pp).X)
	a := &[2]int{1, 2}
	sl := &[]string{"x"}
	m := &map[string]int{"k": 1}
	fmt.Println(a, sl, m)
	fmt.Printf("%v %+v\n", a, sl)
	var np *In
	var nps *[]int
	fmt.Println(np, nps)
	fmt.Printf("%v %+v %s %d\n", np, np, np, np)
}
