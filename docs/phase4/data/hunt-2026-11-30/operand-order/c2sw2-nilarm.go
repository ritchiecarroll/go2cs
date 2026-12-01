package main

import "fmt"

func mk() any { fmt.Println("mk"); return nil }

func main() {
	var x any
	switch v := x.(type) {
	case nil:
		fmt.Println("plain nil arm", v)
	case error:
		fmt.Println("error arm", v)
	default:
		fmt.Println("default arm", v)
	}

	switch v := mk().(type) {
	case nil:
		fmt.Println("call nil arm", v == nil)
	case int, string:
		fmt.Println("two types", v)
	default:
		fmt.Println("default arm", v)
	}
}
