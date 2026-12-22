// Package mid holds types of lib's in types of its own.
package mid

import "SealedInterfaceForeignValue/lib"

// Plain has lib's method, by promotion.
type Plain struct{ lib.Named }

// Rival has a method of the same name of its own beside it. lib calls lib's.
type Rival struct{ lib.Named }

func (Rival) describe(int) (string, error) { return "mid's own", nil }

// Describe calls the rival, so that it is used.
func (r Rival) Describe() string {
	text, _ := r.describe(0)
	return text
}
