package api

type Object interface{ Kind() string }
type ListFunc[T Object] func() (T, error)

func Check[T Object](list ListFunc[T]) string { v, _ := list(); return v.Kind() }
