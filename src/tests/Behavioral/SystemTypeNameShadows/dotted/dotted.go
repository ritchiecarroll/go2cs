// Package dotted has the names in scope through a dot import.
package dotted

import (
	"fmt"

	. "go2cs/SystemTypeNameShadows/names"
)

// Each runs every func and recovers.
func Each(a Action, fs ...func()) (out []string) {
	defer func() {
		if r := recover(); r != nil {
			out = append(out, fmt.Sprint("each ", r))
		}
	}()
	for _, f := range fs {
		var g func() = f
		out = append(out, a.Run(g))
	}
	return out
}
