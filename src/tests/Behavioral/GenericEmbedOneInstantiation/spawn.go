package main

import "fmt"

// A goroutine whose function returns a result nobody takes, promoted from a generic struct: `go x.get()`.

var c = make(chan string, 4)

type cell[V any] struct{ v V }

func (r *cell[V]) get() V           { c <- "get"; return r.v }
func (r *cell[V]) nop()             { c <- "nop" }
func (r cell[V]) val() V            { c <- "val"; return r.v }
func (r *cell[V]) pair() (V, error) { c <- "pair"; return r.v, nil }
func (r *cell[V]) arr() [2]V        { c <- "arr"; return [2]V{r.v} }

type wrap struct {
	n int
	cell[int]
}

type ptrwrap struct {
	n int
	*cell[string]
}

type twice struct {
	n int
	wrap
}

type over[T any] struct {
	cell[T]
	k string
}

func spawned() {
	x := wrap{9, cell[int]{1}}
	go x.get()
	fmt.Println(<-c)
	go x.nop()
	fmt.Println(<-c)
	go x.val()
	fmt.Println(<-c)
	go x.pair()
	fmt.Println(<-c)
	go x.arr()
	fmt.Println(<-c)
	y := ptrwrap{1, &cell[string]{"s"}}
	go y.get()
	fmt.Println(<-c)
	go y.val()
	fmt.Println(<-c)
	d := &twice{1, x}
	go d.get()
	fmt.Println(<-c)
	go d.val()
	fmt.Println(<-c)
	gg := over[int]{cell[int]{5}, "k"}
	go gg.get()
	fmt.Println(<-c)
	gp := &gg
	go gp.pair()
	fmt.Println(<-c)

}
