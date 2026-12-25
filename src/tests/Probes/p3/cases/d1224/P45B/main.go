// One generic function makes a pointer to an unnamed struct that holds an unnamed struct, and asserts it.
package main

import "fmt"

func one[T any](v T) bool {
	var a any = &struct{ In struct{ Y T } }{struct{ Y T }{v}}
	_, ok := a.(*struct{ In struct{ Y T } })
	return ok
}

func main() { fmt.Println(one(1), one("s")) }
