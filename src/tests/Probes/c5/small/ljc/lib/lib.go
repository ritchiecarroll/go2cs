package lib

type Sealed interface {
	Kind() string
	sealed()
}

type V struct{ N int }

func (V) sealed()      {}
func (V) Kind() string { return "V" }


func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }
