package lib

type Set[T any] struct{ Vals []T }

func Any() any                                 { return Set[interface{}]{Vals: []interface{}{1}} }
func Empty() any                               { return Set[struct{}]{} }
func Point() any                               { return Set[struct{ X, Y int }]{} }
func Lener() any                               { return Set[interface{ Len() int }]{} }
func Func() any                                { return Set[func(interface{}) error]{} }
func Has[T any](v any) bool                    { _, ok := v.(Set[T]); return ok }
