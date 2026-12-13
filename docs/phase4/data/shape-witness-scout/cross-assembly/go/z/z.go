// Package z declares the element type (k8s.io/api's role). It cannot see x.
package z

type Cfg struct{ Name *string }

func (c *Cfg) GetName() *string { return c.Name }
