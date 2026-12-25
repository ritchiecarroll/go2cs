package base

import "fmt"

type B struct{ fmt.Stringer }

type C struct{ B }

type Text string

func (t Text) String() string { return string(t) }
