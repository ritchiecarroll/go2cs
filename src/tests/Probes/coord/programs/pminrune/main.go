package main

import "fmt"

const big = 1 << 40
const bigRune = 'z' << 32
const small = 'a'

func main() {
	fmt.Println(min(bigRune, 3), max(-bigRune, 3), min(small, 3), max(small, 3))
	fmt.Println(min(big, 3), max(-big, 3), min(1.5, 3), max(2, 1.5))
	x := int64(5)
	fmt.Println(min(big, x), max(x, bigRune), min(x, small))
	var u uint8 = min(big, 200)
	var f float32 = min(bigRune, 2.5)
	fmt.Println(u, f)
	fmt.Printf("%T %T %T\n", min(bigRune, 3), min(big, 3), min(big, 3.0))
	fmt.Println(bigRune>>32, big>>38, bigRune&0xff == 0, bigRune/(1<<32))
	r := rune(bigRune >> 32)
	fmt.Println(string(r), bigRune%1000, fmt.Sprint(min('b', 'a')))
}
