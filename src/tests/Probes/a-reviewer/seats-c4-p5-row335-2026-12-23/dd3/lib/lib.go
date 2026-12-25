package lib

type hid interface{ Hid() string }

type H struct{ Tag string }

func (h H) Hid() string { return "hid " + h.Tag }

type X struct{ hid }

func NewX(tag string) X { return X{H{tag}} }

type E struct{ S string }

func (e E) Error() string { return "E " + e.S }

type B struct{ error }

func NewB(s string) B { return B{E{s}} }

type inner struct{ hid }

type Z struct{ inner }

func NewZ(tag string) Z { return Z{inner{H{tag}}} }

type two interface {
	Hid() string
	Second(n int) (int, error)
}

type T2 struct{}

func (T2) Hid() string               { return "two" }
func (T2) Second(n int) (int, error) { return n * 2, nil }

type Y struct{ two }

func NewY() Y { return Y{T2{}} }
