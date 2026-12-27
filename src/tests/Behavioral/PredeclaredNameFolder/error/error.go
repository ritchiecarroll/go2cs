package error

import (
	"fmt"

	"PredeclaredNameFolder/error/code"
)

type E struct{ C code.Code }

func (e *E) Error() string { return fmt.Sprint("code ", int(e.C)) }

func New(c code.Code) error { return &E{c} }
