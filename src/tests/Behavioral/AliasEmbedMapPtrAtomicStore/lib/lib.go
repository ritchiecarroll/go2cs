// Package lib declares descriptor interfaces the way protobuf's protoreflect does: an interface that
// embeds another, and an ALIAS of it (`type ExtensionDescriptor = FieldDescriptor`) that a struct in
// another package embeds, so the embedded field is named after the alias.
package lib

type Descriptor interface {
	Name() string
}

type FieldDescriptor interface {
	Descriptor
	Number() int
	IsExtension() bool
}

type ExtensionDescriptor = FieldDescriptor

type ExtensionTypeDescriptor interface {
	ExtensionDescriptor
	Kind() string
	Descriptor() ExtensionDescriptor
}

type Field struct {
	N    int
	Text string
}

func (f Field) Number() int       { return f.N }
func (f Field) Name() string      { return f.Text }
func (f Field) IsExtension() bool { return f.N > 0 }
