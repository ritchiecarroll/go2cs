package lib

import "fmt"

func Show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

type Ptr[T any] interface{ *T }

func Via[P Ptr[T], T any](p P) string { return fmt.Sprintf("%T %+v", p, *p) }
