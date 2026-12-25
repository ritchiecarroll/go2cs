package main

import "fmt"

type starter interface{ Go(func()) }
type real struct{}

func (real) Go(f func()) { go f() }

var base = 40
var s starter = real{}
var ready = start()

func start() bool { c := make(chan bool); s.Go(func() { c <- base == 40 }); return <-c }

func main() { fmt.Println(ready) }
