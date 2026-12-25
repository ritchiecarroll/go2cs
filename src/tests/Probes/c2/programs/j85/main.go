package main

import "fmt"

type name string

type rec struct {
	n int
	s name
}

const pre = "p"

func one() name                  { return "a" + "b" }
func two() (int, name)           { return 1, "a" + "b" }
func named() (n int, s name)     { n, s = 3, "c"+"d"; return n, "e" + "f" }
func three() (name, name, error) { return "a" + "b", pre + "c", nil }
func take(v ...name)             { fmt.Println(len(v), v) }
func arg(s name)                 { fmt.Println(s) }
func mixed(n int, v ...name)     { fmt.Println(n, v) }

func main() {
	fmt.Println(one())
	fmt.Println(two())
	fmt.Println(named())
	fmt.Println(three())
	var s, t name
	s = "a" + "b"
	s, t = "a"+"b", "c"
	fmt.Println(s, t)
	var u, v name = "x" + "y", "z"
	fmt.Println(u, v)
	take("a" + "b")
	take("x", "a"+"b")
	mixed(1, "q", "r"+"s", pre+"t")
	arg("m" + "n")
	func(p name, q int) { fmt.Println(p, q) }("a"+"b", 2)
	r := rec{1, "a" + "b"}
	r2 := rec{s: "c" + "d"}
	m := map[name]name{"k" + "1": "v" + "1"}
	m["k"+"2"] = "v" + "2"
	fmt.Println(r, r2, m, m["k"+"1"])
	c := make(chan name, 1)
	c <- "a" + "b"
	fmt.Println(<-c, s == "a"+"b", s+("c"+"d"))
	arr := [2]name{1: "a" + "b"}
	arr[0], r.s = "x"+"y", "w"+"z"
	fmt.Println(arr, r)
	switch s {
	case "a" + "b":
		fmt.Println("case")
	}
	var any1 any = name("a" + "b")
	fmt.Printf("%T\n", any1)
}
