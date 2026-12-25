package lib

type C struct{ N int }

func (c *C) Inc() { c.N++ }

type Emb struct{ S C }

type EI struct{ In Emb }
