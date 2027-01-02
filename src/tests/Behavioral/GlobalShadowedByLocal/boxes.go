package main

import (
	"fmt"
	"sync"
)

type settings struct {
	n    int
	list [2]int
	mu   sync.Mutex
}

func (s *settings) inc()            { s.n++ }
func (s *settings) self() *settings { return s }

// Package variables whose addresses are taken in functions that also declare a local of the name. The variable is spelled
// with its class (`main_package.conf`), and so is its box: `main_package.Ꮡconf`.
var (
	conf  settings
	table [3]int
	mu    sync.Mutex
	total int
	head  = &settings{}
)

func fieldThenLocal() {
	p := &conf.n
	*p = 3
	conf := *p + 1
	fmt.Println("field", conf, *p)
}

func elementThenLocal() {
	p := &table[1]
	*p = 4
	table := table[:]
	table[0]++
	fmt.Println("element", table, *p)
}

func methodsThenLocal() {
	conf.mu.Lock()
	f := conf.inc
	f()
	conf.self().inc()
	conf.mu.Unlock()
	conf := conf.n
	fmt.Println("methods", conf)
}

func wholeThenLocal() {
	p, q := &conf, &total
	p.n++
	*q = 7
	conf := conf.n
	total := total + 1
	fmt.Println("whole", conf, total, p.n, *q)
}

func deferredThenLocal() {
	mu.Lock()
	defer mu.Unlock()
	defer conf.inc()
	done := make(chan int)
	go func(p *int) { *p = 5; done <- 1 }(&conf.list[1])
	<-done
	p := &head.n
	*p = 9
	mu, conf := 1, "s"
	head := *head
	fmt.Println("deferred", mu, conf, head.n)
}

func rangeTarget() {
	for conf.list[0] = range 3 {
	}
	p, q := &conf.list, &conf
	p[0]++
	conf := q.list
	fmt.Println("range", conf)
}

func shadowedBoxes() {
	fieldThenLocal()
	elementThenLocal()
	methodsThenLocal()
	wholeThenLocal()
	deferredThenLocal()
	rangeTarget()
	fmt.Println(conf.n, conf.list, table, total, head.n)
}
