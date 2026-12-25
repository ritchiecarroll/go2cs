// Parameters named like builtins.
package main

import "fmt"

func params(len int, cap string, nil bool, true int, string float64, int string, error int, any []int, iota int, new int, make int, append int) string {
	len += new
	nil = !nil
	any[0] = make
	return fmt.Sprint(len, cap, nil, true, string, int, error, any, iota, new, make, append)
}

func more(copy, delete, panic, recover, print, close, min, max, clear, complex, real, imag, false int) int {
	return copy + delete + panic + recover + print + close + min + max + clear + complex + real + imag + false
}

func main() {
	fmt.Println(params(1, "c", true, 2, 2.5, "i", 3, []int{4}, 5, 6, 7, 8))
	fmt.Println(more(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13))
}
