package lib

import "errors"

// Object is a method-set constraint, as client-go's runtime.Object is for CheckDataConsistency.
type Object interface{ Kind() string }

// Source carries the list function in a field, so no func value is passed at the witnessed position.
type Source[T Object] struct {
	List func() (T, error)
}

// Check stores a call's (T, error) into an Object slot by tuple assignment.
func Check[T Object](s Source[T]) string {
	var list Object
	var err error
	list, err = s.List()
	if err != nil {
		return "err: " + err.Error()
	}
	if list == nil {
		return "nil interface"
	}
	return "assigned " + list.Kind()
}

// Get forwards the call's (T, error) as (Object, error).
func Get[T Object](s Source[T]) (Object, error) {
	return s.List()
}

// Failing returns an error beside a zero T, and the slot still receives the conversion.
func Failing[T Object](s Source[T]) string {
	var list Object
	var err error
	list, err = s.List()
	return fmt2(list != nil, err)
}

// Define stores the call's T into a declared Object slot by `:=`, which defines only err.
func Define[T Object](s Source[T]) string {
	var list Object
	list, err := s.List()
	if err != nil {
		return "err: " + err.Error()
	}
	return "defined " + list.Kind()
}

// Reacher is reached only through a tuple in the Reach functions below: no other use of their T
// (no method call, no generic type instantiated at it) asks for the constraint.
type Reacher interface{ Reach() string }

// ReachAssign stores a func value's (T, error) into a Reacher slot by tuple assignment.
func ReachAssign[T Reacher](f func() (T, error)) string {
	var r Reacher
	var err error
	r, err = f()
	if err != nil {
		return "err: " + err.Error()
	}
	return "assigned " + r.Reach()
}

// ReachDefine stores the T into a declared Reacher slot by `:=`.
func ReachDefine[T Reacher](f func() (T, error)) string {
	var r Reacher
	r, err := f()
	if err != nil {
		return "err: " + err.Error()
	}
	return "defined " + r.Reach()
}

// ReachReturn forwards the func value's (T, error) as (Reacher, error).
func ReachReturn[T Reacher](f func() (T, error)) (Reacher, error) {
	return f()
}

// ReachVar declares two Reacher slots from one (T, T) call. Its caller passes an interface T: a
// pointer T at two results of a func parameter is not projected at the call yet (CS0311).
func ReachVar[T Reacher](f func() (T, T)) string {
	var a, b Reacher = f()
	return a.Reach() + "+" + b.Reach()
}

// ReachArg passes the func value's (T, error) straight on as the (Reacher, error) arguments.
func ReachArg[T Reacher](f func() (T, error)) string {
	return describe(f())
}

func describe(r Reacher, err error) string {
	if err != nil {
		return "err: " + err.Error()
	}
	return "argument " + r.Reach()
}

// ReachKept is the control: its method call keeps the clause, and the tuple assignment converts.
func ReachKept[T Reacher](f func() (T, error), t T) string {
	var r Reacher
	var err error
	r, err = f()
	if err != nil {
		return "err: " + err.Error()
	}
	return "kept " + t.Reach() + " " + r.Reach()
}

// Poll assigns the call's (T, error) into Object slots a func literal captures, as client-go's
// poll loop does inside its condition func.
func Poll[T Object](s Source[T]) string {
	var list Object
	var err error
	poll := func() bool {
		list, err = s.List()
		return err == nil
	}
	if !poll() {
		return "err: " + err.Error()
	}
	return "polled " + list.Kind()
}

func fmt2(nonNil bool, err error) string {
	if errors.Is(err, ErrGone) {
		if nonNil {
			return "gone, non-nil interface"
		}
		return "gone, nil interface"
	}
	return "no error"
}

// ErrGone is the error the failing source returns.
var ErrGone = errors.New("gone")
