// Package lib has types of another package for the table.
package lib

type Count int
type Names []string
type One struct{ N int }
type Hidden struct{ n int }
type Over One
type Wrap[T any] struct{ V T }
type Box[T any] []T
type ID [4]byte
type Fn func(int) int
type Err struct{ Code int }

func (e Err) Error() string { return "lib.Err" }

func NewHidden(n int) Hidden { return Hidden{n} }
