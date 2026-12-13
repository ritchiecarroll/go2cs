package meta

// ObjectKind and Object mirror apimachinery's schema.ObjectKind and runtime.Object.
type ObjectKind interface{ Kind() string }

type Object interface{ GetObjectKind() ObjectKind }

// KindedObject needs one box-receiver method and one ref-receiver method from the same embed.
type KindedObject interface {
	GetObjectKind() ObjectKind
	Kind() string
}

// Describer is met through a VALUE-receiver method of an embed: the control.
type Describer interface{ Describe() string }

type TypeMeta struct{ K string }

// GetObjectKind returns its receiver, so the receiver escapes and converts as a heap box, as
// metav1.TypeMeta.GetObjectKind does.
func (o *TypeMeta) GetObjectKind() ObjectKind { return o }

func (o *TypeMeta) Kind() string { return o.K }

type Label struct{ Text string }

func (l Label) Describe() string { return "label:" + l.Text }

// Mer is met by Pair's M. X and E BOTH declare M, each with a receiver that escapes (a heap box).
type Mer interface{ M() string }

var Last any

type X struct{ V string }

func (x *X) M() string { Last = x; return "x:" + x.V }

type E struct{ V string }

func (e *E) M() string { Last = e; return "e:" + e.V }
