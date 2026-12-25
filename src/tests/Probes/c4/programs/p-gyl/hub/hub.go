package hub

import "gyl/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "mid" }

type Sealer interface{ seal() string }

func Seal(s Sealer) string { return s.seal() }
