package main

import "fmt"

func n8(s, t string) uint8 {
	var b uint8 = uint8(len(s+`\`)+1) | uint8(len("a\"b"+t))
	return b
}

func n8assign(s, t string) uint8 {
	var b uint8
	b = uint8(len(s+`\`)+250) + uint8(len("a\"b"+t))
	return b
}

func i8(s, t string) int8 {
	x := int8(len(s+`\`)+120) + int8(len("a\"b"+t))
	return x
}

func main() {
	fmt.Println(n8("xx", ""), n8assign("", "z"), i8("xxxx", ""))
}
