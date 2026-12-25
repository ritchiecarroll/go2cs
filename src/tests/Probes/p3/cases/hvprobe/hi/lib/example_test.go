package lib_test

import (
	"fmt"
	"go/token"

	"example.test/hi/lib"
)

func ExampleLine() {
	fmt.Println(lib.Line(int(token.Pos(4))))
}
