package main

import "fmt"

func main() {
	var ifc any = 4
	var fns []func() int
	switch i := ifc.(type) {
	case int:
		p := &i
		for y := range 3 {
			fns = append(fns, func() int {
				y++
				return y
			})
		}
		*p += len(fns)
		fmt.Println(i, fns[0](), fns[2]())
	}
}
