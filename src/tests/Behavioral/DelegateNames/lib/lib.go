// Package lib declares a func type with methods named like System.Delegate's members.
package lib

// Handler's methods share their names with members every C# delegate has.
type Handler func(string) string

// Invoke is not a call of the func value: it wraps it.
func (h Handler) Invoke(s string) string { return "lib[" + h(s) + "]" }

// Target has the name of a property.
func (h Handler) Target() string { return "lib target " + h("t") }

// Invoker is satisfied by Handler.
type Invoker interface{ Invoke(string) string }

// Action is a type named like the delegate a func() emits as.
type Action struct{ Name string }

// Middle promotes Handler's methods.
type Middle struct {
	Handler
	N int
}

// Boxed promotes them through a pointer.
type Boxed struct{ *Handler }
