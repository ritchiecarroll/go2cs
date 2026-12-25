// Package useb imports a's v1 and converts only types of b's v1, which it does not import.
package useb

import (
	"fmt"

	"go2cs/P3F1/a/v1"
)

type namer interface{ GetName() string }

func Run() string {
	p := v1.Pod{Label: "y"}
	p.Name = "n2"
	var n namer = &p.Meta
	_, ok := any(p.Label).(fmt.Stringer)
	return fmt.Sprint(n.GetName(), " ", ok, " ", any(p.Label))
}
