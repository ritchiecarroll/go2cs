package main

import "fmt"

type S struct{ A [2]int }

func main() {
	arr := [2]int{1, 2}
	var s [][2]int
	s = append(s, arr)
	arr[0] = 9
	fmt.Println(s, arr)
	st := S{[2]int{1, 2}}
	ss := append([]S{}, st, st)
	st.A[1] = 8
	ss[0].A[0] = 7
	fmt.Println(ss, st)
	v := func(xs ...[2]int) { xs[0][0] = -1 }
	v(arr)
	fmt.Println(arr)
	sv := []S{st}
	sv2 := append(sv[:0:0], sv...)
	sv2[0].A[0] = 100
	fmt.Println(sv[0], sv2[0])
}
