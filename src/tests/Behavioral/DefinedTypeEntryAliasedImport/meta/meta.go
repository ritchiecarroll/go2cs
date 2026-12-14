// Package meta declares the struct a defined type in package main is defined over, as k8s.io/apimachinery's meta/v1
// declares List for k8s.io/api/core/v1's `type List metav1.List`.
package meta

import "DefinedTypeEntryAliasedImport/inner"

type TypeMeta struct{ Kind string }

func (t TypeMeta) GetKind() string { return t.Kind }

func (t *TypeMeta) SetKind(kind string) { t.Kind = kind }

type ListMeta struct {
	ResourceVersion string
	bumps           int
}

func (m *ListMeta) GetResourceVersion() string { return m.ResourceVersion }

func (m *ListMeta) SetResourceVersion(version string) { m.ResourceVersion = version }

func (m ListMeta) Describe() string { return "rv=" + m.ResourceVersion }

// Bump takes the address of a receiver field.
func (m *ListMeta) Bump() int {
	p := &m.bumps
	*p++
	return *p
}

type List struct {
	TypeMeta
	ListMeta
	*inner.Counter
	Items []string
}
