package meta

type ObjectKind interface{ Kind() string }

type Object interface{ GetObjectKind() ObjectKind }

type TypeMeta struct{ K string }

// The receiver escapes (returned as an interface), as apimachinery's metav1.TypeMeta.GetObjectKind.
func (o *TypeMeta) GetObjectKind() ObjectKind { return o }

func (o *TypeMeta) Kind() string { return o.K }
