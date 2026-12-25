package lib

type Err struct{ S string }

func (e *Err) Error() string { return e.S }

func Text[E error](e E) string { return e.Error() }

type Box[E error] struct{ V E }

func (b Box[E]) Text() string { return b.V.Error() }

func Zero[E error](e E) (E, string) { var z E; return z, e.Error() }
