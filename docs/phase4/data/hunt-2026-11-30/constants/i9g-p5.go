package main

import "fmt"

const (
	a1 = 0.1
	b2 = 0.2
	k7 = 0.7
)

const tf float64 = 0.1

func take(f float64) float64 { return f }

func main() {
	fmt.Println((0.1+0.2)*a1, (0.1+0.2)+a1, a1*(0.1+0.2), k7-(0.1+0.2), (0.1+0.2)-k7)
	fmt.Println((0.1+0.2)/a1, a1/(0.1+0.2), (1.0/3)*a1, a1+(1.0/3+1.0/3), (0.1+0.2)*(a1+b2))
	var y float64 = (0.1 + 0.2) * a1
	x := a1 * (0.1 + 0.2)
	fmt.Println(x, y, take((0.1+0.2)+a1), (0.1+0.2)*tf, tf*(0.1+0.2), tf+(a1+b2), (a1+b2)*tf)
	fmt.Println(float64(0.1+0.2)*a1, a1*float64(a1+b2), (0.1+0.2)*a1 == 0.03, 0.1+0.2+a1, a1+0.1+0.2)
}
