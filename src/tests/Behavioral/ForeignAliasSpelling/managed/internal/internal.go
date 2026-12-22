// Package internal has a name C# reserves, and internal/deep makes `internal` a namespace beside it.
package internal

type Converter interface{ Convert(s string) string }

type Manager struct {
	Conv  Converter
	Calls int
}

func (m *Manager) Apply(s string) string {
	m.Calls++
	return m.Conv.Convert(s)
}
