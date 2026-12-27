// Package lib has generics over an error type.
package lib

import "errors"

// Errs collects errors of one type.
type Errs[E error] struct{ list []E }

func (e *Errs[E]) Add(v E) { e.list = append(e.list, v) }

func (e *Errs[E]) Texts() string {
	s := ""
	for _, v := range e.list {
		s += v.Error() + ";"
	}
	return s
}

func (e *Errs[E]) Find(err error) bool {
	var t E
	return errors.As(err, &t)
}

func Text[E error](v E) string { return v.Error() }

type failure interface{ error }

// In asks inside a closure.
func In[E error](f func() E, x any) bool {
	t := func() bool { _, ok := x.(E); return ok }
	return t()
}

// Named has a constraint of this package.
func Named[E failure](f func() E, x any) (E, bool) {
	var e E
	var ok bool
	func() { e, ok = x.(E) }()
	return e, ok
}

// Deep asks two closures down, in a type switch.
func Deep[E error](f func() E, x any) string {
	return func() string {
		return func() string {
			switch v := x.(type) {
			case E:
				return "yes " + v.Error()
			default:
				return "no"
			}
		}()
	}()
}
