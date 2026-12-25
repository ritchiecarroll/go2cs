package lib

type Sink interface {
	Create(n int) int
}

func Use(s Sink) int { return s.Create(2) }
