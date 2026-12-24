package main

import "fmt"

// PublicNestedShape is a PACKAGE-LEVEL variable (not function-local) whose anonymous type
// nests the exact same shape (struct{ X int }) that a_shape.go's call-boundary literal already
// registered under a name that reads public — mirroring reflect's own
// Δtypeᴛ37 (visiblefields_test.go's package-level fieldsTests table, whose "val: struct{ A
// struct{ X int } }{}" element nests this exact inner shape). A public field may never resolve
// to a less-accessible type (C#'s TYPE >= MEMBER accessibility rule), so the type that
// RegisterInternalShape registers is declared public, and this field takes it.
var PublicNestedShape = struct {
	A struct{ X int }
}{A: struct{ X int }{X: 7}}

// hiddenNestedShape is unexported, so no public member names its field's type, and the type that
// RegisterInternalShape registers for it stays internal. The field's own name reads public, but its
// struct is internal too, so the field takes that type: Go calls the two one type.
var hiddenNestedShape = struct {
	B struct{ Y int }
}{B: struct{ Y int }{Y: 8}}

func main() {
	RegisterInternalShape()
	fmt.Println("public nested:", PublicNestedShape.A.X)
	fmt.Println("hidden nested:", hiddenNestedShape.B.Y)
}
