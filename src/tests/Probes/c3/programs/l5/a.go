package main

import "fmt"

func first(x any) {
	switch v := x.(type) {
	case []struct{ F1 int }:
		fmt.Println("field", v)
	case []struct{ F2 int }:
		fmt.Println("named slice", v)
	case []struct{ F3 int }:
		fmt.Println("method", v)
	case []struct{ F4 int }:
		fmt.Println("iface method", v)
	case []struct{ F5 int }:
		fmt.Println("func type", v)
	case []struct{ F6 int }:
		fmt.Println("generic struct", v)
	case struct{ In []struct{ F7 int } }:
		fmt.Println("nested field", v)
	case []struct{ F8 int }:
		fmt.Println("var of func", v)
	case []struct{ F9 int }:
		fmt.Println("chan map", v)
	case []struct{ G1 *struct{ Leaf int } }:
		fmt.Println("nested pointer", v[0].G1.Leaf)
	case []struct{ G2 int }:
		fmt.Println("embedded alias", v)
	case []interface{ M() int }:
		fmt.Println("interface", len(v))
	default:
		fmt.Println("none")
	}
}
