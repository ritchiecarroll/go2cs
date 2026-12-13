package compiler

// Context names a position in a document being compiled.
type Context struct {
	Name   string
	Parent *Context
}

// NewContext returns a context named name under parent.
func NewContext(name string, parent *Context) *Context {
	return &Context{Name: name, Parent: parent}
}

// Description returns the context's path from the root.
func (c *Context) Description() string {
	if c.Parent == nil {
		return c.Name
	}
	return c.Parent.Description() + "." + c.Name
}
