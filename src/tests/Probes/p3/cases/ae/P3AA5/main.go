package main

import "fmt"

const yes = true

type Flag bool

func main() {
	x := 3
	var fl []Flag
	fl = append(fl, x > 2)
	fl = append(fl, true)
	fl = append(fl, !(x > 5))
	fl = append(fl, x > 1 && x < 4)
	fl = append(fl, yes, !yes, yes && x > 9)
	fl = append(fl, Flag(x == 3), x != 3)
	fmt.Println(fl)
	var bl []bool
	bl = append(bl, x > 2)
	bl = append(bl, true, yes, !yes || x > 2)
	fmt.Println(bl)
	fmt.Printf("%T %T\n", fl, bl)
}
