package main

import "fmt"

func grow[E any](s []E, n int) []E { return append(s, make([]E, n)...) }

//go:noinline
func bytesInBuffer(n int) {
	var s []byte
	for i := 0; i < n; i++ {
		s = append(s, byte(i+1))
	}
	all := s[:cap(s)]
	for i := range all {
		all[i] = 9
	}
	s = s[:2:2]
	s = append(s, 3)
	fmt.Println(len(s), cap(s))
	for _, b := range s[:cap(s)] {
		print(b, " ")
	}
	println()
}

//go:noinline
func arraysInBuffer(n int) {
	var s [][3]byte
	for i := 0; i < n; i++ {
		s = append(s, [3]byte{byte(i + 1)})
	}
	all := s[:cap(s)]
	for i := range all {
		all[i][1] = 9
	}
	s = s[:1:1]
	s = append(s, [3]byte{7})
	println(len(s), cap(s))
	for _, b := range s[:cap(s)] {
		print(b[0], b[1], b[2], " ")
	}
	println()
}

func main() {
	g := grow([][3]byte{{1}, {2}}, 1)
	fmt.Println("grow [3]byte 2+1", len(g), cap(g), g[:cap(g)])
	g2 := grow([][2]int{{1}, {2}}, 5)
	fmt.Println("grow [2]int 2+5", len(g2), cap(g2))
	g3 := append([][3]byte{{1}, {2}}, make([][3]byte, 1)...)
	fmt.Println("concrete", len(g3), cap(g3))
	g4 := grow(make([][3]byte, 0), 3)
	fmt.Println("empty, recorded", len(g4), cap(g4))
	bytesInBuffer(5)
	arraysInBuffer(5)
}
