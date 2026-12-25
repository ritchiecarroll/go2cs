package main

import "fmt"

const tenth = 0.1
const third = 1.0 / 3

func main() {
	fmt.Println(tenth*3 == 0.3, tenth+0.2 == 0.3, tenth*3 > 0.3, 0.3 < tenth*3, third*3 == 1, tenth*3 != 0.3)
	if tenth*3 == 0.3 {
		fmt.Println("equal")
	}
	var b bool = tenth+0.7 >= 0.8
	fmt.Println(b)
}
