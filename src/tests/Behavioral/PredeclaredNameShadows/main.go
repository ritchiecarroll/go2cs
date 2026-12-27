package main

// Names Go allows and C# or the converter reads as something else, each output-compared against Go: type parameters
// named like a predeclared identifier (typeparams.go), a function-level nil (nils.go), a type switch guard named nil,
// true or len (guards.go), and names in a script without letter case, which Go does not export (caseless.go).

type elsewhere struct {
	nil  int
	list elsewheres
}

type elsewheres []elsewhere

type elsewhereList[T any] []T

func main() {
	typeParams()
	nils()
	guards()
	caseless()
}
