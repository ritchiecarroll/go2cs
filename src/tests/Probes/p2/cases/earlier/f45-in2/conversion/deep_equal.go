package conversion

import "example.com/f45/forked/reflect"

type Equalities struct {
	reflect.Equalities
}

func New() Equalities {
	e := Equalities{reflect.Equalities{}}
	return e
}
