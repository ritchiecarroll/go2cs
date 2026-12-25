package base

import "errors"

type B struct{ error }

func Make() B { return B{errors.New("x")} }
