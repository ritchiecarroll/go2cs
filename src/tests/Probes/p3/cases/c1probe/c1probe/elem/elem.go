package elem

type Item struct{ N string }

func (i *Item) Name() string     { return "item:" + i.N }
func (i *Item) SetName(s string) { i.N = s }
