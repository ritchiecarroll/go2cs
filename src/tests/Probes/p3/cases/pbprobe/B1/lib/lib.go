package lib

import "fmt"

// PtrErr implements error on its pointer; ValErr on its value.
type PtrErr struct{ Msg string }

func (e *PtrErr) Error() string { return "ptr:" + e.Msg }

type ValErr struct{ Code int }

func (e ValErr) Error() string { return fmt.Sprint("val:", e.Code) }

// GenErr is generic.
type GenErr[T any] struct{ V T }

func (e *GenErr[T]) Error() string { return fmt.Sprint("gen:", e.V) }
