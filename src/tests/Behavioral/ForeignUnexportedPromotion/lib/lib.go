// Package lib seals its interfaces with unexported methods, as google.golang.org/grpc seals CallOption: another package
// implements one only by embedding a type of lib's that has the methods.
package lib

import (
	"errors"
	"fmt"
)

// callInfo is what a call collects from its options.
type callInfo struct{ log []string }

// CallOption is grpc's CallOption: both methods are unexported.
type CallOption interface {
	before(*callInfo) error
	after(c *callInfo, tag string)
}

// EmptyCallOption is grpc's EmptyCallOption, whose methods do nothing.
type EmptyCallOption struct{}

func (EmptyCallOption) before(*callInfo) error  { return nil }
func (EmptyCallOption) after(*callInfo, string) {}

// Quiet has no fields, and its methods are the pointer's.
type Quiet struct{}

func (*Quiet) before(c *callInfo) error      { c.log = append(c.log, "quiet"); return nil }
func (*Quiet) after(c *callInfo, tag string) { c.log = append(c.log, "still quiet"+tag) }

// NamedOption leaves its name in the call, and refuses the call when the name is empty.
type NamedOption struct{ Name string }

func (o NamedOption) before(c *callInfo) error {
	if o.Name == "" {
		return errors.New("lib: unnamed option")
	}

	c.log = append(c.log, "before "+o.Name)
	return nil
}

func (o NamedOption) after(c *callInfo, tag string) { c.log = append(c.log, "after "+o.Name+tag) }

// CountingOption counts the calls it sees through its pointer.
type CountingOption struct{ Calls int }

func (o *CountingOption) before(c *callInfo) error {
	o.Calls++
	c.log = append(c.log, fmt.Sprint("call ", o.Calls))
	return nil
}

func (o *CountingOption) after(c *callInfo, tag string) { o.Calls += 10 }

// Invoke runs a call and returns what its options left in it.
func Invoke(options ...CallOption) ([]string, error) {
	c := &callInfo{}

	for _, option := range options {
		if err := option.before(c); err != nil {
			return c.log, err
		}
	}

	for _, option := range options {
		option.after(c, "!")
	}

	return c.log, nil
}

// Preparer has one of CallOption's methods, whose parameter it names.
type Preparer interface{ before(info *callInfo) error }

// Prepare runs the first half of a call.
func Prepare(p Preparer) ([]string, error) {
	c := &callInfo{}
	err := p.before(c)

	return c.log, err
}

// InvokeAs is Invoke with its option's type a type argument.
func InvokeAs[T CallOption](option T) ([]string, error) { return Invoke(option) }

// Shape has results of its own kinds, a variadic parameter, and exported methods beside the unexported ones.
type Shape interface {
	Name() string
	sides() int
	split(at int) (left, right string)
	join(separator string, parts ...string) string
	string() string
}

// Square is a Shape.
type Square struct{ Label string }

func (s Square) Name() string { return s.Label }
func (s Square) sides() int   { return 4 }

func (s Square) split(at int) (left, right string) { return s.Label[:at], s.Label[at:] }

func (s Square) join(separator string, parts ...string) string {
	text := s.Label

	for _, part := range parts {
		text += separator + part
	}

	return text
}

func (s Square) string() string { return "square " + s.Label }

// Describe calls every method of shape.
func Describe(shape Shape) string {
	left, right := shape.split(1)

	return fmt.Sprint(shape.Name(), " ", shape.sides(), " ", left, "|", right, " ", shape.join("-", "x", "y"), " ", shape.join("+"), " ", shape.string())
}

// Sides and Labels are Shape in two halves, for a type that embeds one of each.
type Sides struct{ Count int }

func (s Sides) sides() int { return s.Count }

type Labels struct{ Label string }

func (l *Labels) label() string { l.Label += "'"; return l.Label }

// Sided is met by embedding both Sides and Labels.
type Sided interface {
	sides() int
	label() string
}

// Side calls both methods of s.
func Side(s Sided) string { return fmt.Sprint(s.sides(), s.label()) }

// Box is a generic type with an unexported method of each receiver kind.
type Box[T any] struct{ Value T }

func (b Box[T]) get() any        { return b.Value }
func (b *Box[T]) set(v any) bool { value, ok := v.(T); b.Value = value; return ok }

// Getter and Cell are met by Box.
type Getter interface{ get() any }

type Cell interface {
	Getter
	set(v any) bool
}

// Get reads g; Store writes v through c and reads it back.
func Get(g Getter) any { return g.get() }

func Store(c Cell, v any) string { return fmt.Sprint(c.set(v), " ", c.get()) }
