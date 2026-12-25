package lib_test

import (
	"fmt"
	"go/token"

	"example.test/hic/lib"
)

func ExampleLine() {
	fmt.Println(lib.Line(int(token.Pos(4))))
}
