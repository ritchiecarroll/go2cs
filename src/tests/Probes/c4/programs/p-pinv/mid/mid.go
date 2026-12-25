package mid

import "pinv/lib"

type Own struct{ N int }

func (Own) seal() string { return "mid" }

type OwnS struct{ lib.Sealed }

func (OwnS) seal() string { return "mid" }

type OwnF struct{ lib.Full }

func (OwnF) seal() string { return "mid" }

type OwnP struct{ N int }

func (*OwnP) seal() string { return "mid" }

type Sealer interface{ seal() string }

func Ask(v any) string { if s, ok := v.(Sealer); ok { return s.seal() }; return "no" }
