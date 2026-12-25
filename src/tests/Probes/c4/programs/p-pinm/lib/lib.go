package lib

type Sealed interface{ seal() string }
type V struct{ Name string }

func (v V) seal() string { return v.Name }

func Find(v any) bool { _, ok := v.(Sealed); return ok }
