// Package usec imports c's v1, which has a Meta of its own, and converts b's Meta and c's.
package usec

import (
	"fmt"

	"go2cs/P3F1/c/v1"
)

type namer interface{ GetName() string }

func Run() string {
	j := &v1.Job{}
	j.Name = "n3"
	var embedded namer = &j.Meta
	var own namer = &j.Own
	var s fmt.Stringer = j
	return fmt.Sprint(embedded.GetName(), " ", own.GetName(), " ", s)
}
