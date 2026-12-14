package lib

// Common is the narrower interface a defined interface elsewhere converts to.
type Common interface {
	GetSelfLink() string
}

// ListInterface is the wider foreign interface another package defines a type over.
type ListInterface interface {
	GetSelfLink() string
	GetContinue() string
}

type ListMeta struct {
	SelfLink string
	Continue string
}

func (m *ListMeta) GetSelfLink() string { return m.SelfLink }
func (m *ListMeta) GetContinue() string { return m.Continue }

// Accessor hands back the foreign interface, as meta/v1's ListMetaAccessor does.
type Accessor interface {
	GetListMeta() ListInterface
}
