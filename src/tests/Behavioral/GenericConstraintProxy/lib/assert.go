package lib

// LenOf asks an interface value for its type argument.
func LenOf[T Lener](v any) int {
	if found, ok := v.(T); ok {
		return found.Len()
	}
	return -1
}
