package main

import "fmt"

type inner struct{ v int }

var kept *inner

func (i *inner) Add(n int) {
	i.v += n
	kept = i
}

type base struct{ inner }

type mid struct{ base }

type deep mid

type outer struct{ base }

func main() {
	chp := make(chan *deep, 2)
	dp := &deep{}
	dp.v = 26
	chp <- dp
	(*<-chp).base.inner.Add(1)
	fmt.Println("star recv defined:", dp.v)
	chp <- dp
	(<-chp).base.inner.Add(1)
	fmt.Println("recv defined:", dp.v)
	cho := make(chan *outer, 2)
	op := &outer{}
	cho <- op
	(*<-cho).base.inner.Add(1)
	fmt.Println("star recv:", op.v)
	cho <- op
	(<-cho).base.inner.Add(1)
	fmt.Println("recv:", op.v)
	cho <- op
	q := &(*<-cho).base.inner
	q.Add(5)
	fmt.Println("star recv address:", op.v)
}
