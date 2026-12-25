package main

import "fmt"

func which[T any](x any) string {
	switch v := x.(type) {
	case struct{ V T }:
		return fmt.Sprint("T ", v.V)
	}
	return "none"
}

func main() {
	fmt.Println(which[int](struct{ V int }{8}), which[string](struct{ V int }{8}))
}
