// shapeWitnessForeignEmbed_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestShapeWitnessInheritsAForeignEmbed: a constraint that embeds another package's interface hands its witness on to a
// function under that interface alone, so its witness interface inherits the one this package declares for it. It did so
// for the package's own interfaces only, and the call did not build (CS0314): row WitnessOfAForeignEmbed.
func TestShapeWitnessInheritsAForeignEmbed(t *testing.T) {
	isolateConverterPathGlobals(t)
	t.Cleanup(resetShapeWitnessState)

	info := convertRootAttributeFixture(t, t.TempDir(), `package main

import (
	"fmt"
	"net"
)

type Entity interface {
	ID() int
	fmt.Stringer
}

type user struct{ id int }

func (u *user) ID() int         { return u.id }
func (u *user) String() string  { return "u" }
func (u *user) Error() string   { return "e" }
func (u *user) Timeout() bool   { return false }
func (u *user) Temporary() bool { return false }

func texts[S fmt.Stringer](xs []S) string { return xs[0].String() }
func errs[E error](xs []E) string         { return xs[0].Error() }
func list[E Entity](xs []E) string        { return fmt.Sprint(xs[0].ID(), texts(xs)) }
func nets[N net.Error](xs []N) string     { return fmt.Sprint(xs[0].Timeout(), errs(xs)) }

func main() {
	us := []*user{{1}}
	fmt.Println(list(us), nets(us))
}
`)

	for _, want := range []string{
		"interface EntityΔshape<T> : fmtꓸStringerΔshape<T> { static abstract nint ID(T self); }",
		"interface netꓸErrorΔshape<T> : errorΔshape<T> { static abstract bool Temporary(T self); static abstract bool Timeout(T self); }",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs lacks %q:\n%s", want, info)
		}
	}
}

// TestShapeWitnessTestVariantOfAForeignEmbed: production declares the witness interface of its constraint, and only a test
// file has a function under the interface that constraint embeds. Production's assembly cannot inherit a base the tests
// declare, so a function of the tests takes a witness parameter for it. A constraint of the tests' own inherits both.
func TestShapeWitnessTestVariantOfAForeignEmbed(t *testing.T) {
	files := convertShapeWitnessVariantFixture(t, `package chk

import "fmt"

type Entity interface {
	ID() int
	fmt.Stringer
}

func IDs[E Entity](xs []E) int { return xs[0].ID() }
`, `package chk

import (
	"fmt"
	"testing"
)

type item struct{}

func (*item) ID() int        { return 1 }
func (*item) String() string { return "" }
func (*item) More() string   { return "" }

type wide interface {
	Entity
	More() string
}

func texts[S fmt.Stringer](xs []S) string { return xs[0].String() }
func both[E Entity](xs []E) string        { return fmt.Sprint(IDs(xs), texts(xs)) }
func every[W wide](xs []W) string         { return xs[0].More() + xs[0].String() + both(xs) + texts(xs) }

func TestBoth(t *testing.T) {
	_ = every([]*item{{}}) + both([]*item{{}})
}
`, "package chk_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")

	internalTest, section := files["chk_test.cs"], shapeWitnessSectionOf(files[internalTestPackageInfoFileName])

	for _, want := range []string{
		"both<E, EΔEntity, EΔStringer>(slice<E> xs)",
		"texts<E, EΔStringer>(xs)",
		"both<W, WΔwide, WΔwide>(xs)",
		"both<ж<item>, itemжEntityΔshape, itemжfmtꓸStringerΔshape>(",
	} {
		if !strings.Contains(internalTest, want) {
			t.Errorf("the test file lacks %q:\n%s", want, internalTest)
		}
	}

	if want := "interface wideΔshape<T> : EntityΔshape<T>, fmtꓸStringerΔshape<T> { static abstract @string More(T self); new static abstract @string String(T self); }"; !strings.Contains(section, want) {
		t.Errorf("the variant's section lacks %q:\n%s", want, section)
	}
}

