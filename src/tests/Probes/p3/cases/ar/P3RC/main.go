package main

import "fmt"

type readings []float64

func main() {
	fmt.Println(1, append(readings{}, (1+2)/2))
	fmt.Println(2, append(readings{}, 7/(1+1)))
	fmt.Println(3, append(readings{}, (5-1)%3))
	fmt.Println(4, append(readings{}, 1<<(1+1)))
	fmt.Println(5, append(readings{}, (2*3)/4))
	fmt.Println(6, append(readings{}, (1+2)/2+0.5))
	fmt.Println(7, append(readings{}, (7-2)/2*2))
	fmt.Println(8, append(readings{}, ('a'+1)/2))
	fmt.Println(9, append(readings{}, (1+2)>>1))
	fmt.Println(10, append(readings{}, (9-2)&^(1+1)))

	var f1 float64 = (1 + 2) / 2
	var f2 float64 = 7 / (1 + 1)
	var f3 float64 = (2 * 3) / 4
	var f4 float64 = (1 << 40) / 3
	fmt.Println(11, f1, f2, f3, f4)
	fmt.Println(12, append([]float64{}, (1+2)/2, 7/(1+1), (2*3)/4))

	var r readings
	r = append(r, (1+2)/2)
	r = append(r, 7/(1+1), (2*3)/4)
	fmt.Println(13, r)
}
