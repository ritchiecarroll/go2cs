package main

import "fmt"

type Arr [3]int

func (a *Arr) Set(i, v int) { a[i] = v }

type S struct{ a [2]int }

func f(x any) {
	switch v := x.(type) {
	case Arr:
		v.Set(0, 4)
		v[1] = 9
		fmt.Println(v)
	case [2]int:
		v[0] = 7
		p := &v
		p[1] = 8
		fmt.Println(v)
	case S:
		v.a[0] = 5
		q := &v
		q.a[1] = 6
		fmt.Println(v)
	}
}

func main() {
	a := Arr{1, 2, 3}
	var x any = a
	f(x)
	fmt.Println(x, a)
	var y any = [2]int{1, 2}
	f(y)
	fmt.Println(y)
	var z any = S{[2]int{1, 2}}
	f(z)
	fmt.Println(z)
}
