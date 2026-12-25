package main

import "fmt"

type Speaker interface{ Speak(x int) string }

type dog struct{ n int }

func (d dog) Speak(x int) string { return fmt.Sprint("dog ", d.n, x) }

type wrap struct {
	Speaker
	id int
}

func say[T Speaker](t T) string { return t.Speak(1) }

func main() {
	w := &wrap{dog{1}, 2}
	fmt.Println(say(w))
	fmt.Println(say(*w))
}
