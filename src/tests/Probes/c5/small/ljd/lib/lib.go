package lib

type Sealed interface {
	Kind() string
	seal() string
}

type V struct{}

func (V) seal() string { return "" }
func (V) Kind() string { return "V" }


func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }
