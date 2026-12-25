package lib

type Sealed interface {
	Kind() string
	seal()
}

type V struct{}

func (V) seal()      {}
func (V) Kind() string { return "V" }


func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }
