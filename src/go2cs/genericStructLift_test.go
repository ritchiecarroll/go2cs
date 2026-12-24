// genericStructLift_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestGenericStructUnnamedFieldLiftIsGeneric pins a generic struct's field of an unnamed struct type over its type
// parameters: the struct lifted for it declares the parameters it names, and every reference to it, by the declaring
// struct, a method that names the parameters differently, a function in an earlier file, an instantiation, and another
// declaration of the same shape with its parameters in another order, names that one lift at its own arguments. A struct
// that names no parameter keeps its plain lift. A generic function whose parameter writes the struct takes the same lift,
// and passing it one records no conversion: an assembly attribute has no scope a type parameter could stand in (CS0246).
func TestGenericStructUnnamedFieldLiftIsGeneric(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/liftfield\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "above.go"), `package main

func above[A any, B comparable](k B, v A) *Pair[B, A] {
	p := new(Pair[B, A])
	p.E = append(p.E, struct {
		K B
		V A
	}{k, v})
	return p
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Pair[K comparable, V any] struct {
	E []struct {
		K K
		V V
	}
	deep  struct{ inner struct{ v []V } }
	plain struct{ n int }
}

type Swapped[V any, K comparable] struct {
	E struct {
		K K
		V V
	}
}

func (p *Pair[X, Y]) Put(k X, v Y) {
	var z struct {
		K X
		V Y
	}
	z.K, z.V = k, v
	p.E = append(p.E, z)
	p.deep.inner = struct{ v []Y }{[]Y{v}}
}

func inner[T any](d struct{ v []T }) []T { return d.v }

func main() {
	p := above(1, "one")
	p.Put(2, "two")
	var s Swapped[string, int]
	s.E = p.E[0]
	f := func() []string { d := p.deep.inner; return d.v }
	println(len(p.E), s.E.V, f()[0], p.plain.n, inner(p.deep.inner)[0])
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainDir := filepath.Join(options.go2csPath, "src", "example.com", "liftfield")
	mainCS := readGenerated(t, filepath.Join(mainDir, "main.cs"))
	aboveCS := readGenerated(t, filepath.Join(mainDir, "above.cs"))

	for _, want := range []string{
		"partial struct Pair_E<K, V> ",
		"partial struct Pair_deep_inner<V> ",
		"partial struct Pair_deep<V> ",
		"partial struct Pair_plain ",
		"public slice<Pair_E<K, V>> E;",
		"internal Pair_deep_inner<V> inner;",
		"internal Pair_deep<V> deep;",
		"internal Pair_plain plain;",
		// One Go type, declared once: the second declaration's parameters stand in the first's order.
		"public Pair_E<K, V> E;",
		// A receiver names the parameters its own way.
		"Pair_E<X, Y> z = ",
		"p.deep.inner = new Pair_deep_inner<Y>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing\n  %s\n%s", want, mainCS)
		}
	}

	infoCS := readGenerated(t, filepath.Join(mainDir, "package_info.cs"))

	if want := "inner<@string>(p.deep.inner)"; !strings.Contains(mainCS, want) {
		t.Errorf("main.cs is missing\n  %s\n%s", want, mainCS)
	}

	if strings.Contains(infoCS, "GoImplicitConv<Pair_") {
		t.Errorf("package_info.cs records a conversion of a generic lift:\n%s", infoCS)
	}

	if want := "new Pair_E<B, A>(k.ΔCopy(), v.ΔCopy())"; !strings.Contains(aboveCS, want) {
		t.Errorf("above.cs is missing\n  %s\n%s", want, aboveCS)
	}

	for name, text := range map[string]string{"main.cs": mainCS, "above.cs": aboveCS} {
		if strings.Contains(text, "Swapped_E") || strings.Contains(text, "above_") || strings.Contains(text, "Put_") {
			t.Errorf("%s declares a second struct for one Go type:\n%s", name, text)
		}
	}
}

// TestAssertedPointerLiftIsSharedWithoutArrays pins where `a.(*struct{ X T })` names the lift that another function's
// `&struct{ X E }{v}` names: in a program none of whose type arguments holds an array, and under a constraint of basic types
// anywhere. C# writes [2]int and [3]int as one type, so elsewhere one lift would answer true for an array of another length.
func TestAssertedPointerLiftIsSharedWithoutArrays(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	const pair = "func ask[T %s](a any) bool { _, ok := a.(*struct{ X T }); return ok }\nfunc mk[E %s](v E) any { return &struct{ X E }{v} }\n"

	declare := func(constraint string) string { return strings.ReplaceAll(pair, "%s", constraint) }

	for name, fixture := range map[string]struct {
		pkg, source string
		shared      bool
	}{
		"program":                  {"main", declare("any") + "func main() { println(ask[int](mk(1))) }\n", true},
		"program, array":           {"main", declare("any") + "func main() { println(ask[int](mk(1)), ask[[3]int](mk([2]int{}))) }\n", false},
		"program, inner array":     {"main", declare("any") + "func use[T any](v T) bool { return ask[[][2]T](mk(v)) }\nfunc main() { println(use(1)) }\n", false},
		"program, inner struct":    {"main", "func ask[T any](a any) bool { _, ok := a.(*struct{ In struct{ Y T } }); return ok }\nfunc mk[E any](v E) any { return &struct{ In struct{ Y E } }{} }\nfunc main() { println(ask[int](mk(1))) }\n", true},
		"program, inner row":       {"main", "func ask[T any](a any) bool { _, ok := a.(*struct{ In []struct{ Y T } }); return ok }\nfunc mk[E any](v E) any { return &struct{ In []struct{ Y E } }{} }\nfunc main() { println(ask[int](mk(1))) }\n", true},
		"program, inner func":      {"main", "func ask[T any](a any) bool { _, ok := a.(*struct{ In func(struct{ Y T }) }); return ok }\nfunc mk[E any](v E) any { return &struct{ In func(struct{ Y E }) }{} }\nfunc main() { println(ask[int](mk(1))) }\n", false},
		"program, inner interface": {"main", "func ask[T any](a any) bool { _, ok := a.(*struct{ X T; In interface{ M() } }); return ok }\nfunc mk[E any](v E) any { return &struct{ X E; In interface{ M() } }{} }\nfunc main() { println(ask[int](mk(1))) }\n", false},
		"library":                  {"lib", declare("any"), false},
		"library, comparable":      {"lib", declare("comparable"), false},
		"library, basic types":     {"lib", declare("interface{ ~int | ~string }"), true},
		"library, slices":          {"lib", declare("interface{ ~int | ~[]int }"), false},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			appDir := filepath.Join(root, "app")

			writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/askptr\n\ngo 1.24\n")
			writeModuleFile(t, filepath.Join(appDir, "ask.go"), "package "+fixture.pkg+"\n\n"+fixture.source)

			goRoot := build.Default.GOROOT

			if goRoot == "" {
				goRoot = runtime.GOROOT()
			}

			options := Options{
				goRoot:              goRoot,
				goPath:              build.Default.GOPATH,
				go2csPath:           filepath.Join(root, "out"),
				recurse:             true,
				targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
				indentSpaces:        4,
				preferVarDecl:       true,
				useChannelOperators: true,
			}

			build.Default.GOROOT = options.goRoot
			build.Default.GOPATH = options.goPath

			if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
				t.Fatalf("ConvertModule: %v", err)
			}

			text := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "askptr", "ask.cs"))

			if shared := !strings.Contains(text, "partial struct mk_type"); shared != fixture.shared {
				t.Errorf("one lift for both functions = %v, want %v\n%s", shared, fixture.shared, text)
			}
		})
	}
}
