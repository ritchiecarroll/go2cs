// Locals named like the other builtin functions.
package main

import "fmt"

func main() {
	copy, delete, panic, recover, print, cap, close, min, max, clear, complex, real, imag := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13
	println := "println"
	copy += delete
	max *= min
	fmt.Println(copy+delete+panic+recover+print+cap+close+min+max+clear+complex+real+imag, println, copy, max)
}
