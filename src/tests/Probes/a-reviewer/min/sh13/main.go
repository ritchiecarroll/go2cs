// Labels named len and new, and a local constant named iota.
package main

import "fmt"

func main() {
	i := 0
len:
	for {
		i++
		if i > 2 {
			break len
		}
		continue len
	}
	goto new
new:
	fmt.Println("labels", i, len("abc"), *new(int))
	const iota = "local const"
	const (
		a = iota
		b
	)
	fmt.Println(a, b)
}
