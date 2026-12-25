package main

import "fmt"

const Big = 1 << 70
const Neg = (-5 ^ 'z') << 60
const Odd = 1<<70 + 5

func main() {
	v, u := 3, uint8(200)
	fmt.Println(v<<(Big&7), u>>(Big&15))
	fmt.Println(v<<(Neg&7), u>>(Neg&15))
	fmt.Println(v<<(Odd&7), u>>(Odd&15), v<<(Odd%4))
	v <<= Odd & 3
	fmt.Println(v)
}
