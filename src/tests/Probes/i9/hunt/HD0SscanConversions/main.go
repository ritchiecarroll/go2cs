package main

import "fmt"

func main() {
	var i int
	var f float64
	var s string
	var b bool
	var u8 uint8
	n, err := fmt.Sscan("42 3.5 word true 255", &i, &f, &s, &b, &u8)
	fmt.Println(n, err, i, f, s, b, u8)
	n, err = fmt.Sscan("256", &u8)
	fmt.Println(n, err, u8)
	var x, y int
	n, err = fmt.Sscanf("7-8", "%d-%d", &x, &y)
	fmt.Println(n, err, x, y)
	var h int
	n, err = fmt.Sscanf("ff", "%x", &h)
	fmt.Println(n, err, h)
	var q string
	n, err = fmt.Sscanf(`"a b"`, "%q", &q)
	fmt.Println(n, err, q)
	var r rune
	n, err = fmt.Sscanf("é", "%c", &r)
	fmt.Println(n, err, r)
	var e1, e2 int
	n, err = fmt.Sscan("1 x", &e1, &e2)
	fmt.Println(n, err, e1, e2)
	var fl float32
	n, err = fmt.Sscan("1e40", &fl)
	fmt.Println(n, err, fl)
}
