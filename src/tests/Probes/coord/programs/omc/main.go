package main

import "fmt"

type D8 uint8
type Dint int
type MyStr string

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
	x := (byte(200) + byte(50)) << i
	y := int((byte(200) + byte(50)) << i)
	z := uint16((byte(200)+byte(50))<<j) + 1
	show(2, x, y, z)
	show(3, (byte(200)+byte(50))<<i > 255, (byte(200)+byte(50))<<i == 244)
	show(4, (int8(100)+int8(20))<<i, int((int8(100)+int8(20))<<i), (int8(100)*int8(1))<<i < 0)
	show(5, (D8(130)+D8(1))<<i, int((D8(130)+D8(1))<<i), (D8(130)|1)<<i)
	show(6, (uint16(60000)+uint16(5000))<<i, int((uint16(60000)+5000)<<j))
	show(7, byte(200)+byte(50), int8(100)+int8(20), D8(130)+D8(1), uint16(60000)+uint16(5000), -int8(5), ^byte(1), D8(7)&^D8(2))
	show(8, Dint(3)+Dint(4), Dint(3)*100, -Dint(3), ^Dint(3), Dint(1)<<3, (Dint(9)^Dint(5))*100+Dint(1))
	show(9, Dint(9223372036854775807)-Dint(100), Dint(0o777777777777777777777)+((Dint(-9223372036854775807)^Dint(9223372036854775807))*100))
	show(10, int64(1)<<40+int64(1), uint32(1)<<31, uint32(4000000000)+uint32(1), float32(1)/float32(3), float32(1)+2)
	show(11, MyStr("a")+MyStr("b"), MyStr("a")+"c", rune('a')+rune(1), 'a'+rune(1), byte('a')+1)
	m := map[any]int{byte(200) + byte(50): 1, Dint(3) + Dint(4): 2, D8(130) + D8(1): 3, uint16(6) + uint16(1): 4, int8(1) + int8(1): 5}
	fmt.Println(m[byte(250)], m[Dint(7)], m[D8(131)], m[uint16(7)], m[int8(2)], len(m))
	var a any = byte(200) + byte(50)
	_, ok := a.(byte)
	var b any = Dint(9223372036854775807) - Dint(100)
	_, ok2 := b.(Dint)
	fmt.Println(ok, ok2)
	s := []any{byte(200) + byte(50), Dint(3) * 100, D8(130) + 1}
	show(12, s...)
	type T struct {
		A any
		B int
	}
	t := T{byte(200) + byte(50), int((byte(200) + byte(50)) << i)}
	show(13, t.A, t.B)
	const big Dint = 1 << 62
	show(14, big-1+big, big*1, big|1, -big-big)
}
