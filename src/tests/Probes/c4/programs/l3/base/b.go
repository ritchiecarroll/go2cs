package base

import "fmt"

type B struct{ fmt.Stringer }
type C struct{ B }
type D struct {
	fmt.Stringer
	N int
}
