// A switch over a pointer parameter with another pointer parameter as a case.
package main

import "fmt"

type node struct{ n int }

func pick(p, q *node) string {
	switch p {
	case nil:
		return "nil"
	case q:
		return "q"
	}
	return "other"
}

func pickLocal(p *node) string {
	q := p
	r := &node{}
	switch p {
	case r:
		return "r"
	case q:
		return "q"
	}
	return "other"
}

func main() {
	a, b := &node{1}, &node{2}
	fmt.Println(pick(nil, a), pick(a, a), pick(a, b), pickLocal(a))
}
