package main

import "fmt"

type S struct{ A [2]int }

func main() {
	var j any = [2]int{1, 2}
	k := j.([2]int)
	k[1] = 7
	fmt.Println(j, k)
	k2, ok := j.([2]int)
	k2[0] = 9
	fmt.Println(j, k2, ok)
	var s any = S{[2]int{1, 2}}
	t := s.(S)
	t.A[0] = 5
	fmt.Println(s, t)
	switch v := j.(type) {
	case [2]int:
		v[0] = -1
		fmt.Println(j, v)
	}
	var st any = struct{ X int }{1}
	u := st.(struct{ X int })
	u.X = 2
	fmt.Println(st, u)
}
