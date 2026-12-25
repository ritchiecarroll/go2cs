// Package v1 (b) declares the types the other v1 packages embed.
package v1

type Meta struct{ Name string }

func (m *Meta) GetName() string { return "b:" + m.Name }

type Label string

func (l Label) String() string { return "label " + string(l) }
