package main

import "fmt"

type counter struct{ n int }

func (c *counter) Add() int { c.n++; return c.n }

type value struct{ n int }

func (v value) Get() int { return v.n }

type page struct {
	counter
	value
}

func main() {
	p := &page{counter{1}, value{5}}
	fmt.Println(p.Add(), p.Get())
	fmt.Println((&page{counter{2}, value{6}}).Add())
}
