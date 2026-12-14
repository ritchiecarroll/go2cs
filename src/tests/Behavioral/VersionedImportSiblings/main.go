// Versioned-sibling guard: two majors of ONE import path declare one package name
// (go.yaml.in/yaml/v2 and /v3 are both `package yaml`, gopkg.in/yaml.v2 and yaml.v3 too), and
// kube-openapi's util/proto imports both. Each major keeps its version segment in the namespace
// (go.vslib.v2.vslib_package beside go.vslib.v3.vslib_package), so a compilation referencing both
// sees two classes, not one class in two assemblies (CS0433). Both spellings of a major version
// are covered: a /vN tail (vslib/v2, vslib/v3) and a name.vN tail (ylib.v2, ylib.v3). Each library
// has an init, so this package's import-init hooks name all four classes, as util/proto's name
// both yaml majors.
package main

import (
	"fmt"

	vslib2 "vslib/v2"
	"vslib/v3"
	ylib2 "ylib.v2"
	"ylib.v3"
)

func main() {
	a := vslib2.New(5)
	b := vslib.New(5)
	fmt.Println(a.Major(), a.N())
	fmt.Println(b.Major(), b.N())

	var x ylib2.Node = ylib2.Parse("x")
	var y ylib.Node = ylib.Parse("y")
	fmt.Println(x.Tag, y.Tag)

	fmt.Println(vslib2.Loaded, vslib.Loaded, ylib2.Loaded, ylib.Loaded)
}
