// The printed order of map keys of several dynamic types. Go leaves it unspecified between types, so this program is
// compared between two converters, not with go run: keys of one type must stand together, and the order must not change.
package main

import "fmt"

type Apple int
type Mango int
type Zebra string
type Pt struct{ x, y int }
type T struct{ n int }
type UserAA int
type UserAB int
type UserAC int

func main() {

	for round := 0; round < 3; round++ {
		m := map[any]int{1: 1, 2: 2, "b": 3, "a": 4, 1.5: 5, true: 6, Apple(2): 7, Apple(1): 8, Mango(1): 9, Mango(0): 10, Zebra("z"): 11, Pt{1, 2}: 12, Pt{0, 1}: 13, [2]int{1, 2}: 14, int8(3): 15, uint(4): 16}
		fmt.Println(m)
		same := map[any]string{UserAA(1): "aa1", UserAB(1): "ab1", UserAC(1): "ac1", UserAA(0): "aa0", UserAB(0): "ab0", UserAC(0): "ac0"}
		s := fmt.Sprint(same)
		fmt.Println(len(s), s)
		fmt.Printf("%v\n", map[fmt.Stringer]int{})
		fmt.Println(map[any]bool{Apple(3): true, Mango(3): false, 3: true, "3": false})
	}
}
