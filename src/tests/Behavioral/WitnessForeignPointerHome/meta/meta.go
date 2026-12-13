package meta

type ObjectMeta struct {
	Name      string
	Namespace string
}

func (m *ObjectMeta) GetName() string      { return m.Name }
func (m *ObjectMeta) GetNamespace() string { return m.Namespace }

func (m *ObjectMeta) SetNamespace(ns string) { m.Namespace = ns }
