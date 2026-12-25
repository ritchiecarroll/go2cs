// Closures that capture locals named len and nil.
package main

import "fmt"

func main() {
	len := 10
	add := func(cap int) func() int {
		return func() int {
			len += cap
			return len
		}
	}
	a := add(1)
	a()
	nil := []int{1}
	app := func(new int) []int { nil = append(nil, new); return nil }
	app(2)
	fmt.Println(a(), len, app(3), cap(nil) >= 3)
}
