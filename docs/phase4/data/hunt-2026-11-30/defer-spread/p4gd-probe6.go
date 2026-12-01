package main

import "fmt"

type acc struct{ name string }

var done = make(chan bool)
var rel = make(chan bool)

func (a acc) add(xs ...int) { <-rel; fmt.Println("add", a.name, xs); done <- true }

func mk() acc { fmt.Println("mk"); return acc{"made"} }

func main() {
	xs := []int{1, 2}
	as := []acc{{"as1"}}
	go as[0].add(xs...)
	as[0] = acc{"as2"}
	rel <- true
	<-done
	go mk().add(xs...)
	fmt.Println("after go")
	rel <- true
	<-done
	go as[0].add(3, 4)
	as[0] = acc{"as3"}
	rel <- true
	<-done
}
