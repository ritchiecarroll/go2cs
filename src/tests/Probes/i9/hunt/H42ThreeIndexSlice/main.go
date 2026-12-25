package main

import "fmt"

var keep [][]int

func main() {
	base := []int{0, 1, 2, 3, 4, 5}
	s := base[1:3:3]
	fmt.Println(s, len(s), cap(s))
	s = append(s, 100)
	fmt.Println(base, s)
	t := base[1:3:5]
	t = append(t, 200)
	fmt.Println(base, t, cap(t))
	u := base[:0:0]
	u = append(u, 9)
	fmt.Println(base[0], u)
	arr := [5]int{1, 2, 3, 4, 5}
	v := arr[2:4:4]
	v[0] = 30
	fmt.Println(arr, v, cap(v))
	w := v[:cap(v)]
	fmt.Println(w)
	keep = append(keep, s, t, u, v, w)
	defer func() { fmt.Println("recovered:", recover()) }()
	i, j, k := 1, 3, 2
	_ = base[i:j:k]
}
