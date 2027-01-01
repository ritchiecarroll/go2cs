// proxiedMethodValue_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards proxiedInterfaceMethodValue and calleeTakesProxy (convCallExpr.go): the C# method of an `I[*S]`, with
// `type I[T I[T]]`, takes the constraint proxy where Go's takes a *S, so its method group is neither the delegate that Go's
// method value is (CS0123, CS1503 at `f(nil)`) nor a callee that `defer` can take a *S for. And guards the record of a type that
// calls a method of its constraint, whose C# declaration has a witness parameter besides (parameterizedInterfaceAdapter.go).
// The behavioral row is ParameterizedInterfaceAdapters.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func convertedProbe(t *testing.T, name, source string) (mainCs, packageInfo string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+name+"\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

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

	outDir := filepath.Join(options.go2csPath, "src", "example.com", name)

	return readGenerated(t, filepath.Join(outDir, "main.cs")), readGenerated(t, filepath.Join(outDir, "package_info.cs"))
}

func TestMethodValueOverAProxyTakesThePointer(t *testing.T) {
	mainCs, _ := convertedProbe(t, "proxiedvalue", `package main

type I[T I[T]] interface {
	Same(T) bool
	Next() T
	Count() int
}

type S struct{ n int }

func (s *S) Same(o *S) bool { return s == o }
func (s *S) Next() *S       { return s }
func (s *S) Count() int     { return s.n }

type embeds struct{ I[*S] }

func same[T I[T]](x T) bool { return x.Same(x) }

func ask(f func(*S) bool) bool { return f(nil) }

func assigned(w I[*S]) bool { f := w.Same; return f(nil) }

func argument(w I[*S]) bool { return ask(w.Same) }

func result(w I[*S]) *S { f := w.Next; return f() }

func promoted(p *embeds) bool { return ask(p.Same) }

func deferred(w I[*S], s *S) { defer w.Same(s) }

func spawned(w I[*S]) {
	go w.Same(nil)
	println(w.Count())
}

func plain(w I[*S]) int { f := w.Count; return f() }

var global I[*S] = &S{}

var kept = global.Same

func main() { println(same(&S{}), kept(nil)) }
`)

	for _, arm := range []struct{ function, want string }{
		{"assigned", "var recvʗ1 = builtin.nonnil(w);"},
		{"assigned", `var f = [GoWrapper("I[...].Same-fm", TypeArguments = "*example.com/proxiedvalue.S")] (ж<S> p1) => recvʗ1.Same(p1);`},
		{"argument", `return ask([GoWrapper("I[...].Same-fm", TypeArguments = "*example.com/proxiedvalue.S")] (ж<S> p1) => recvʗ1.Same(p1));`},
		{"result", `var f = [GoWrapper("I[...].Next-fm", TypeArguments = "*example.com/proxiedvalue.S")] () => ((ж<S>)(recvʗ1.Next()));`},
		{"promoted", "= builtin.nonnil(p.I);"},
		{"deferred", "defer((ᴛ0, ᴛ1) => ᴛ0.Same(ᴛ1), builtin.nonnil("},
		{"spawned", "(ж<S>)(nil)"},
		{"plain", ".Count;"}, // the control: a method that takes no proxy stays a method group
	} {
		if body := emittedFunctionBody(t, mainCs, arm.function); !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}
	}

	if want := `kept = [GoWrapper("I[...].Same-fm", TypeArguments = "*example.com/proxiedvalue.S")] (ж<S> p1) => recvᴛ1ʗ.Same(p1);`; !strings.Contains(mainCs, want) {
		t.Errorf("want %q in\n%s", want, mainCs)
	}
}

func TestAdapterOfATypeWithAWitnessTakesIt(t *testing.T) {
	mainCs, packageInfo := convertedProbe(t, "witnessadapter", `package main

type sizer interface{ Size() int }

type Option[T any] interface{ Len() int }

type tagger interface{ Tag() string }

type box[T sizer] struct{ v T }

func (b box[T]) Len() int { return b.v.Size() }

type tagged[T sizer, B any] struct {
	v   T
	tag B
}

func (t tagged[T, B]) Tag() B   { return t.tag }
func (t tagged[T, B]) Len() int { return t.v.Size() }

type size int

func (s *size) Size() int { return int(*s) }

func open[K any, T sizer](v T) Option[K] { return box[T]{v} }

func settled[T sizer](v T) tagger { return tagged[T, string]{v, "t"} }

func main() {
	s := size(1)
	println(open[string](&s).Len(), settled(&s).Tag())
}
`)

	for _, want := range []string{
		"[assembly: GoImplement(typeof(box<,>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]",
		"[assembly: GoImplement(typeof(tagged<,,>), typeof(tagger), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string), typeof(go.golib.GoTypeParameter2) })]",
	} {
		if !strings.Contains(packageInfo, want) {
			t.Errorf("want the record %s in\n%s", want, packageInfo)
		}
	}

	for _, want := range []string{"new boxᴠOption<T, TΔsizer, K>(", "new taggedᴠtagger<T, TΔsizer>("} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in\n%s", want, mainCs)
		}
	}
}
