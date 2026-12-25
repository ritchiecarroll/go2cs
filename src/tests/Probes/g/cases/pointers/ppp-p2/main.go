package main

import "fmt"

func useI(v int)   { fmt.Println(v) }
func useP(p *int)  { fmt.Println(*p) }
func useQ(q **int) { fmt.Println(**q) }

func d1(p *int)    { defer useI(*p); *p = 2 }
func d2(pp **int)  { defer useI(**pp); defer useP(*pp); **pp = 3 }
func d3(pp ***int) { defer useI(***pp); defer useP(**pp); defer useQ(*pp); ***pp = 4 }

func g1(p *int, done chan bool)    { go func(v int) { useI(v); done <- true }(*p) }
func g2(pp **int, done chan bool)  { go func(p *int) { useP(p); done <- true }(*pp) }

func main() {
	x := 1
	p := &x
	q := &p
	d1(p)
	d2(q)
	d3(&q)
	done := make(chan bool)
	g1(p, done)
	<-done
	g2(q, done)
	<-done
}
