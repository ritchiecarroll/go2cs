package api

// Sink is the interface impl's *SinkImpl satisfies.
type Sink interface {
	Create(n int) int
	Update(n int) int
	Self() any
}

func Use(s Sink) (int, int, bool) { return s.Create(2), s.Update(3), s.Self() != nil }
