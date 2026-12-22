// Package lib declares interfaces only it can implement, and types that do.
package lib

import "strings"

// Settings is what an option changes.
type Settings struct {
	Name  string
	Calls int
}

// option is unexported, so no package but this one can name it, and New takes any number of them.
type option interface{ apply(s *Settings) }

// OptionFunc is the option most packages have: a function.
type OptionFunc func(*Settings)

func (f OptionFunc) apply(s *Settings) { f(s) }

// WithName is one with a value of its own.
type WithName struct{ Name string }

func (w WithName) apply(s *Settings) { s.Name = w.Name }

// New applies each option.
func New(options ...option) Settings {
	settings := Settings{Name: "none"}

	for _, o := range options {
		o.apply(&settings)
		settings.Calls++
	}

	return settings
}

// Option is the exported form. This package implements it on WithName for every importer, and on no function type.
type Option interface{ apply(s *Settings) }

func NewExported(options ...Option) Settings {
	settings := Settings{Name: "none"}

	for _, o := range options {
		o.apply(&settings)
	}

	return settings
}

// describer is unexported too, and its method answers.
type describer interface {
	describe(indent int) (string, error)
}

// Describe calls the method of whatever it is given.
func Describe(d describer) string {
	text, err := d.describe(2)

	if err != nil {
		return "error: " + err.Error()
	}

	return text
}

// Describer is the exported form.
type Describer interface {
	describe(indent int) (string, error)
}

func DescribeExported(d Describer) string {
	text, _ := d.describe(1)
	return text
}

// Named has the method by value.
type Named struct{ Name string }

func (n Named) describe(indent int) (string, error) {
	return strings.Repeat(" ", indent) + "named " + n.Name, nil
}

// Counter has it by pointer, and changes.
type Counter struct{ Count int }

func (c *Counter) describe(indent int) (string, error) {
	c.Count += indent
	return "counter " + strings.Repeat("+", c.Count), nil
}

// Wrapped embeds Named, and Twice embeds Wrapped.
type Wrapped struct{ Named }
type Twice struct{ Wrapped }

// secret and hits are types no other package can name, and Holder and Hits are how one gets their methods.
type secret struct{ word string }

func (s secret) describe(int) (string, error) { return "secret " + s.word, nil }

type hits struct{ count int }

func (h *hits) describe(indent int) (string, error) {
	h.count += indent
	return strings.Repeat("h", h.count), nil
}

type Holder struct{ secret }
type Hits struct{ hits }
type SharedHits struct{ *hits }
type DeepHolder struct{ Holder }

// Renamed is Holder under another name, and keeps what Holder promotes.
type Renamed Holder

func NewHolder(word string) Holder   { return Holder{secret{word}} }
func NewSharedHits(n int) SharedHits { return SharedHits{&hits{n}} }
func NewHidden(n int) *hits          { return &hits{n} }

// Path is a slice with the method.
type Path []string

func (p Path) describe(int) (string, error) { return strings.Join(p, "/"), nil }

// Box is generic, and BoxHolder embeds it.
type Box[T any] struct{ Value T }

func (b Box[T]) describe(int) (string, error) { return "box", nil }

type BoxHolder[T any] struct{ Box[T] }

// Own converts Named to describer in this package, which gives the package an adapter of its own for the pair.
func Own(n Named) string { return Describe(n) }

// Asks reports whether a value of any type is a describer, and what it says.
func Asks(value any) string {
	if d, ok := value.(describer); ok {
		return "yes," + Describe(d)
	}

	return "no"
}
