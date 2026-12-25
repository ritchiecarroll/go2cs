package main

import "fmt"

type item struct{ n int }
type dch struct{ dat chan item }
type PS *dch

func mk() *dch { return &dch{make(chan item, 1)} }

func take(U PS, V PS) { V.dat <- item{1} }

func main() {
	var u, v PS = mk(), mk()
	go take(u, v)
	fmt.Println((<-v.dat).n)
	w := mk()
	go take(w, v)
	fmt.Println((<-v.dat).n)
}
