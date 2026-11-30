// Package registry records names in registration order.
package registry

var names []string

// Register records name and reports success.
func Register(name string) bool {
	names = append(names, name)
	return true
}

// Names returns the registered names in order.
func Names() []string { return names }
