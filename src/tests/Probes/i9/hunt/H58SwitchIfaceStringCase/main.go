package main

import "fmt"

func classify(x any) string {
	switch x {
	case "a":
		return "string a"
	case "":
		return "empty string"
	}
	return fmt.Sprintf("other %T %v", x, x)
}

func main() {
	for _, v := range []any{"a", "", "b", 1, []byte("a")} {
		fmt.Println(classify(v))
	}
}
