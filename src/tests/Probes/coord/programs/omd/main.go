package main

import "fmt"

type D8 uint8

func show(n int, v ...any) {
	fmt.Print(n)
	for _, x := range v {
		fmt.Printf(" %T:%v", x, x)
	}
	fmt.Println()
}

func main() {
	i := 1
	j := uint(2)
	show(1, (byte(200)+byte(50))<<i, (byte(200)+1)<<j, byte(200)<<i, (byte(200)-byte(1))>>i)
	y := int((byte(200) + byte(50)) << i)
	z := uint16((byte(200)+byte(50))<<j) + 1
	show(2, y, z)
	show(3, (byte(200)+byte(50))<<i > 255, (byte(200)+byte(50))<<i == 244)
	show(4, (int8(100)+int8(20))<<i, int((int8(100)+int8(20))<<i), (int8(100)*int8(1))<<i < 0)
	show(5, (D8(130)+D8(1))<<i, int((D8(130)+D8(1))<<i), (D8(130)|1)<<i)
	show(6, (uint16(60000)+uint16(5000))<<i, int((uint16(60000)+5000)<<j))
	show(7, (byte('a')|0x80)<<i, (^byte(1))<<i, (-int8(100))<<i, (byte(1)<<7)<<i, (byte(1)<<7|1)<<j)
}
