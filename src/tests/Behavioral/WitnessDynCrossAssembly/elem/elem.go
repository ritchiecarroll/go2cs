// Package elem declares the element type (k8s.io/api's role). It cannot see decl.
package elem

type Cfg struct{ Name *string }

func (c *Cfg) GetName() *string { return c.Name }

// Val meets a constraint by value.
type Val struct{ N string }

func (v Val) Label() string { return "v:" + v.N }
