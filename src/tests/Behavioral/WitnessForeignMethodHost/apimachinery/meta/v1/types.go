// Package v1 has client-go's metav1 shape: a struct whose name and namespace accessors are pointer-receiver methods,
// in a package whose import path puts it in a different C# namespace from its consumer.
package v1

type ObjectMeta struct {
	Name      string
	Namespace string
}

func (m *ObjectMeta) GetName() string      { return m.Name }
func (m *ObjectMeta) GetNamespace() string { return m.Namespace }
