// P3 probe M: a skippable hop followed by an unexported pointer embed.
package main

import (
	"fmt"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type mixHolder struct{ *lib.Mix2 }

func main() {
	m := mixHolder{lib.NewMix2()}
	m.Inc()
	f := m.N
	m.Inc()
	fmt.Println(f(), m.N())
}