// TestShapeWitnessOfAnAliasConstraint: an alias of an interface without a name is a constraint like any other. Its witness has
// the alias's name, through an alias of it too, and an alias with type parameters has a generic one, with no witness that names
// the alias as an interface of C#. And a function of a program takes a witness for values alone where C# has no clause for
// the hand-over: Spelled has Messager's method and does not embed it (CS0314). Plain and its callee need none.
func TestShapeWitnessOfAnAliasConstraint(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "aliased", `package main

type Messager = interface{ Message() string }
type Again = Messager
type Holder[T any] = interface{ Get() T }
type Named interface{ Message() string }
type Wide interface {
	Named
	ID() int
}
type Spelled interface {
	Message() string
	ID() int
}

type val struct{ n int }

func (v val) Message() string { return "" }
func (v val) ID() int         { return v.n }
func (v val) Get() int        { return v.n }

func Join[S Messager](xs []S) string    { return xs[0].Message() }
func Twice[S Again](xs []S) string      { return Join(xs) }
func Written[E Spelled](xs []E) string  { return Join(xs) }
func Sum[T any, H Holder[T]](hs []H) T  { return hs[0].Get() }
func One[H Holder[int]](h H) int        { return Sum([]H{h}) }

func Plain[E Wide](xs []E) string   { return named(xs) }
func named[S Named](xs []S) string  { return xs[0].Message() }

func main() {
	vs := []val{{1}}
	_, _, _, _ = Written(vs), Twice(vs), One(vs[0]), Plain(vs)
	_ = Sum([]*val{{2}})
	_ = Twice([]*val{{3}})
}
`)

	selection := computeShapeWitnessSelection(pkg)
	views := map[string]string{}

	for object, decl := range selection {
		for _, tp := range decl.tps {
			views[object.Name()] = shapeWitnessNamedConstraint(tp).Obj().Name()
		}
	}

	if want := map[string]string{"Join": "Messager", "Twice": "Messager", "Written": "Spelled", "Sum": "Holder", "One": "Holder"}; !maps.Equal(views, want) {
		t.Errorf("selected with the witnesses %v, want %v", views, want)
	}
}

// TestShapeWitnessesOfAForeignAlias: another package names an alias's witnesses by the package and the alias, and never by the
// using directive it has for the alias itself (`libꓸMessager`), which is no name of lib's (CS0246).
func TestShapeWitnessesOfAForeignAlias(t *testing.T) {
	root := t.TempDir()

	writeModuleFiles(t, root, map[string]string{
		"go.mod":     "module example.com/app\n\ngo 1.24\n",
		"lib/lib.go": "package lib\n\ntype Messager = interface{ Message() string }\ntype Holder[T any] = interface{ Get() T }\n\nfunc Join[S Messager](xs []S) string { return xs[0].Message() }\nfunc Get[T any, H Holder[T]](hs []H) T { return hs[0].Get() }\n",
		"main.go":    "package main\n\nimport \"example.com/app/lib\"\n\ntype item struct{ n int }\n\nfunc (i *item) Message() string { return \"\" }\nfunc (i *item) Get() int { return i.n }\n\nfunc pass[M lib.Messager](xs []M) string { return lib.Join(xs) }\n\nfunc main() {\n\tis := []*item{{1}}\n\tprintln(lib.Join(is), pass(is), lib.Get(is))\n}\n",
	})

	out := t.TempDir()

	if output, exit := runCLIExit(t, root, "-recurse=module", "-go2cspath", t.TempDir(), ".", out); exit != 0 {
		t.Fatalf("exit %d; want the module converted\n%s", exit, output)
	}

	base := filepath.Join(out, "src", "example.com", "app")
	emitted := map[string]string{}

	for _, file := range []string{"main.cs", "lib/package_info.cs"} {
		contents, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(file)))

		if err != nil {
			t.Fatal(err)
		}

		emitted[file] = string(contents)
	}

	for file, wants := range map[string][]string{
		"main.cs":             {"lib.Join<ж<item>, lib.MessagerΔshapeDyn<ж<item>>>(", "struct, lib.MessagerΔshape<M>", "lib.HolderΔshapeDyn<ж<item>, nint>"},
		"lib/package_info.cs": {"interface MessagerΔshape<T>", "struct MessagerΔshapeOf<T>", "interface HolderΔshape<TΔself, T>", "struct HolderΔshapeDyn<TΔself, T>"},
	} {
		for _, want := range wants {
			if !strings.Contains(emitted[file], want) {
				t.Errorf("%s lacks %q:\n%s", file, want, emitted[file])
			}
		}
	}

	if strings.Contains(emitted["main.cs"], "libꓸMessagerΔ") || strings.Contains(emitted["lib/package_info.cs"], "HolderΔshapeOf") {
		t.Errorf("a witness is named by the using directive, or names a generic alias as an interface:\n%s\n%s", emitted["main.cs"], emitted["lib/package_info.cs"])
	}
}

