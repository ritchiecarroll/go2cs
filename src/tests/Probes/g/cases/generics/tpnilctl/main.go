package main

import "fmt"

type P struct{ x int }

func show[E any](e E) string { return fmt.Sprintf("%T", e) } // POSITIVE: E into ...any

func notNil[T ~int | ~string](t T) any { return t } // NEGATIVE: no nil in the type set

func asErr[E error](e E) error { return e } // POSITIVE non-empty

func main() {
	var p *P
	fmt.Println(show(p), notNil(1), asErr[error](nil))
}

type compError interface {
	comparable
	error
}

func nameOf[E compError](want E) string { return fmt.Sprintf("%T", want) } // POSITIVE: comparable + error
