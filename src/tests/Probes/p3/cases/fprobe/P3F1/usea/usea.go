// Package usea imports a's v1 and converts a type of b's v1, which it does not import, and one of a's.
package usea

import (
	"fmt"

	"go2cs/P3F1/a/v1"
)

type namer interface{ GetName() string }

func Run() string {
	p := &v1.Pod{Kind: "pod", Label: "x"}
	p.Name = "n1"
	var n namer = &p.Meta
	var s fmt.Stringer = p
	var ls fmt.Stringer = p.Label
	return fmt.Sprint(n.GetName(), " ", s, " ", ls)
}