// TestShapeWitnessesOfTypesWithoutAName: a slice whose elements the caller cannot name in Go converts as one of a named type
// does: another package's unexported type, by pointer and by value, and a struct without a name, by both. The package was
// refused (GO2CS2013) by the first form of issue 80's cure, and 1.26.12.1 converted it (row SliceOfATypeWithoutAName).
func TestShapeWitnessesOfTypesWithoutAName(t *testing.T) {
	root := t.TempDir()

	writeModuleFiles(t, root, map[string]string{
		"go.mod":       "module example.com/app\n\ngo 1.24\n",
		"lib/lib.go":   "package lib\n\ntype Namer interface{ Name() string }\n\ntype plain struct{ n string }\n\nfunc (p *plain) Name() string { return p.n }\n\ntype small int\n\nfunc (s small) Name() string { return \"\" }\n\nfunc Plains() []*plain { return nil }\nfunc Smalls() []small { return nil }\n\nfunc Join[T Namer](s []T) string { return s[0].Name() }\n\ntype Sealed interface {\n\tName() string\n\tsealed()\n}\ntype Close = interface {\n\tName() string\n\tsealed()\n}\n\nfunc Closes() []Close { return nil }\nfunc Place() []interface {\n\tName() string\n\tsealed()\n} {\n\treturn nil\n}\n\nfunc Seal[T Sealed](s []T) string { return s[0].Name() }\nfunc Shut[T Close](s []T) string { return s[0].Name() }\n",
		"other/lib.go": "package lib\n\ntype Meta struct{}\n\nfunc (*Meta) Name() string { return \"\" }\n",
		"more/lib.go":  "package lib\n\ntype Meta struct{}\n\nfunc (*Meta) Name() string { return \"\" }\n",
		"main.go":      "package main\n\nimport (\n\t\"example.com/app/lib\"\n\tmore \"example.com/app/more\"\n\tother \"example.com/app/other\"\n)\n\ntype Named interface{ Name() string }\n\nfunc own[T Named](s []T) string { return s[0].Name() }\n\nfunc main() {\n\tprintln(lib.Join(lib.Plains()), lib.Join(lib.Smalls()))\n\tprintln(lib.Join([]struct{ lib.Namer }{}), lib.Join([]*struct{ lib.Namer }{}))\n\tprintln(own([]*other.Meta{}), own([]*more.Meta{}))\n\tprintln(lib.Seal([]struct{ lib.Sealed }{}), lib.Seal([]*struct{ lib.Sealed }{}), lib.Shut(lib.Closes()))\n}\n",
	})

	out := t.TempDir()

	if output, exit := runCLIExit(t, root, "-recurse=module", "-go2cspath", t.TempDir(), ".", out); exit != 0 {
		t.Fatalf("exit %d; want the module converted\n%s", exit, output)
	}

	contents, err := os.ReadFile(filepath.Join(out, "src", "example.com", "app", "main.cs"))

	if err != nil {
		t.Fatal(err)
	}

	emitted := string(contents)

	for _, want := range []string{"lib.Join<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(", "lib.Join<lib.small, lib.NamerΔshape", "own<ж<other.Meta>, ", "own<ж<more.Meta>, "} {
		if !strings.Contains(emitted, want) {
			t.Errorf("main.cs lacks %q:\n%s", want, emitted)
		}
	}

	for _, want := range []string{"SealedΔshapeOf<", "SealedΔshapeDyn<ж<", "lib.CloseΔshapeDyn<"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("main.cs lacks %q, a witness of a constraint with an unexported method:\n%s", want, emitted)
		}
	}

	// The two types of one name have a pair each, named by their import paths.
	if strings.Contains(emitted, "NamedΔshapeDyn<ж<") || strings.Contains(emitted, "widen<") {
		t.Errorf("a type of the two of one name takes the dynamic witness, or a slice is copied:\n%s", emitted)
	}
}

