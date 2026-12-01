package main

import "fmt"

type AC struct{ arr [2]int }

func (c AC) Report() int {
	fmt.Println("report", c.arr[0])
	return 0
}

func (c AC) list(labels ...string) {
	fmt.Println(labels, c.arr[0])
}

func (c AC) show(label string) { fmt.Println(label, c.arr[0]) }

func (c AC) quiet() { fmt.Println("quiet", c.arr[0]) }

func main() {
	s := AC{[2]int{1, 0}}
	defer s.Report()
	s.arr[0] = 10
	t := AC{[2]int{2, 0}}
	defer t.list("variadic")
	t.arr[0] = 20
	u := AC{[2]int{3, 0}}
	defer u.show("plain")
	u.arr[0] = 30
	w := AC{[2]int{4, 0}}
	defer w.quiet()
	w.arr[0] = 40
	x := AC{[2]int{5, 0}}
	defer func() { x.arr[0] = 51 }()
	defer x.Report()
	x.arr[0] = 50
}
