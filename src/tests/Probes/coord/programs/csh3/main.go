package main

import "fmt"

const Big = 1 << 70
const Neg = (-5 ^ 'z') << 60
const Odd = 1<<70 + 5
const n = Odd & 7

func main() {
	v, u := 3, uint8(200)
	fmt.Println(v<<n, u>>n)
	v <<= n
	fmt.Println(v)
}
