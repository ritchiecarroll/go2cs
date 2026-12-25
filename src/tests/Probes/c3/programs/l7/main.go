package main

import (
	"errors"
	"fmt"
)

func holder(x any) {
	switch v := x.(type) {
	case struct{ E interface{ Error() string } }:
		fmt.Println("iface", v.E)
	default:
		fmt.Println("none")
	}
}

func same() {
	var x any = struct{ E interface{ Error() string } }{errors.New("e")}
	if v, ok := x.(struct{ E interface{ Error() string } }); ok {
		fmt.Println(v.E.Error())
	}
}

func main() {
	same()
	holder(struct{ E interface{ Error() string } }{errors.New("e")})
}
