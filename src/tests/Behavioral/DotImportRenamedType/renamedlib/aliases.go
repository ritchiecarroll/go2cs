package renamedlib

import "fmt"

// Type ALIASES of an exported package: they have no declaration of their own, only a `global using` of this package.

// Speaker stands for an interface of another package (gomega's `type OmegaMatcher = types.GomegaMatcher`).
type Speaker = fmt.Stringer

// Names, Transform and PlainRef stand for a slice, a func and a pointer type.
type Names = []string
type Transform = func(int) int
type PlainRef = *Plain

// PlainAlias stands for a struct of this package, MarkerAlias for a renamed one.
type PlainAlias = Plain
type MarkerAlias = Marker

type voice struct{ word string }

func (v voice) String() string {
	return v.word
}

// Voice boxes a Speaker.
func Voice(word string) any {
	return voice{word}
}
