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

type AW struct{ *AC }

type AV struct{ AC }

func main() {
	w := AW{&AC{[2]int{1, 0}}}
	go w.show("go ptr embed")
	w.arr[0] = 10
	ready <- true
	<-done
	pv := &AV{AC{[2]int{2, 0}}}
	go pv.show("go ptr value embed")
	pv.arr[0] = 20
	ready <- true
	<-done
	s := AC{[2]int{3, 0}}
	go s.show("go plain")
	s.arr[0] = 30
	ready <- true
	<-done
}
