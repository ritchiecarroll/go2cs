package main

import "fmt"

var c = make(chan int, 9)
var m = map[string]int{}

func st() string { return "t" }
func one() int   { return <-c }
func two(a string, b int) string { return fmt.Sprint(a, b) }

func f1() { k := "k"[:0]; m[st()+k] = one() }
func f2() { k := "k"[:1]; m[k] = one() }
func f3() string { return two("abc"[1:], one()) }
func f4() string { return two(st()+"abc"[1:], one()) }
func f5() string { s := "abc"[1:]; one(); return s }
func f6() string { return fmt.Sprint("abc"[1:], one()) }
func f7() bool { return "abc"[1:] == two("b", one()) }
func f8() byte { return "abc"[one()] }
func f9() string { return "abc"[one():] }
func f10() (string, int) { return "abc"[1:], one() }
func f11() { m["ab"] = one() }
func f12() { m[st()+"k"] = one() }
func f13() { x := []string{"abc"[1:], two("a", one())}; fmt.Println(x) }

func main() {
	for range 8 {
		c <- 1
	}
	f1()
	f2()
	fmt.Println(f3(), f4(), f5(), f6(), f7(), f8())
	for range 6 {
		c <- 1
	}
	fmt.Println(f9())
	fmt.Println(f10())
	f11()
	f12()
	f13()
	fmt.Println(m)
}
