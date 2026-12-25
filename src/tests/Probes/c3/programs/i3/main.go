package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
)

func main() {
	mk := func() [][2]int { return [][2]int{{3, 1}, {1, 2}, {2, 3}} }
	s := mk()
	q, v := &s[0][1], s[0][:]
	sort.Slice(s, func(i, j int) bool { return s[i][0] < s[j][0] })
	*q = 70
	v[0] = 60
	fmt.Println("01", s)
	s = mk()
	q, v = &s[0][1], s[0][:]
	slices.SortFunc(s, func(a, b [2]int) int { return a[0] - b[0] })
	*q = 70
	v[0] = 60
	fmt.Println("02", s)
	s = mk()
	q, v = &s[0][1], s[0][:]
	slices.Reverse(s)
	*q = 70
	v[0] = 60
	fmt.Println("03", s)
	s = mk()
	q = &s[2][1]
	s = slices.Insert(s[:1], 1, [2]int{8, 8})
	*q = 70
	fmt.Println("04", s, s[:3])
	s = mk()
	q = &s[1][1]
	t := slices.Delete(s, 0, 1)
	*q = 70
	fmt.Println("05", s, t)
	s = mk()
	q = &s[1][1]
	copy(s, s[1:])
	*q = 70
	fmt.Println("06", s)
	s = mk()
	q = &s[1][1]
	clear(s)
	*q = 70
	fmt.Println("07", s)
	s = mk()
	q = &s[0][1]
	rand.Shuffle(1, func(i, j int) { s[i], s[j] = s[j], s[i] })
	s[0], s[1] = s[1], s[0]
	*q = 70
	fmt.Println("08", s)
	s = mk()
	q = &s[1][1]
	_ = append(s[:0], s[1:]...)
	*q = 70
	fmt.Println("09", s)
	s = mk()
	q = &s[1][1]
	s = append(s[:1], [2]int{5, 5})
	*q = 70
	fmt.Println("10", s)
	s = mk()
	q = &s[1][1]
	slices.SortStableFunc(s, func(a, b [2]int) int { return a[0] - b[0] })
	*q = 70
	fmt.Println("11", s)
	s = mk()
	q = &s[2][1]
	s = slices.DeleteFunc(s, func(a [2]int) bool { return a[0] == 3 })
	*q = 70
	fmt.Println("12", s, s[:3])
	s = append(slices.Compact([][2]int{{1, 1}, {1, 1}, {2, 2}}), [2]int{4, 4})
	fmt.Println("13", s)
	r := s[0][:]
	s[0] = [2]int{6, 6}
	fmt.Println("14", r)
	s = slices.Replace(s, 0, 1, [2]int{7, 7})
	fmt.Println("15", r, s)
}
