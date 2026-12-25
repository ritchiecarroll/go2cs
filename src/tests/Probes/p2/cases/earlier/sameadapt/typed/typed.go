package typed

type SinkImpl struct{ Base int }

func (e *SinkImpl) Create(n int) int { return e.Base + n }
