package main

import (
	"fmt"
	"regexp"
)

type job interface{ do() string }
type a struct{}
type b struct{}

func (a) do() string { return fmt.Sprint("a sees ", re != nil, m != nil) }
func (b) do() string {
	done := make(chan string)
	go func() { done <- fmt.Sprint("b sees ", re != nil, m != nil) }()
	return <-done
}
func run(j job) string { s := j.do(); fmt.Println(s); return s }

var jobs = []job{a{}, b{}}
var one = run(jobs[0]) // no goroutine
var re = regexp.MustCompile("x+")
var m = make(map[int]int)

func main() { fmt.Println(one, re, len(m), run(jobs[1])) }
