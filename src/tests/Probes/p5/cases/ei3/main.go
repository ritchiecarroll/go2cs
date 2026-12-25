package main

import "fmt"

type Speaker interface{ Speak(x int) string }

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog ", d.n, x) }

type cat struct{ n int }

func (c *cat) Speak(x int) string { return fmt.Sprint("cat ", c.n, x) }

type deep struct {
	cat
	k int
}

type wrap struct {
	Speaker
	deep
	id int
}

func (w *wrap) Id() int { return w.id }

type wrap2 struct {
	Speaker
	id int
}

func (w *wrap2) Id() int { return w.id }

func main() {
	v2 := wrap2{dog{1}, 2}
	f2 := v2.Speak
	fmt.Println(f2(1), v2.Id())
	defer func(f func(int) string) { fmt.Println(f(4)) }(v2.Speak)
	v := wrap{dog{1}, deep{cat{5}, 1}, 2}
	f := v.Speak
	fmt.Println(f(1), v.Speak(3))
	p := &v
	h := p.Speak
	fmt.Println(h(2), v.Id())
}