// TestASliceOfAnotherPackagesUnnamedSealedInterfaceIsRefused: an interface with an unexported method that another package writes in
// place has no name here, in Go or in C#, so a witness of a slice of it cannot be spelled. The call is refused by name
// (docs/KnownIssues.md), and the same call inside that package converts.
func TestASliceOfAnotherPackagesUnnamedSealedInterfaceIsRefused(t *testing.T) {
	module := t.TempDir()

	writeModuleFiles(t, module, map[string]string{
		"go.mod":     "module example.com/app\n\ngo 1.24\n",
		"lib/lib.go": "package lib\n\ntype Sealed = interface {\n\tName() string\n\tsealed()\n}\n\nfunc Place() []interface {\n\tName() string\n\tsealed()\n} {\n\treturn nil\n}\n\nfunc Join[T Sealed](s []T) string { return s[0].Name() }\n\nfunc Inner() string { return Join(Place()) }\n",
		"main.go":    "package main\n\nimport \"example.com/app/lib\"\n\nfunc main() { println(lib.Join(lib.Place()), lib.Inner()) }\n",
	})

	output, exit := runCLIExit(t, module, "-recurse=module", "-go2cspath", t.TempDir(), ".", t.TempDir())

	if exit == 0 {
		t.Errorf("exit 0; want nonzero, since a package was refused\n%s", output)
	}

	for _, want := range []string{"main.go(5,27): error GO2CS2013", "satisfies Sealed only structurally, and Sealed has an unexported method", "1 site(s)"} {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q\n%s", want, output)
		}
	}
}

// TestAWitnessNamesTheLiftOfAForeignMethod: a witness of another package's interface spells the signatures of its methods, and an
// unnamed struct in one is that package's lift (J502). The importer finds it by the methods, as its own literals do. Where the
// other package is not converted there is no name to find: the run fails, and no longer leaves a marker in package_info.cs
// under exit code 0.
func TestAWitnessNamesTheLiftOfAForeignMethod(t *testing.T) {
	root := t.TempDir()

	writeModuleFiles(t, root, map[string]string{
		"go.mod":     "module example.com/app\n\ngo 1.24\n",
		"lib/lib.go": "package lib\n\ntype Backend interface {\n\tEach(f func(struct{ N int }) int) int\n\tGrow(x interface{ Len() int }) int\n}\n\ntype Impl int\n\nfunc (i Impl) Each(f func(struct{ N int }) int) int { return f(struct{ N int }{int(i)}) }\nfunc (i Impl) Grow(x interface{ Len() int }) int { return x.Len() }\n",
		"main.go":    "package main\n\nimport \"example.com/app/lib\"\n\ntype Box[T lib.Backend] struct{ V T }\n\nfunc (b Box[T]) Run() int { return b.V.Each(func(s struct{ N int }) int { return s.N }) }\n\nfunc main() {\n\ti := lib.Impl(1)\n\tprintln(Box[*lib.Impl]{&i}.Run())\n}\n",
	})

	out := t.TempDir()

	if output, exit := runCLIExit(t, root, "-recurse=module", "-go2cspath", t.TempDir(), ".", out); exit != 0 {
		t.Fatalf("exit %d; want the module converted\n%s", exit, output)
	}

	base := filepath.Join(out, "src", "example.com", "app")

	for file, want := range map[string]string{"package_info.cs": "nint Each(T self, Func<go.example.com.app.lib_package.Each_f, nint> f)", "main.cs": "lib_package.Each_f s) =>"} {
		contents, err := os.ReadFile(filepath.Join(base, file))

		if err != nil {
			t.Fatal(err)
		}

		if emitted := string(contents); strings.Contains(emitted, dynamicTypeMarkerPrefix) || !strings.Contains(emitted, want) {
			t.Errorf("%s lacks %q, or holds a marker:\n%s", file, want, emitted)
		}
	}

	if output, exit := runCLIExit(t, root, "-go2cspath", t.TempDir(), ".", t.TempDir()); exit == 0 || !strings.Contains(output, "package_info.cs") || !strings.Contains(output, "unresolved dynamic type") {
		t.Errorf("exit %d; want an error that names package_info.cs, since lib is not converted\n%s", exit, output)
	}
}
