// DigitPathElement imports packages whose path has elements that start with a digit, as github.com/42wim/httpsig and
// 9fans.net/go do. Go allows them. A C# namespace level cannot start with a digit, so the declared namespace did not parse.
package main

import (
	"fmt"
	"reflect"

	mesh "DigitPathElement/3d-tiles"
	"DigitPathElement/42wim/httpsig"
	sevenz "DigitPathElement/7z"
	"DigitPathElement/9fans.net/acme"
)

type loud struct{ httpsig.Signer }

func (l loud) Sign(text string) string { return l.Signer.Sign(text) + "!" }

type triangle struct{ corners []mesh.Point }

func (t *triangle) Points() []mesh.Point { return t.corners }

func path(v any) string {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.String() + " in " + t.PkgPath()
}

func main() {
	signer := httpsig.New("hmac")
	fmt.Println(signer.Sign("a"), loud{signer}.Sign("b"))
	fmt.Printf("%T %v %q\n", signer, httpsig.Algorithm("x"), httpsig.Algorithm("y"))

	window := acme.Open("tag")
	fmt.Println(window, window.Sign("c"))

	pair := acme.Pair[httpsig.Algorithm, *sevenz.Reader]{Key: "k", Value: &sevenz.Reader{Entries: []string{"one", "two"}}}
	fmt.Printf("%T %d %d\n", pair, pair.Value.Len(), sevenz.Opened)

	var shape mesh.Shape = &triangle{[]mesh.Point{{1, 2, 3}, {4, 5, 6}}}
	fmt.Println(shape.Points())

	for _, v := range []any{signer, window, sevenz.Reader{}, mesh.Point{}} {
		fmt.Println(path(v))
	}

	var value any = window
	_, isSigner := value.(httpsig.Signer)
	_, isShape := value.(mesh.Shape)
	fmt.Println(isSigner, isShape)

	defer func() { fmt.Println("recovered:", recover()) }()
	fmt.Println(value.(mesh.Shape))
}
