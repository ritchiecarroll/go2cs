package main

import (
	"errors"
	"fmt"
	"io"
)

type myErr struct{ code int }

func (e *myErr) Error() string { return fmt.Sprint("code ", e.code) }

func classify(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int, int64:
		return fmt.Sprintf("int-ish %v", x)
	case string:
		x += "!"
		return x
	case error:
		var me *myErr
		if errors.As(x, &me) {
			return fmt.Sprint("myErr ", me.code)
		}
		return "error " + x.Error()
	case fmt.Stringer:
		return "stringer"
	case func() int:
		return fmt.Sprint("func ", x())
	default:
		return fmt.Sprintf("other %T", x)
	}
}

func main() {
	var nilErr *myErr
	var e error = nilErr
	fmt.Println(classify(nil))
	fmt.Println(classify(3))
	fmt.Println(classify(int64(4)))
	fmt.Println(classify("s"))
	fmt.Println(classify(&myErr{7}))
	fmt.Println(classify(fmt.Errorf("w: %w", &myErr{8})))
	fmt.Println(classify(io.EOF))
	fmt.Println(classify(func() int { return 9 }))
	fmt.Println(classify(3.5))
	fmt.Println(e == nil, classify(e))
	switch {
	case false:
		fmt.Println("no")
	default:
		fmt.Println("default first")
		fallthrough
	case true:
		fmt.Println("fell into true")
	}
}
