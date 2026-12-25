// A type switch guard named nil, true and len.
package main

import "fmt"

func main() {
	var x interface{} = 5
	switch nil := x.(type) {
	case int:
		fmt.Println("int", nil+1)
	}
	switch true := x.(type) {
	case string:
		fmt.Println("string", true)
	case int:
		fmt.Println("int", true*2)
	}
	switch len := x.(type) {
	case int, int64:
		fmt.Println("either", len)
	}
	var p *int
	fmt.Println(p == nil, true, len("ab"))
}
