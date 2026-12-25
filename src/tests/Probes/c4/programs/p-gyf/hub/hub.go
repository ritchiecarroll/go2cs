package hub

import "gyf/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }
