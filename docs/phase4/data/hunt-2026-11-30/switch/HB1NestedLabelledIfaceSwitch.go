package main

import "fmt"

func describe(xs []any) {
outer:
	for i, x := range xs {
		switch v := x.(type) {
		case int:
			switch {
			case v > 10:
				fmt.Println(i, "big int")
				break outer
			case v < 0:
				fmt.Println(i, "neg int")
				continue outer
			}
			fmt.Println(i, "int", v)
		case string:
			switch v {
			case "stop":
				fmt.Println(i, "stop")
				break outer
			case "skip":
				continue
			default:
				fmt.Println(i, "string", v)
			}
		case nil:
			fmt.Println(i, "nil")
		case error:
			fmt.Println(i, "error", v)
		default:
			switch x {
			case 1.5:
				fmt.Println(i, "one and half")
				fallthrough
			case true:
				fmt.Println(i, "true-or-fallthrough")
			default:
				fmt.Println(i, "other", v)
			}
		}
	}
	fmt.Println("done")
}

func main() {
	describe([]any{1, -2, "a", "skip", nil, fmt.Errorf("e"), 1.5, true, 'r', 11, "never"})
	describe([]any{"stop", 1})
}
