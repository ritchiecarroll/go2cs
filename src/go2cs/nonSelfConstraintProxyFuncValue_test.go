// nonSelfConstraintProxyFuncValue_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// Two functions each declare a type `item` and take `one[*item]` as a value. Go spells both instantiations
// `example/repro.one[*example/repro.item]` and they are different functions, so the key golib's GoFuncValue shares a
// delegate under must tell them apart; it appends the C# rendering, which is unique to each declaration.
const funcValueLocalTypeRepro = `package repro

type Namer interface{ Name() string }

type base struct{ n string }

func (b *base) Name() string { return b.n }

func one[T Namer](x T) string { return x.Name() }

func first() func(*base) string {
	type item struct{ *base }
	f := one[*item]
	_ = f
	return nil
}

func second() func(*base) string {
	type item struct{ *base }
	f := one[*item]
	_ = f
	return nil
}
`

func TestFuncValueKeySpellsFunctionLocalTypes(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": funcValueLocalTypeRepro,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	out := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, out)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	emitted, err := os.ReadFile(filepath.Join(out, "repro.cs"))

	if err != nil {
		t.Fatal(err)
	}

	keys := regexp.MustCompile(`GoFuncValue\.Of<[^(]*>\("([^"]*)"`).FindAllSubmatch(emitted, -1)

	if len(keys) != 2 {
		t.Fatalf("want 2 shared func values, got %d in\n%s", len(keys), emitted)
	}

	if bytes.Equal(keys[0][1], keys[1][1]) {
		t.Errorf("two instantiations at different local types share the key %q:\n%s", keys[0][1], emitted)
	}

	for _, key := range keys {
		if !bytes.HasPrefix(key[1], []byte("example/repro.one[*example/repro.item] ")) {
			t.Errorf("key %q does not spell the Go instantiation then the local type's C# name", key[1])
		}
	}
}

// A type argument that mentions an anonymous struct is lifted to a C# type per function, so the shared delegate is
// shared within one function only, where Go reads the value taken in two functions as one function (anonA, anonB). The conversion warns
// (GO2CS2028) at that site, once, and at no site whose type arguments are all named.
const funcValueAnonymousStructRepro = `package repro

type Namer interface{ Name() string }

type base struct{ n string }

func (b *base) Name() string { return b.n }

type item struct{ *base }

func pick[T Namer, U any](x T, u U) string { return x.Name() }

func one[T Namer](x T) string { return x.Name() }

func id[U any](u U) U { return u }

func apply[V any](f func(V) V, v V) V { return f(v) }

func use() {
	anonymous := pick[*item, struct{ A int }]
	again := pick[*item, struct{ A int }]
	named := pick[*item, int]
	plain := one[*item]
	_, _, _, _ = anonymous, again, named, plain
	unconstrained := id[struct{ C int }]
	inferred := apply(id, struct{ D int }{})
	_, _ = unconstrained, inferred
	_ = id[struct{ C int }](struct{ C int }{})
	_ = (id[struct{ C int }])(struct{ C int }{})
}

func anonA() any { return id[struct{ E int }] }

func anonB() any { return id[struct{ E int }] }
`

func TestFuncValueWarnsAnAnonymousStructTypeArgument(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": funcValueAnonymousStructRepro,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	out := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, out)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	warnings := regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2028: [^\n]*`).FindAllSubmatch(stderr.Bytes(), -1)

	// Two values through the shared delegate, two plain instantiations (explicit and inferred), and one value in each
	// of two functions (each function lifts the struct to its own C# type); never a call.
	if len(warnings) != 6 {
		t.Fatalf("want 6 GO2CS2028 warnings (the six anonymous struct values), got %d:\n%s", len(warnings), stderr.String())
	}

	for i, line := range []string{"20", "21", "25", "26", "32", "34"} {
		if string(warnings[i][1]) != line {
			t.Errorf("warning %d names line %s, want %s: %s", i, warnings[i][1], line, warnings[i][0])
		}

		if !bytes.Contains(warnings[i][0], []byte("func-value identity across functions is not preserved for this type argument")) {
			t.Errorf("warning does not state the limit: %s", warnings[i][0])
		}
	}

	emitted, err := os.ReadFile(filepath.Join(out, "repro.cs"))

	if err != nil {
		t.Fatal(err)
	}

	// A warning, not a refusal: every constrained site still takes the shared delegate, and the two anonymous sites
	// share one key. The plain sites (id) take the method group. A struct WRITTEN as a type argument is one C# type for
	// the package (liftWrittenTypeArgAnonStructs publishes it), so anonA and anonB return one function, as in Go; the
	// INFERRED one is its function's own (id<use_v>).
	if n := len(regexp.MustCompile(`GoFuncValue\.Of<`).FindAll(emitted, -1)); n != 4 {
		t.Errorf("want 4 shared func values, got %d in\n%s", n, emitted)
	}

	for _, function := range []string{"anonA() { return id<anonA_type>; }", "anonB() { return id<anonA_type>; }", "apply<use_v>(id<use_v>, "} {
		if !bytes.Contains(emitted, []byte(function)) {
			t.Errorf("want %s in\n%s", function, emitted)
		}
	}

	if n := bytes.Count(emitted, []byte(`"example/repro.pick[*example/repro.item,struct{A int}]"`)); n != 2 {
		t.Errorf("want the two anonymous struct sites under one key, got %d in\n%s", n, emitted)
	}
}

// The warning's predicate reads a type argument at any depth, and stops at a named type's declaration.
func TestTypeMentionsAnonymousStruct(t *testing.T) {
	anonymous := types.NewStruct([]*types.Var{types.NewField(token.NoPos, nil, "B", types.Typ[types.String], false)}, nil)
	named := types.NewNamed(types.NewTypeName(token.NoPos, nil, "item", nil), anonymous, nil)

	for _, test := range []struct {
		name string
		typ  types.Type
		want bool
	}{
		{"struct", anonymous, true},
		{"slice of pointer", types.NewSlice(types.NewPointer(anonymous)), true},
		{"map value", types.NewMap(types.Typ[types.String], anonymous), true},
		{"func result", types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewParam(token.NoPos, nil, "", anonymous)), false), true},
		{"named over a struct", named, false},
		{"pointer to named", types.NewPointer(named), false},
		{"basic", types.Typ[types.Int], false},
	} {
		if got := typeMentionsAnonymousStruct(test.typ); got != test.want {
			t.Errorf("%s (%s): got %v, want %v", test.name, test.typ, got, test.want)
		}
	}
}
