package mid

type Own struct{ N int }

func (Own) seal() string { return "mid" }
func Use(o Own) string   { return o.seal() }
