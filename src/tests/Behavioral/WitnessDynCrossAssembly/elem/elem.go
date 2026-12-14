// Package elem declares the element type (k8s.io/api's role). It cannot see decl.
package elem

type Cfg struct{ Name *string }

func (c *Cfg) GetName() *string { return c.Name }
