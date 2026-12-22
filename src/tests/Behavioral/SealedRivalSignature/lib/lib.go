// Package lib has interfaces with unexported methods, and types that have those methods.
package lib

import "fmt"

// Note is what a Noter's method takes.
type Note struct{ Text string }

// Doer asks for one parameter.
type Doer interface{ do(n int) string }

// Noter asks for a struct and a number.
type Noter interface{ do(note Note, n int) string }

// Pair asks for a method that has no rival beside do.
type Pair interface {
	do(n int) string
	undo() string
}

// Base is a Doer and a Pair.
type Base int

func (b Base) do(n int) string { return fmt.Sprint("lib do ", int(b)+n) }
func (b Base) undo() string    { return fmt.Sprint("lib undo ", int(b)) }

// Noted is a Noter.
type Noted struct{ Name string }

func (o *Noted) do(note Note, n int) string { return fmt.Sprint("lib note ", o.Name, note.Text, n) }

// Call calls the method of d.
func Call(d Doer) string { return d.do(1) }

// CallNoter calls the method of o.
func CallNoter(o Noter) string { return o.do(Note{"!"}, 2) }
