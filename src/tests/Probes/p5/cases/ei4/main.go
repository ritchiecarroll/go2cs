package main

import "fmt"

type Speaker interface{ Speak(x int) string }

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog ", d.n, x) }

type cat struct{ n int }

func (c cat) Speak(x int) string { return fmt.Sprint("cat ", c.n, x) }

type deep struct {
	cat
	k int
}

type wrap struct {
	Speaker
	deep
	id int
}

func main() {
	v := wrap{dog{1}, deep{cat{5}, 1}, 2}
	fmt.Println(v.Speak(3))
	f := v.Speak
	fmt.Println(f(1))
	defer func(f func(int) string) { fmt.Println(f(4)) }(v.Speak)
}
