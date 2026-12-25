package main

import (
	"a1p/lib"
	"fmt"
)

func main() {
	_, ok := lib.Load().([]lib.Row)
	fmt.Println("alias", ok)
	_, ok = lib.Load2().([]lib.Row)
	fmt.Println("alias2", ok)
	_, ok = lib.Load2().([]struct{ N int })
	fmt.Println("literal", ok)
	_, ok = lib.Load3().(map[string]lib.Named)
	fmt.Println("named", ok)
}
