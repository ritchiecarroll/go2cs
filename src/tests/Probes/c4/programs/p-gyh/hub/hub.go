package hub

import "gyh/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }
