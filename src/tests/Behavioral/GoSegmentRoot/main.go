// GoSegmentRoot guards a package whose namespace carries a later `go` element (go.GoSegmentRoot.go, as
// github.com/json-iterator/go emits into go.github.com.json_iterator.go). A rooted spelling inside it must be
// global::-qualified: `go.math.big_package` bound its leading `go` to the nearer go.GoSegmentRoot.go (CS0234).
package main

import (
	"fmt"

	"GoSegmentRoot/go/codec"
)

func main() {
	for _, k := range []uint{0, 10, 1100} {
		s, fits := codec.Scale(3, k)
		if len(s) > 20 {
			s = s[:20] + "..."
		}

		fmt.Println(k, s, fits)
	}
}
