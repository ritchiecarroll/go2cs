package main

import "fmt"

func kind(v any) {
	switch r := v.(type) {
	case []struct{ F6 int }:
		fmt.Println("rows", len(r), r[0].F6)
	case []struct{ F7 int }:
		fmt.Println("rows7", len(r), r[0].F7)
	case map[string]struct{ F8 int }:
		fmt.Println("map8", len(r), r["a"].F8)
	case *struct{ F9 []struct{ Z int } }:
		fmt.Println("p9", r.F9[0].Z)
	case []interface{ Get() int }:
		fmt.Println("iface", r[0].Get())
	case []struct{ F10 int }:
		fmt.Println("rows10", r[0].F10)
	case []struct{ F11 int }:
		fmt.Println("rows11", r[0].F11)
	case []struct{ F12 int }:
		fmt.Println("rows12", r[0].F12)
	case []struct{ F13 struct{ Y int } }:
		fmt.Println("rows13", r[0].F13.Y)
	default:
		fmt.Printf("default %T\n", v)
	}
}

func kind2(v any) {
	switch r := v.(type) {
	case []interface{ Get2() int }:
		fmt.Println("I", r[0].Get2())
	case []struct{ G1 int }:
		fmt.Println("G1", r[0].G1)
	case []struct{ G2 int }:
		fmt.Println("G2", r[0].G2)
	case []struct{ G3 hidden }:
		fmt.Println("G3", r[0].G3.n)
	case []struct{ G4 int }:
		fmt.Println("G4", r[0].G4)
	case []struct{ G5 []interface{ Get2() int } }:
		fmt.Println("G5", r[0].G5[0].Get2())
	case map[int]interface{ Get3() int }:
		fmt.Println("I2", r[0].Get3())
	case []struct{ G6 int }:
		fmt.Println("G6", r[0].G6)
	case map[string]*struct{ G7 hidden }:
		fmt.Println("G7", r["a"].G7.n)
	case []struct{ G8 int }:
		fmt.Println("G8", r[0].G8)
	default:
		fmt.Printf("default %T\n", v)
	}
}
