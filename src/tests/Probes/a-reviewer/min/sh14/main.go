// Locals named recover and panic inside a function that panics.
package main

import "fmt"

func main() {
	var out []string
	func() {
		defer func() {
			recover := recover()
			out = append(out, fmt.Sprint("recovered ", recover))
		}()
		panic := "text"
		panic += "!"
		var m map[int]int
		m[1] = len(panic)
	}()
	func() {
		defer func() {
			if error := recover(); error != nil {
				out = append(out, fmt.Sprint("second ", error))
			}
		}()
		panic("real panic")
	}()
	fmt.Println(out)
}
