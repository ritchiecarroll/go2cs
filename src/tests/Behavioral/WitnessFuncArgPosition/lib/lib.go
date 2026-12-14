package lib

// Object is a method-set constraint, as client-go's runtime.Object is.
type Object interface{ Kind() string }

// ListFunc is a generic func type whose result is the witnessed type parameter.
type ListFunc[T Object] func() (T, error)

// First takes the list function as its only argument and calls a method on the result.
func First[T Object](fn ListFunc[T]) string {
	v, err := fn()
	if err != nil {
		return "err: " + err.Error()
	}
	return "first " + v.Kind()
}

// Named takes the list function after a plain argument, so the witnessed position is not the first.
func Named[T Object](name string, fn ListFunc[T]) string {
	v, _ := fn()
	return name + " " + v.Kind()
}

// Twice forwards its list function to First, so a witnessed argument is passed on from a generic body.
func Twice[T Object](fn ListFunc[T]) string {
	return First(fn) + ", " + First[T](fn)
}

// LookupFunc takes one argument, as client-go's (ctx, options) list function takes two.
type LookupFunc[T Object] func(name string) (T, error)

// Lookup calls a one-argument list function and a method on its result.
func Lookup[T Object](fn LookupFunc[T]) string {
	v, err := fn("b")
	if err != nil {
		return "err: " + err.Error()
	}
	return "lookup " + v.Kind()
}

// QueryFunc takes two arguments, the client-go list function's own arity.
type QueryFunc[T Object] func(name string, limit int) (T, error)

// Query calls a two-argument list function and a method on its result.
func Query[T Object](fn QueryFunc[T]) string {
	v, err := fn("c", 2)
	if err != nil {
		return "err: " + err.Error()
	}
	return "query " + v.Kind()
}
