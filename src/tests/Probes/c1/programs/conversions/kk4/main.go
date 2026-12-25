package main

import (
	"fmt"
	"time"
)

type M float64
type N int64
type U uint8
type S string

func main() {
	a, b := 2.75, 1.5
	fmt.Println("1", int64(float64(a*b)), int(float64(a+b)), int64((a * b)), int64(a*b))
	m, k := M(a), M(b)
	fmt.Println("2", int64(M(m*k)), N(M(m+k)), float64(M(m*k)), int(M(m-k)))
	n, o := N(300), N(7)
	fmt.Println("3", uint8(N(n+o)), U(N(n+o)), int32(N(n*o)), float64(N(n/o)), M(N(n-o)))
	i, j := 300, 7
	fmt.Println("4", uint8(int(i+j)), U(int(i*j)), N(int(i-j)), uint8(int(i|j)), uint8(int(i>>1)), int64(int(-i+j)))
	d := 90 * time.Second
	fmt.Println("5", int64(time.Duration(d+time.Second)), time.Duration(time.Duration(d*2)), float64(time.Duration(d/7)))
	s, t := S("ab"), S("cd")
	fmt.Println("6", string(S(s+t)), []byte(S(s+t)), len(string(S(s+t))), S(string(s)+string(t)))
	var u8 uint8 = 200
	fmt.Println("7", uint16(uint8(u8+100)), int(uint8(u8*2)), uint32(uint8(u8<<1)), int8(uint8(u8+u8)))
	fmt.Println("8", int64(float64(a*b))*2, -int64(float64(a*b)), int64(float64(float64(a*b)+1)))
	c := int64(float64(a*b) + 0.5)
	r := byte(rune('0' + rune(i%10)))
	fmt.Println("9", c, r, string(rune(65+i%3)), int(rune('a'+rune(j))))
	p := &a
	fmt.Println("10", int64(float64(*p*2)), int64(float64(*p)*2), uint32(uint64(uint64(i)*uint64(j))))
	fmt.Println("11", bool(bool(i > j && j > 0)), int((int(i+j)))*2, uint8((int)(i+j)))
}
