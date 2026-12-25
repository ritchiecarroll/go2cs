package hub

type Own struct{ N int }

func (Own) seal() string { return "mid" }

type Sealer interface{ seal() string }

func Seal(s Sealer) string { return s.seal() }
