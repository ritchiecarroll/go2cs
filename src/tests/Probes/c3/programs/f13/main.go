package main

import "fmt"

func main() {
	rows := [][2]int{{1, 2}, {3, 4}}
	r1 := rows[1][:]
	rows = append(rows[:1], [2]int{5, 6})
	r1[0] = 9
	fmt.Println(rows, r1)
	clear(rows)
	r1[0] = 7
	fmt.Println(rows, r1)
}
