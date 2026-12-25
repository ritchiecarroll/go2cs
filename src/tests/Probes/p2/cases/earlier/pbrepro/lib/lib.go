package lib

type Descriptor interface {
	FullName() string
	IsPlaceholder() bool
}

type FieldDescriptor interface {
	Descriptor
	Number() int
}

type ExtensionDescriptor = FieldDescriptor

type ExtensionTypeDescriptor interface {
	ExtensionDescriptor
	Type() int
	Descriptor() ExtensionDescriptor
}

type FD struct{ N int }

func (f FD) FullName() string    { return "fd" }
func (f FD) IsPlaceholder() bool { return false }
func (f FD) Number() int         { return f.N }
