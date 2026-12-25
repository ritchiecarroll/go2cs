// Review probe: a helper type that embeds *testing.T, declared and never converted to testing.TB.
package main

import (
	"fmt"
	"testing"
)

type helperT struct {
	*testing.T
	name string
}

type helperB struct{ *testing.B }

type wrapTB struct{ testing.TB }

func isTB(value any) bool {
	_, ok := value.(testing.TB)
	return ok
}

func main() {
	fmt.Println(isTB(helperT{}), isTB(&helperT{}), isTB(helperB{}), isTB(wrapTB{}), isTB(3), helperT{name: "n"}.name)
}
