package main

import "fmt"

type D8 uint8

const a byte = 200
const s int8 = 100
const d D8 = 130
const w uint16 = 60000

func show(v ...any) {
	for _, x := range v {
		fmt.Printf(" %T:%v", x, x)
	}
	fmt.Println()
}

func main() {
	i := 1
	j := uint(2)
	show((a+50)<<i, (a+1)<<j, a<<i, (a-1)>>i)
	x := (a + 50) << i
	y := int((a + 50) << i)
	z := uint16((a+50)<<j) + 1
	show(x, y, z)
	show((a+50)<<i > 255, (a+50)<<i == 244, int((a+50)<<i)+1)
	show((s+20)<<i, (s-1)<<j, int((s+20)<<i), (s*1)<<i < 0)
	show((d+1)<<i, int((d+1)<<i), (d|1)<<i)
	show((w+5000)<<i, int((w+5000)<<j), uint32((w+1)<<i))
	b := []int{int((a + 50) << i), int(^a << i), int(-(s) << i)}
	fmt.Println(b)
	m := map[int]string{144: "ok", 400: "wrong"}
	fmt.Println(m[int((a)<<i)], m[int((a+0)<<i)])
	f := func(v int) int { return v }
	fmt.Println(f(int((a+50)<<i)), f(int((a&^8)<<i)))
	switch (a + 50) << i {
	case 244:
		fmt.Println("244")
	default:
		fmt.Println("other")
	}
	arr := make([]int, 256)
	arr[(a+50)<<i] = 7
	fmt.Println(arr[244])
	var u8 byte = 3
	show((a+u8)<<i, (a+50+u8)<<i, u8<<i+a+50, (u8|a)<<i)
}
