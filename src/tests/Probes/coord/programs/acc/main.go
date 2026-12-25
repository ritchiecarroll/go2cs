package main

import "fmt"

var gan struct {
	A [2]int
	N int
}

func getan() struct {
	A [2]int
	N int
} {
	return gan
}

type Wan struct {
	In struct {
		A [2]int
		N int
	}
	As [2]struct {
		A [2]int
		N int
	}
}

func (w Wan) Get() struct {
	A [2]int
	N int
} {
	return w.In
}

func main() {
	var w Wan
	w.In = getan()
	w.As[1] = w.In
	fmt.Println(w, w.Get())
}
