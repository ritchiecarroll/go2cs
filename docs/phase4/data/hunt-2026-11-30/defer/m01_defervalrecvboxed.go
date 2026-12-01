package main

import "fmt"

type T struct{ n int }

func (t T) show()  { fmt.Println("show", t.n) }
func (t *T) pshow() { fmt.Println("pshow", t.n) }

func main() {
	t := T{1}
	defer t.show()
	defer t.pshow()
	t.n = 5
}
