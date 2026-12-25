package meta

type ObjectMeta struct {
	Name     string
	SelfLink string
}

func (m *ObjectMeta) GetName() string      { return m.Name }
func (m *ObjectMeta) GetSelfLink() string  { return m.SelfLink }
func (m *ObjectMeta) SetSelfLink(s string) { m.SelfLink = s }

type Object interface {
	GetName() string
	GetSelfLink() string
}
