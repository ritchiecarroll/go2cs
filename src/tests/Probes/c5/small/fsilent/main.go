package main

import (
	"fmt"
	"time"
)

const rate = 0.29

func main() {
	x := 3
	fmt.Println(int(0.29*100), int64(rate*100), []uint8{0.57 * 100})
	fmt.Println(time.Duration(0.29 * 100))
	fmt.Println(x+0.29*100, x<<(0.29*100))
	fmt.Println(time.Duration(0.29*1e3), int(1.15*100), int(4.35*100), int(1.1*1.1*100))
}
