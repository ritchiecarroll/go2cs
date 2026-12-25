package lib

type Namer interface{ Name() string }
type Inner struct{ S string }

func (i Inner) Name() string { return i.S }

type Via[T any] struct { Inner; V T }
