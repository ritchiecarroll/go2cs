package main

import "fmt"
import "reflect"

func main() {
	f := func([2]int) (r [3]int) { return }
	fmt.Printf("%T\n", f)
	fmt.Println(reflect.TypeOf(f))
}
