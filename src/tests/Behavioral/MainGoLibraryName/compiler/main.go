// Package compiler keeps helpers in main.go; the file name does not make it a command.
package compiler

// Version is the compiler's version string.
const Version = "v0.1"

// Kind reports whether a context is a root.
func Kind(c *Context) string {
	if c.Parent == nil {
		return "root"
	}
	return "child"
}
