package main

import "fmt"

const word = "word"

var c = make(chan int, 9)
var m = map[string]int{}
var x int

func one() int         { return <-c }
func at(s string) *int { fmt.Println(s); return &x }
func f1()              { m[word[:2]] = one() }
func f2()              { *at("abc"[1:]) = one() }
func f3()              { m["ab"[1:]] += one() }
func f4()              { var ok bool; m["ab"[1:]], ok = <-c; _ = ok }
func f5()              { k := "key"[:1]; m[k] = one() }
func f6()              { m["abc"[:1]] = len(c) }
func f7()              { i := 1; m["abc"[i:]] = one() }
func f8()              { c <- len("abc"[1:]) + one() }

func main() {
	for range 8 {
		c <- 1
	}
	f1()
	f2()
	f3()
	f4()
	f5()
	f6()
	f7()
	f8()
	fmt.Println(m, x)
}
