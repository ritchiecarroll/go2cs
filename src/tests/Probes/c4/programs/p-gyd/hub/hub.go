package hub

import "gyd/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }
