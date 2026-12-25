// Package lib declares aliases of unnamed interfaces.
package lib

import "fmt"

type Messager = interface{ Message() string }

type Coded = interface {
	Messager
	Code() int
}

type Anything = interface{}

type Note string

func (n Note) Message() string { return "note " + string(n) }

func Describe(v any) string {
	switch x := v.(type) {
	case Coded:
		return fmt.Sprint("coded ", x.Code())
	case Messager:
		return fmt.Sprintf("messager %T", x)
	}
	return "neither"
}
