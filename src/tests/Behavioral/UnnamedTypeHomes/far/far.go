// Package far imports next alone.
package far

import "UnnamedTypeHomes/next"

func Is(v any) (first, second bool) {
	_, first = v.(*struct{ X int })
	_, second = v.(*struct{ Own int })
	return
}

func Own() any { return next.Own() }
