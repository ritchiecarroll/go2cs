package main

import "fmt"

// RegisterInternalShape passes a function-local anonymous struct literal directly as a call
// argument (matching reflect's own TestTypeFieldOutOfRangePanic: `typ := TypeOf(struct{ X int
// }{10})`) — the call-boundary shape that publishes it into the package-wide dynamic-type
// registry under a name that inherits THIS function's own capitalization
// (RegisterInternalShape_type) even though the type itself is function-local and therefore
// internal (localTypeAccess forces it, regardless of the enclosing function's export status),
// unless a public member of the package names the same type: b_shape.go's PublicNestedShape names
// the first one, and no public member names the second.
func RegisterInternalShape() {
	fmt.Println(struct{ X int }{X: 10})
	fmt.Println(struct{ Y int }{Y: 11})
}
