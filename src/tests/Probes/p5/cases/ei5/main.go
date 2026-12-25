package main

import "fmt"

type Speaker interface {
	Speak(x int) string
}

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog ", d.n, x) }

type wrap struct {
	Speaker
	id int
}

type Wrap2 wrap

func (w *Wrap2) Id() int { return w.id }

func main() {
	v := Wrap2{dog{1}, 2}
	p := &v
	f := v.Speak
	fmt.Println(v.Speak(3), f(1), p.Speak(2), v.Id())
}
