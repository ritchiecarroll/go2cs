package main

import "fmt"

func main() {
	count := 0
	for i := int8(0); i >= 0; i++ {
		count++
	}
	fmt.Println(count)
	var u uint8
	steps := 0
	for {
		u += 37
		steps++
		if u == 0 {
			break
		}
	}
	fmt.Println(steps)
	var h uint32 = 2166136261
	for _, c := range []byte("hello") {
		h ^= uint32(c)
		h *= 16777619
	}
	fmt.Println(h)
	var x uint64 = 0xcbf29ce484222325
	for _, c := range []byte("hello") {
		x ^= uint64(c)
		x *= 1099511628211
	}
	fmt.Println(x)
	var s int16 = 1
	for k := 0; k < 20; k++ {
		s *= 3
	}
	fmt.Println(s)
}
