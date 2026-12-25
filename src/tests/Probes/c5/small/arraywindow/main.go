package main

import "fmt"
import "unsafe"

func main() {
	s := []int{1, 2, 3, 4}
	w := (*[2]int)(s[1:])
	*(*int)(unsafe.Pointer(w)) = 99
	fmt.Println(s, w[0])
}
