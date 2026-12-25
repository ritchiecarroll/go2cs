package meta

type ListMeta struct{ ResourceVersion string }

func (m *ListMeta) GetResourceVersion() string  { return m.ResourceVersion }
func (m *ListMeta) SetResourceVersion(v string) { m.ResourceVersion = v }
func (m ListMeta) Describe() string             { return "rv=" + m.ResourceVersion }

type List struct {
	ListMeta
	Items []string
}
