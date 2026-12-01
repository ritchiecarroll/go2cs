package main

import "fmt"

type AC struct{ arr [2]int }

func (c AC) show(label string) { fmt.Println(label, c.arr[0]) }

type AW struct{ *AC }

type AV struct{ AC }

type AD struct{ AW }

type HF struct{ in AC }

func deferEmbeds() {
	w := AW{&AC{[2]int{1, 0}}}
	defer w.show("defer ptr embed")
	w.arr[0] = 10
	v := AV{AC{[2]int{2, 0}}}
	defer v.show("defer value embed")
	v.arr[0] = 20
	d := AD{AW{&AC{[2]int{3, 0}}}}
	defer d.show("defer deep embed")
	d.arr[0] = 30
	pw := &AW{&AC{[2]int{4, 0}}}
	defer pw.show("defer ptr to embed")
	pw.arr[0] = 40
	h := HF{AC{[2]int{5, 0}}}
	defer h.in.show("defer field")
	h.in.arr[0] = 50
	pv := &AV{AC{[2]int{6, 0}}}
	defer pv.show("defer ptr value embed")
	pv.arr[0] = 60
	defer w.AC.show("defer explicit embed")
	w.arr[0] = 11
}

func goEmbeds() {
	done := make(chan bool)
	w := AW{&AC{[2]int{7, 0}}}
	ready := make(chan bool)
	gate := func(c AC, label string) {
		<-ready
		c.show(label)
		done <- true
	}
	go gate(*w.AC, "go deref arg")
	w.arr[0] = 70
	ready <- true
	<-done
	x := AW{&AC{[2]int{8, 0}}}
	f := x.show
	x.arr[0] = 80
	f("method value ptr embed")
}

func main() {
	deferEmbeds()
	goEmbeds()
}
