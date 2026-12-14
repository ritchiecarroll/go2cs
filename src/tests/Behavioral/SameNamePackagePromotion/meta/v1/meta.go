// Package v1 plays apimachinery's meta/v1 role: the embedded metadata types whose methods every API type promotes.
// It shares its NAME with ../../rbac/v1, a different package, which is the whole point of the row.
package v1

// TypeMeta is embedded by value; its methods mix value and pointer receivers.
type TypeMeta struct {
	Kind       string
	APIVersion string
}

func (t TypeMeta) GroupVersionKind() string { return t.APIVersion + "/" + t.Kind }
func (t *TypeMeta) SetKind(kind string)     { t.Kind = kind }

// ObjectMeta carries pointer-receiver getters and setters, as apimachinery's does.
type ObjectMeta struct {
	Name     string
	SelfLink string
	Labels   map[string]string
}

func (m *ObjectMeta) GetName() string               { return m.Name }
func (m *ObjectMeta) SetName(name string)           { m.Name = name }
func (m *ObjectMeta) GetSelfLink() string           { return m.SelfLink }
func (m *ObjectMeta) SetSelfLink(link string)       { m.SelfLink = link }
func (m *ObjectMeta) GetLabels() map[string]string  { return m.Labels }
func (m *ObjectMeta) SetLabels(l map[string]string) { m.Labels = l }

// ListMeta is the second metadata embed of a List type.
type ListMeta struct {
	ResourceVersion string
}

func (m *ListMeta) GetResourceVersion() string  { return m.ResourceVersion }
func (m *ListMeta) SetResourceVersion(v string) { m.ResourceVersion = v }

// Object is satisfied through promotion alone.
type Object interface {
	GetName() string
	GetSelfLink() string
	SetSelfLink(link string)
}
