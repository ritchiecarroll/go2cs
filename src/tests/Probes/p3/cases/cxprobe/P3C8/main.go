package main

import "fmt"

type D int16

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func main() {
	var i32 int32 = 0x4000000000000000 >> 40
	var s8 int8 = 0x4000000000000000 >> 60
	var b8 uint8 = 0x4000000000000000 >> 60
	var f float64 = 0x4000000000000000 >> 62
	var d D = 0x4000000000000000 >> 50
	fmt.Println("p1", i32, s8, b8, f, d)
	var j32 int32 = -0x4000000000000000 >> 40
	var t8 int8 = -0x4000000000000000 >> 60
	var c8 uint8 = -(-0x4000000000000000 >> 60)
	var g float64 = -0x4000000000000000 >> 62
	var e D = -0x4000000000000000 >> 50
	fmt.Println("p2", j32, t8, c8, g, e)
	n := 3
	show("p3", n+0x4000000000000000>>62)
	show("p4", n+-0x4000000000000000>>62)
	show("p5", 0x4000000000000000>>62)
	show("p6", -0x4000000000000000>>62)
	fmt.Println("p7", n<<(0x4000000000000000>>62), n<<-(-0x4000000000000000>>62))
	arr := [0x4000000000000000 >> 61]int{}
	fmt.Println("p8", len(arr), 0x4000000000000000&0xff, -0x4000000000000000&0xff, 0x4000000000000000%3)
}
