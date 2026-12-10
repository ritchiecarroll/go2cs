// Versioned-package-path guard: two majors of one package in one program. Go keeps them apart by their
// import paths. The C# namespace used to drop a version tail and name the class for the package, so
// both majors became one fully qualified type, and any compilation that referenced both read CS0433:
//   - yaml.v2 and yaml.v3, the gopkg.in/yaml.vN suffix form;
//   - codec/v2 and codec/v3, the module major-version form (go.yaml.in/yaml/v2 and /v3);
//   - closure, which imports the v3 majors and reaches the v2 majors only through holder;
//   - holder, whose namespace is the module's own, beside the namespace the yaml.vN directories add.
//
// A version-tailed path now keeps its whole import path in its namespace, as any other package whose
// name differs from its directory does, while a use site still reads yaml.Version() as in Go.
package main

import (
	"fmt"

	"VersionedPackagePaths/closure"
	codec2 "VersionedPackagePaths/codec/v2"
	"VersionedPackagePaths/codec/v3"
	yaml2 "VersionedPackagePaths/yaml.v2"
	"VersionedPackagePaths/yaml.v3"
)

func main() {
	fmt.Println("yaml", yaml2.Version(), yaml.Version())
	fmt.Println("codec", codec2.Version(), codec.Version())

	// A type from each major, in a declaration and a short variable declaration.
	var d2 yaml2.Doc = yaml2.Load()
	d3 := yaml.Load()
	fmt.Println("doc", d2.Major, d3.Major)

	// An exported type alias from each version spelling: the alias's target is the versioned class.
	var n yaml.Node = yaml.Load()
	cfg := codec.Config{Major: codec.Version()}
	fmt.Println("alias", n.Major, cfg.Major)

	fmt.Println(closure.Report())
}
