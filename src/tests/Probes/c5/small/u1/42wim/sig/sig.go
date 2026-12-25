package sig

type T struct{ N int }

func (t *T) Inc() int { t.N++; return t.N }
