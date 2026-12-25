package main

import "fmt"

func c(x any) string {
	switch x {
	case 1 << 40:
		return "big int"
	case 2:
		return "int 2"
	case -1:
		return "int -1"
	case 0:
		return "int 0"
	}
	return fmt.Sprintf("other %T %v", x, x)
}

func main() {
	for _, v := range []any{1 << 40, 2, -1, 0, 2.0, int32(2), uint(0)} {
		fmt.Println(c(v))
	}
	var y any = 2
	switch {
	case y == 2:
		fmt.Println("tagless ok")
	}
}
