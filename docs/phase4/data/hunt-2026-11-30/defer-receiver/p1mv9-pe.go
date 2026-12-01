package main

import "fmt"

type AC struct{ arr [2]int }

var ready = make(chan bool)
var done = make(chan bool)

func (c AC) show(label string) {
	<-ready
	fmt.Println(label, c.arr[0])
	done <- true
}

func (c AC) quiet() {
	<-ready
	fmt.Println("quiet", c.arr[0])
	done <- true
}

type HF struct{ in AC }

func wait() {
	ready <- true
	<-done
}

func main() {
	lbl := "go var arg"
	s := AC{[2]int{1, 0}}
	go s.show(lbl)
	s.arr[0] = 10
	wait()
	t := AC{[2]int{2, 0}}
	go t.quiet()
	t.arr[0] = 20
	wait()
	vs := []AC{{[2]int{3, 0}}}
	go vs[0].show("go elem")
	vs[0].arr[0] = 30
	wait()
	h := HF{AC{[2]int{4, 0}}}
	go h.in.show("go field")
	h.in.arr[0] = 40
	wait()
	p := &AC{[2]int{5, 0}}
	go p.show("go ptr")
	p.arr[0] = 50
	wait()
	u := AC{[2]int{6, 0}}
	go u.show("go const arg")
	u.arr[0] = 60
	wait()
	a := [2]int{7, 0}
	go func(x [2]int) {
		<-ready
		fmt.Println("go array arg", x[0])
		done <- true
	}(a)
	a[0] = 70
	wait()
	z := AC{[2]int{8, 0}}
	go func(x AC) {
		<-ready
		fmt.Println("go struct arg", x.arr[0])
		done <- true
	}(z)
	z.arr[0] = 80
	wait()
}
