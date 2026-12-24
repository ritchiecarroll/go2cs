package wrap

import (
	"fmt"

	"TransitiveImportNameCollision/old/stats"
)

type tagger struct{ h stats.Handler }

func (t tagger) with(h stats.Handler) (stats.Handler, bool) { return h, t.h == nil }

// Sibling binds the name stats to old/stats.
func Sibling() {
	h, first := tagger{}.with(stats.Tagged("sibling"))
	fmt.Println("sibling:", h.Tag(), first)
}
