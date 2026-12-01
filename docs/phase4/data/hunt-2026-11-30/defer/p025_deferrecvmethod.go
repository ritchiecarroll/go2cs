package main

import "fmt"

type Guard struct{ name string }

func (g *Guard) recoverIt() {
	if r := recover(); r != nil {
		fmt.Println(g.name, "recovered", r)
	}
}

func (g Guard) recoverVal() {
	fmt.Println(g.name, "val recover", recover())
}

func a() {
	g := &Guard{"ptr"}
	defer g.recoverIt()
	panic("A")
}

func b() {
	g := Guard{"val"}
	defer g.recoverVal()
	g.name = "changed"
	panic("B")
}

func c() {
	f := (&Guard{"mv"}).recoverIt
	defer f()
	panic("C")
}

func d() {
	defer (*Guard).recoverIt(&Guard{"mexpr"})
	panic("D")
}

func main() {
	a()
	b()
	c()
	d()
	fmt.Println("end")
}
