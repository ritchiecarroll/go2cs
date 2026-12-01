package main

import "fmt"

type List []int

func (l *List) Push(k int) { *l = append(*l, k) }

type Reg map[string]int

func (r *Reg) Reset() { *r = Reg{"fresh": 1} }

type Fn func() int

func (f *Fn) Set(k int) { *f = func() int { return k } }

type Ptr *int

func param(l List, r Reg, f Fn) {
	defer func() { fmt.Println("param end", len(l), len(r), f()) }()
	defer l.Push(1)
	defer r.Reset()
	defer f.Set(7)
}

func result() (l List) {
	defer l.Push(1)
	return List{1, 2}
}

func local() {
	var l List
	r := Reg{}
	defer func() { fmt.Println("local end", len(l), len(r)) }()
	defer l.Push(1)
	defer r.Reset()
}

func (l List) recv() {
	defer func() { fmt.Println("recv end", len(l)) }()
	defer l.Push(1)
}

func goParam(l List) {
	done := make(chan bool)
	go l.pushDone(done)
	<-done
	fmt.Println("go param", len(l))
}

func (l *List) pushDone(done chan bool) { *l = append(*l, 9); done <- true }

func main() {
	param(nil, nil, func() int { return 0 })
	fmt.Println("result", len(result()))
	local()
	List{}.recv()
	goParam(nil)
}
