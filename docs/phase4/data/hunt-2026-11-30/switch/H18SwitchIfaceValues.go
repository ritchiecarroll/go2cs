package main

import "fmt"

type MyInt int

func classify(x any) string {
	switch x {
	case 1:
		return "int 1"
	case int64(1):
		return "int64 1"
	case MyInt(1):
		return "MyInt 1"
	case "1":
		return "string 1"
	case nil:
		return "nil"
	case 1.0:
		return "float 1"
	}
	return fmt.Sprintf("other %T", x)
}

func main() {
	for _, v := range []any{1, int64(1), MyInt(1), "1", nil, 1.0, float32(1), uint(1)} {
		fmt.Println(classify(v))
	}
}
