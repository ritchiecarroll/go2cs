package main

import "fmt"

type Size int
type D uint8

const big Size = 1 << 40
const next = big + 1
const sum uint8 = 200 + 50
const k uint8 = 200

func main() {
	n := 1
	fmt.Println(sum<<n, uint8(200)<<n, (k+50)<<n, (D(200)+D(50))<<n)
	v := (uint8(200) + uint8(50)) << n
	s := struct{ B uint8 }{(uint8(200) + uint8(50)) << n}
	var w Size = big | 1
	fmt.Println(v, s.B)
	fmt.Printf("%T %T %T %v\n", any(next), any(w), any(big), map[any]int{next: 3}[next])
}
