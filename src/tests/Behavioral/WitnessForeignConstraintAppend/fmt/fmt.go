// Package fmt shares its name with the standard library's: its package class sits in the same namespace as keys',
// where a using of that namespace would make the standard fmt's bare name ambiguous in package_info.cs.
package fmt

// Label brackets a name.
func Label(name string) string { return "[" + name + "]" }
