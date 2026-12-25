package main

import (
	"fmt"
	"time"
)

type I int

const rate = 0.29

func main() {
	fmt.Println(int(0.29*100), uint8(0.29*100), I(0.57*100), int64(1.1*1.1*100))
	fmt.Println(int(rate*100), int64(rate*1e2))
	var u uint8 = 0.29 * 100
	var s int16 = 0.58 * 100
	fmt.Println(u, s, []uint8{0.29 * 100, 0.57 * 100})
	fmt.Println(time.Duration(0.29*100), 0.29*100*time.Second)
	const c = 0.29 * 100
	fmt.Println(int(c), c*2)
	x := 3
	fmt.Println(x*c, x+0.29*100, x<<(0.29*100))
	var y uint8 = 3
	fmt.Println(y*(0.29*100), y+0.29*100)
}
