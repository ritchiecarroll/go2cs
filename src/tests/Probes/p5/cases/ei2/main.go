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
	*deep
	id int
}

type wrap2 struct {
	Speaker
	id int
}

func main() {
	v := wrap{dog{1}, &deep{cat{5}, 1}, 2}
	p := &v
	f := v.Speak
	g := p.Speak
	fmt.Println(f(1), g(2), v.Speak(3))
	v2 := wrap2{dog{1}, 2}
	p2 := &v2
	f2 := v2.Speak
	g2 := p2.Speak
	fmt.Println(f2(1), g2(2), v2.Speak(3))
}
