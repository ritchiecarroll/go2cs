// The only embed is another package's struct, whose own empty unexported method hides the embedded interface's.
package main

import (
	"fmt"

	"pp5/lib"
)

type overQuiet struct{ lib.Quiet }
type overQuietP struct{ *lib.Quiet }

func main() {
	d := lib.Door{N: "d"}
	q, p := overQuiet{lib.Quiet{Sealer: d}}, overQuietP{&lib.Quiet{Sealer: d}}
	fmt.Println(lib.Seal(q), lib.Seal(&q), lib.Seal(p), lib.Seal(&p))
}
