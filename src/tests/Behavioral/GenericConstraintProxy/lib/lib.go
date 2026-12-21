// Package lib declares generic functions over method constraints for another package's types.
package lib

type Mover[T any] interface{ Move(T) T }

func Walk[T any, M Mover[T]](m M, v T) T { return m.Move(v) }

type Lener interface{ Len() int }

func Size[T Lener](v T) int { return v.Len() }

func Inner[T interface{ Len() int }](v T) int { return v.Len() }
