package hub

import "gye/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }
