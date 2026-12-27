package lib

type Namer interface{ Name() string }
type Over struct{ Namer }
type OverA = Over

func (o OverA) Name() string { return "lib.OverA" }
func (o *OverA) Who() string { return "lib.*OverA" }

type Out struct{ OverA }
type OutP struct{ *OverA }
