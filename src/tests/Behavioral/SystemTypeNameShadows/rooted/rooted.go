// Package rooted also hides the namespace the framework types live in.
package rooted

// System shares its name with the namespace.
type System struct{ Action Action }

// Action holds a func().
type Action struct{ Do func() }

// Delegate, Attribute, Type, Object, Array and String are more framework names, each used below.
type (
	Delegate  func(int) int
	Attribute map[string]func() int
	Type      []func(string)
	Object    struct{ *System }
	Array     [2]func() int
	String    string
)

// Reporter, Check and Done are aliases of func types, Done of one whose delegate has no type arguments. This package writes
// their delegates from the root, and an importer names them.
type (
	Reporter = func(int)
	Check    = func(string) (bool, error)
	Done     = func()
)

// Report calls the reporter.
func Report(r Reporter) { r(7) }

// Run runs the action and swallows a panic of it.
func (s *System) Run() (recovered any) {
	defer func() { recovered = recover() }()
	s.Action.Do()
	return nil
}

// Apply calls each func it is handed.
func Apply(d Delegate, attributes Attribute, t Type, a Array) (sum int) {
	for _, name := range []string{"a", "b"} {
		if f, ok := attributes[name]; ok {
			sum += f()
		}
	}
	for _, f := range t {
		f("applied")
	}
	return d(sum) + a[0]() + a[1]()
}

// ICloneable shares its name with the interface go2cs-gen gives a struct that has an array field.
type ICloneable struct{ Cells [3]int }

// With sets a cell of a copy.
func (c ICloneable) With(i, n int) ICloneable {
	c.Cells[i] = n
	return c
}
