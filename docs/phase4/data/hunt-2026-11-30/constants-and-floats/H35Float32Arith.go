package main

import "fmt"

func main() {
	var a float32 = 0.1
	var b float32 = 0.2
	c := a + b
	fmt.Println(c, c == 0.3, float64(c))
	var sum float32
	for i := 0; i < 10; i++ {
		sum += 0.1
	}
	fmt.Println(sum, sum == 1)
	var x float32 = 16777216
	x++
	fmt.Println(x)
	d := 1.1
	e := float32(d)
	fmt.Println(e, float64(e) == d)
	var m float32 = 3.4e38
	fmt.Println(m*10, -m*10)
	f := float32(1) / 3
	fmt.Println(f*3, f*3 == 1)
	var y float64 = float64(f) * 3
	fmt.Println(y)
}
