package main

import "fmt"
import "sort"

func main() {
	s := [][2]int{{3, 0}, {1, 0}, {2, 0}}
	p := &s[0]
	sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
	fmt.Println(*p, s)
}
