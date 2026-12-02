package lib

type S struct{ N int }

func (s *S) Inc() { s.N++ }

type Emb struct{ S }
type EI struct{ In Emb }
