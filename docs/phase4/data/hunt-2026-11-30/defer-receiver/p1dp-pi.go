package main

import "fmt"

type Count int

func (c *Count) Inc() { *c += 10 }

type List []int

func (l *List) Push(k int) { *l = append(*l, k) }

func a(x any) {
	switch v := x.(type) {
	case Count:
		defer func() { fmt.Println("a count end", int(v)) }()
		defer v.Inc()
	case List:
		defer func() { fmt.Println("a list end", len(v)) }()
		defer v.Push(1)
	}
}

func b(x any) {
	switch v := x.(type) {
	case Count:
		defer v.Inc()
		v = 5
		fmt.Println("b count", int(v))
	case List:
		go v.Push(1)
	}
}

func main() {
	a(Count(1))
	a(List{1})
	b(Count(1))
}
