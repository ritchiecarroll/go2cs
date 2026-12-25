package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type S23 struct{ K [2][3]int8 }
type U23 struct{ K [2][3]uint8 }
type S3 struct{ K [3]int8 }
type U3 struct{ K [3]uint8 }
type T3 struct{ K [3]int8 }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.Contains(s, "no address") {
				s = "refused by name"
			} else {
				s = "panic: " + s
			}
			fmt.Println(name, s)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	m := S23{K: [2][3]int8{{-1, 2, 3}, {-5, 6, 7}}}
	try("2-D signed as unsigned read", func() string { v := (*U23)(unsafe.Pointer(&m)); return fmt.Sprint(v.K[1][0], len(v.K[0][:])) })
	try("2-D signed as unsigned write", func() string { v := (*U23)(unsafe.Pointer(&m)); v.K[0][1] = 200; return fmt.Sprint(m.K[0][1]) })
	u := U23{K: [2][3]uint8{{255, 2, 3}, {251, 6, 7}}}
	try("2-D unsigned as signed read", func() string { v := (*S23)(unsafe.Pointer(&u)); return fmt.Sprint(v.K[1][0]) })
	s := S3{K: [3]int8{-1, 2, 3}}
	try("1-D signed as unsigned read", func() string { v := (*U3)(unsafe.Pointer(&s)); return fmt.Sprint(v.K[0], len(v.K[:])) })
	try("1-D same element control", func() string { v := (*T3)(unsafe.Pointer(&s)); v.K[1] = 9; return fmt.Sprint(v.K[0], s.K[1]) })
	a := [3]int8{-1, 2, 3}
	try("bare array signed as unsigned", func() string { v := (*[3]uint8)(unsafe.Pointer(&a)); return fmt.Sprint(v[0]) })
}
