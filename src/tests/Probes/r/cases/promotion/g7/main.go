package main

import (
	"fmt"

	"g7/lib"
	"g7/lib2"
)

type mine struct{}

func (mine) seal() string { return "main seal" }

type below struct{ mine }
type sealed interface{ seal() string }

type S struct {
	below
	lib2.V
}
type Three struct {
	below
	lib.Both
}

func try(v any) string {
	if s, ok := v.(sealed); ok {
		return s.seal()
	}
	return "no"
}

func main() {
	fmt.Println(lib.Direct())
	fmt.Println(lib.Try(lib.Both{}), lib2.Try(lib.Both{}), lib.Try(&lib.Both{}), lib2.Try(&lib.Both{}))
	fmt.Println(lib.Try(lib.NewBothP()), lib2.Try(lib.NewBothP()))
	fmt.Println(S{}.seal(), try(S{}), try(&S{}), lib2.Try(S{}), lib.Try(S{}))
	fmt.Println(Three{}.seal(), try(Three{}), lib.Try(Three{}), lib2.Try(Three{}))
}

func init() {
	fmt.Println(lib.Direct2())
	fmt.Println("W", lib.Try(lib.WithW{}), lib2.Try(lib.WithW{}), lib.Try(&lib.WithW{}), lib2.Try(&lib.WithW{}))
	fmt.Println("P", lib.Try(lib.WithP{}), lib2.Try(lib.WithP{}), lib.Try(&lib.WithP{}), lib2.Try(&lib.WithP{}))
	fmt.Println("G", lib.Try(lib.WithG{}), lib2.Try(lib.WithG{}), lib.Try(&lib.WithG{}), lib2.Try(&lib.WithG{}))
}
