package main

import "fmt"

func minOnly(n int) string {
	switch n {
	case -0x80000000:
		return "min32"
	case 4:
		return "four"
	}
	return "none"
}

func minBoxed(v any) string {
	switch v {
	case -0x80000000:
		return "min32"
	case -2147483648 + 1:
		return "min32+1"
	}
	return "none"
}

func sum(n int) string {
	switch n {
	case 0x7fffffff + 0:
		return "max32"
	case 0x100000000 - 0x100000000 + 9:
		return "nine"
	}
	return "none"
}

func main() {
	fmt.Println(minOnly(-0x80000000), minOnly(4), minOnly(0), minBoxed(-0x80000000), minBoxed(-2147483647), minBoxed(int64(-0x80000000)))
	fmt.Println(sum(0x7fffffff), sum(9), sum(1))
}
