package main

import (
	"fmt"
	"io"
)

type mover interface{ M(any) }

func main() {
	var v any = []interface{ io.Reader }{}
	_, ok1 := v.([]interface {
		Read(p []byte) (n int, err error)
	})
	_, ok2 := v.([]interface{ io.Reader })
	var x any = []interface{ mover }{}
	_, ok3 := x.([]interface{ M(any) })
	var a any = map[string]interface{ M(any) }{}
	_, ok4 := a.(map[string]interface{ mover })
	fmt.Println(ok1, ok2, ok3, ok4)
}
