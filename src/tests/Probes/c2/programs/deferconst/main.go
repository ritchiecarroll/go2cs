package main

import "fmt"

type level uint8

const base = 200

func show(tag string, v ...any) {
	fmt.Print(tag)
	for _, x := range v {
		fmt.Printf(" %T=%v", x, x)
	}
	fmt.Println()
}

func bytes(v ...byte)    { fmt.Println("bytes", v) }
func lv(l level, i int8) { fmt.Println("lv", l, i) }

func run() {
	defer show("a", 1+2, "x"+"y", 1<<3, 'a'+1, 1.5*2)
	defer bytes(1, base+5, 2)
	defer lv(base+1, -(5 + 1))
	var b byte = 250
	defer bytes(b+10, b)
	defer func(u uint16, s string) { fmt.Println(u, s) }(base*300, "p"+"q")
}

func main() { run() }
