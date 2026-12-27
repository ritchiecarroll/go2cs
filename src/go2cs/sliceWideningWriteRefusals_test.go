// sliceWideningWriteRefusals_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The defect's own program (docs/phase4/DESIGN-slice-widening-write-refusal.md, section 1): Go prints cba. reverse calls
// no method on N, so its clause is elided, N binds the box, and the caller's slice is passed as it is. While the
// element-wise widening handed reverse a copy, the converted program printed abc with no diagnostic, and then the write
// was refused.
const sliceWideningReverseRepro = `package main

import "fmt"

type item struct{ n string }

func (i *item) Error() string { return i.n }

func reverse[N failing](ns []N) {
	for i, j := 0, len(ns)-1; i < j; i, j = i+1, j-1 {
		ns[i], ns[j] = ns[j], ns[i]
	}
}

func main() {
	all := []*item{{"a"}, {"b"}, {"c"}}
	reverse(all)
	for _, x := range all {
		fmt.Print(x.Error())
	}
	fmt.Println()
}

type failing = interface{ Error() string }
`

// TestSliceWideningWriteWithoutTheConstraintConverts: the defect's program converts, and its call copies nothing.
func TestSliceWideningWriteWithoutTheConstraintConverts(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": sliceWideningReverseRepro,
	})

	if sites := sliceWideningSites(loadProductionForDir(t, dir)); len(sites) != 0 {
		t.Errorf("%d widened argument(s), want none: reverse needs no constraint, so the slice is passed as it is", len(sites))
	}

	if stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0"); err != nil {
		t.Fatalf("a callee that needs no constraint must convert, got %v\nstderr:\n%s", err, stderr)
	}
}

// sliceWideningCallbackRepro is a callee the copy cannot serve: then reads the slice after it calls a func the caller
// supplies. Go prints b, and the copy would print a.
const sliceWideningCallbackRepro = `package main

import "fmt"

type item struct{ n string }

func (i *item) Error() string { return i.n }

func then[N failing](ns []N, f func()) string {
	f()
	return ns[0].Error()
}

func main() {
	all := []*item{{"a"}}
	fmt.Println(then(all, func() { all[0] = &item{"b"} }))
}

type failing = interface{ Error() string }
`

// TestSliceWideningWriteRefusedThroughTheCommandLine: the callback repro is refused by name, with a canonical GO2CS2006
// line at the widened argument naming the call, and the run exits non-zero.
func TestSliceWideningWriteRefusedThroughTheCommandLine(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": sliceWideningCallbackRepro,
	})

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("then reads the widened slice after a call its caller supplies; the conversion must be refused with a non-zero exit\nstderr:\n%s", stderr)
	}

	if !strings.Contains(stderr, "Refusing to convert: package example/repro") {
		t.Errorf("the human-readable refusal line is missing\nstderr:\n%s", stderr)
	}

	requireStderrLine(t, stderr, dir, "repro.go", "(16,19): error GO2CS2006: then(...) receives all as []N; then runs code its caller supplies and then reads the copy, which a write that code makes to all does not reach: it calls f at repro.go:10 before it reads the slice at repro.go:11")
}

// TestASliceOfPointersGoesInAsItIs: under a constraint that a package declares, or one written in place, the same program
// converts, and the callee is given the caller's slice: its type parameter takes a shape witness (issue 80), and
// so under error, which no package declares. An alias of an interface without a name is the constraint that the fixtures
// here keep the copy with.
func TestASliceOfPointersGoesInAsItIs(t *testing.T) {
	for _, constraint := range []string{"Named", "interface{ Error() string }", "fmt.Stringer", "error"} {
		source := strings.NewReplacer("[N failing]", "[N "+constraint+"]", "type item struct", "type Named interface{ Error() string }\n\ntype item struct").Replace(sliceWideningCallbackRepro)

		if constraint == "fmt.Stringer" {
			source = strings.ReplaceAll(source, "Error()", "String()")
		}

		dir := t.TempDir()
		writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/repro\n\ngo 1.24\n", "repro.go": source})
		out := t.TempDir()

		if output, exit := runCLIExit(t, dir, "-go2cspath", t.TempDir(), dir, out); exit != 0 {
			t.Fatalf("%s: exit %d; want the program converted\n%s", constraint, exit, output)
		}

		emitted, err := os.ReadFile(filepath.Join(out, "repro.cs"))

		if err != nil {
			t.Fatal(err)
		}

		if text := string(emitted); strings.Contains(text, "widen<") || !strings.Contains(text, "then<ж<item>, item") || !strings.Contains(text, "Δshape>(all, ") {
			t.Errorf("%s: the callee is not given the caller's slice as it is:\n%s", constraint, text)
		}
	}
}

// TestSliceWideningReadOnlyCalleeStillConverts: the same program with a callee that only ranges over the slice
// converts as it did before the gate.
func TestSliceWideningReadOnlyCalleeStillConverts(t *testing.T) {
	dir := t.TempDir()

	readOnly := strings.Replace(sliceWideningReverseRepro, "ns[i], ns[j] = ns[j], ns[i]", "_, _ = ns[i].Error(), ns[j].Error()", 1)

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": readOnly,
	})

	if stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0"); err != nil {
		t.Fatalf("a read-only callee must convert, got %v\nstderr:\n%s", err, stderr)
	} else if strings.Contains(stderr, "GO2CS2006") {
		t.Fatalf("a read-only callee was refused\nstderr:\n%s", stderr)
	}
}

// sliceWideningFuncValueRepro is the repro's reverse used as a FUNC VALUE (nonSelfConstraintProxyFuncValue.go): the
// value converts to a lambda that converts its argument exactly as a call does.
const sliceWideningFuncValueRepro = `package main

import "fmt"

type item struct{ n string }

func (i *item) Error() string { return i.n }

func reverse[N failing](ns []N) {
	for i, j := 0, len(ns)-1; i < j; i, j = i+1, j-1 {
		ns[i], ns[j] = ns[j], ns[i]
	}
}

func main() {
	all := []*item{{"a"}, {"b"}, {"c"}}
	f := reverse[*item]
	f(all)
	for _, x := range all {
		fmt.Print(x.Error())
	}
	fmt.Println()
}

type failing = interface{ Error() string }
`

// TestSliceWideningFuncValueWriteRefused: a func value of a callee the copy cannot serve is refused by name, at the
// value, and the run exits non-zero: every call through the value hands the callee a copy. Before the func-value wrapper
// it emitted then<ж<item>> (CS0311) with no diagnostic.
func TestSliceWideningFuncValueWriteRefused(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": strings.Replace(sliceWideningCallbackRepro, "fmt.Println(then(", "f := then[*item]\n\tfmt.Println(f(", 1),
	})

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("then reads the widened slice after a call its caller supplies; a func value of it must be refused with a non-zero exit\nstderr:\n%s", stderr)
	}

	requireStderrLine(t, stderr, dir, "repro.go", "(16,7): error GO2CS2006: then used as a func value receives its ns argument as []N at every call through it; then runs code its caller supplies and then reads the copy, which a write that code makes to the caller's slice does not reach: it calls f at repro.go:10 before it reads the slice at repro.go:11")
}

// The same write under a SELF-referential constraint. The type argument there is the proxy, not the constraint, so no
// slice is widened and GO2CS2006 has nothing to say.
const selfReferentialSliceFuncValue = `package main

type Lesser[T any] interface{ Less(T) bool }

type item struct{ n int }

func (i *item) Less(o *item) bool { return i.n < o.n }

func swap[T Lesser[T]](xs []T) {
	if xs[1].Less(xs[0]) {
		xs[0], xs[1] = xs[1], xs[0]
	}
}

func main() {
	f := swap[*item]
	f([]*item{{2}, {1}})
}
`

// TestSelfReferentialFuncValueIsNoSliceWidening: the value of a self-referential instantiation is not reported as a
// widened slice. Its emission does not build (KnownIssues, "A generic function under a self-referential constraint does not build in some shapes"),
// so this pins the diagnostic and not a working conversion.
func TestSelfReferentialFuncValueIsNoSliceWidening(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": selfReferentialSliceFuncValue,
	})

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err != nil || strings.Contains(stderr, "GO2CS2006") {
		t.Fatalf("swap[*item] widens no slice, so GO2CS2006 must not name it (err %v)\nstderr:\n%s", err, stderr)
	}
}

// TestSliceWideningFuncValueReadOnlyConverts: the same func value of a read-only callee converts, and is the lambda.
func TestSliceWideningFuncValueReadOnlyConverts(t *testing.T) {
	dir := t.TempDir()

	readOnly := strings.Replace(sliceWideningFuncValueRepro, "ns[i], ns[j] = ns[j], ns[i]", "_, _ = ns[i].Error(), ns[j].Error()", 1)

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module example/repro\n\ngo 1.24\n",
		"repro.go": readOnly,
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
		t.Fatalf("a func value of a read-only callee must convert, got %v\nstderr:\n%s", err, stderr.String())
	} else if strings.Contains(stderr.String(), "GO2CS2006") {
		t.Fatalf("a func value of a read-only callee was refused\nstderr:\n%s", stderr.String())
	}

	emitted, err := os.ReadFile(filepath.Join(out, "repro.cs"))

	if err != nil {
		t.Fatal(err)
	}

	// One delegate per instantiation (golib GoFuncValue), named as Go names the function: a value's identity is Go's.
	if want := `var f = global::go.golib.GoFuncValue.Of<Action<slice<ж<item>>>>("example/repro.reverse[*example/repro.item]", [GoWrapper("reverse[...]")] (slice<ж<item>> ᴛ0) => reverse<failing>(builtin.widen<ж<item>, failing>(ᴛ0, elemᴛ0 => new itemжfailingᴛ1(elemᴛ0))));`; !bytes.Contains(emitted, []byte(want)) {
		t.Errorf("the func value is not the shared widening lambda; want %q in\n%s", want, emitted)
	}
}

// Every callee calls a method on N, so its clause is kept and the call copies the slice. A callee that calls none has
// its clause elided: N binds the box and nothing is copied (boxWrite and boxReverse are those rows).
// The prototype's 17 shapes (DESIGN-slice-widening-write-refusal.md, section 3), then one shape for each rule of that
// section the 17 leave uncovered. Every call site is on its own line, marked `shape:<name>`; copyIn's two arguments
// are two sites, one per parameter.
const sliceWideningShapeFixture = `package fx

import (
	"fmt"
	"slices"
	"sort"
)

type Named interface{ Name() string }

type item struct{ n string }

func (i *item) Name() string { return i.n }

func walk[N Named](ns []N) {
	for _, x := range ns {
		_ = x.Name()
	}
}

func reverse[N Named](ns []N) {
	for i, j := 0, len(ns)-1; i < j; i, j = i+1, j-1 {
		ns[i], ns[j] = ns[j], ns[i]
		_ = ns[i].Name()
	}
}

func first[N Named](ns []N) string {
	if len(ns) == 0 || ns == nil {
		return ""
	}
	return ns[0].Name()
}

func viaHelperRead[N Named](ns []N)  { walk(ns) }
func viaHelperWrite[N Named](ns []N) { reverse(ns) }
func appends[N Named](ns []N, x N)   { _ = x.Name(); ns = append(ns, x); _ = ns }
func copyIn[N Named](ns, src []N)    { _ = src[0].Name(); copy(ns, src) }
func copyOut[N Named](ns []N)        { _ = ns[0].Name(); dst := make([]N, len(ns)); copy(dst, ns) }
func slicesReverse[N Named](ns []N)  { _ = ns[0].Name(); slices.Reverse(ns) }
func sortSlice[N Named](ns []N) {
	sort.Slice(ns, func(i, j int) bool { return ns[i].Name() < ns[j].Name() })
}
func closureWrite[N Named](ns []N, x N) { _ = x.Name(); f := func() { ns[0] = x }; f() }
func aliasWrite[N Named](ns []N, x N)   { _ = x.Name(); y := ns; y[0] = x }
func returns[N Named](ns []N) []N       { _ = ns[0].Name(); return ns }
func addr[N Named](ns []N) *N           { _ = ns[0].Name(); return &ns[0] }
func recursive[N Named](ns []N, d int) {
	if d > 0 {
		_ = ns[0].Name()
		recursive(ns, d-1)
	}
}
func rangeSub[N Named](ns []N) {
	for _, x := range ns[1:] {
		_ = x.Name()
	}
}

func capNil[N Named](ns []N) bool    { _ = ns[0].Name(); return cap(ns) > 0 && nil != ns }
func zeroView[N Named](ns []N) []N   { _ = ns[0].Name(); return append(ns[:0:0], ns...) }
func spread[N Named](ns []N) []N     { _ = ns[0].Name(); var out []N; return append(out, ns...) }
func cloned[N Named](ns []N) []N     { _ = ns[0].Name(); return slices.Clone(ns) }
func lenOfReslice[N Named](ns []N) int { _ = ns[0].Name(); return len(ns[1:]) }
func selfReslice[N Named](ns []N) {
	for len(ns) > 0 {
		_ = ns[0].Name()
		ns = ns[1:]
	}
}
func rebind[N Named](ns []N, x N) int { _ = x.Name(); ns = []N{x}; return len(ns) }
func clears[N Named](ns []N)      { _ = ns[0].Name(); clear(ns) }
func printed[N Named](ns []N)     { _ = ns[0].Name(); fmt.Println(ns) }
func funcValue[N Named](ns []N)   { g := walk[N]; g(ns) }
func sent[N Named](ns []N)        { _ = ns[0].Name(); ch := make(chan []N, 1); ch <- ns }
func keptReslice[N Named](ns []N) []N { _ = ns[0].Name(); return ns[1:] }

// sortedBy keeps its clause, so N takes the non-self proxy and the slice projects to it, a copy the gate examines.
// boxWrite and boxReverse elide theirs, so N binds the box and the caller's slice is passed as it is, with nothing to
// refuse.
func sortedBy[N Named](ns []N, less func(a, b N) bool) {
	if less(ns[1], ns[0]) {
		ns[0], ns[1] = ns[1], ns[0]
	}
	_ = ns[0].Name()
}
func boxWrite[N Named](ns []N, x N) { ns[0] = x }
func boxReverse[N Named](ns []N)    { slices.Reverse(ns) }

func kept[N Named](ns []N) func() string      { return func() string { return ns[0].Name() } }
func keptSpread[N Named](ns ...N) func() string { return func() string { return ns[0].Name() } }
func spawns[N Named](ns []N)                   { go func() { _ = ns[0].Name() }() }
func spawnsCall[N Named](ns []N)               { go walk(ns) }
func invokedRead[N Named](ns []N)              { func() { _ = ns[0].Name() }() }
func deferredRead[N Named](ns []N)             { defer func() { _ = ns[0].Name() }() }
func names[N Named](ns ...N) {
	for _, n := range ns {
		_ = n.Name()
	}
}

type visitor interface{ Visit() }

func callbackRead[N Named](ns []N, f func()) string { f(); return ns[0].Name() }
func callbackLoop[N Named](ns []N, v visitor) {
	_ = ns[0].Name()
	for range ns {
		v.Visit()
	}
}
func callbackAfter[N Named](ns []N, f func()) { _ = ns[0].Name(); f() }
func callbackLoopRead[N Named](ns []N, v visitor) {
	for _, x := range ns {
		v.Visit()
		_ = x.Name()
	}
}

type opts struct{ F func() }
type concrete struct{}

func (concrete) Do() {}

var hook = func() {}

func helper() {}

func localFunc[N Named](ns []N, f func()) string      { g := f; g(); return ns[0].Name() }
func methodValue[N Named](ns []N, v visitor) string   { g := v.Visit; g(); return ns[0].Name() }
func parenCall[N Named](ns []N, f func()) string      { (f)(); return ns[0].Name() }
func fieldCall[N Named](ns []N, o opts) string        { o.F(); return ns[0].Name() }
func ptrFieldCall[N Named](ns []N, o *opts) string    { o.F(); return ns[0].Name() }
func mapFunc[N Named](ns []N, m map[string]func()) string { m["k"](); return ns[0].Name() }
func assertMethod[N Named](ns []N, v any) string      { v.(visitor).Visit(); return ns[0].Name() }
func methodExpr[N Named](ns []N, v visitor) string    { visitor.Visit(v); return ns[0].Name() }
func packageFunc[N Named](ns []N) string              { hook(); return ns[0].Name() }
func deferredCallback[N Named](ns []N, f func()) string { defer f(); return ns[0].Name() }
func spawnedCallback[N Named](ns []N, f func()) string  { go f(); return ns[0].Name() }
func typeParamFunc[N Named, F ~func()](ns []N, f F) string { f(); return ns[0].Name() }
func rangeFuncs[N Named](ns []N, fs []func()) string {
	for _, f := range fs {
		f()
	}
	return ns[0].Name()
}
func unusedClosure[N Named](ns []N, f func()) string { h := func() { f() }; _ = h; return ns[0].Name() }
func concreteMethod[N Named](ns []N, c concrete) string { c.Do(); return ns[0].Name() }
func declaredFunc[N Named](ns []N) string { helper(); return ns[0].Name() }
func argumentRead[N Named](ns []N, f func(string)) { f(ns[0].Name()) }
func elemMethodExpr[N Named](ns []N) {
	f := N.Name
	for _, x := range ns {
		_ = f(x)
	}
}
func elemMethodValue[N Named](ns []N, one N) string { g := one.Name; _ = g(); return ns[0].Name() }
func elemMethodMixed[N Named](ns []N, other func(N) string) {
	f := N.Name
	if other != nil {
		f = other
	}
	for _, x := range ns {
		_ = f(x)
	}
}
func elemMethodParam[N Named](ns []N, f func(N) string) {
	f = N.Name
	for _, x := range ns {
		_ = f(x)
	}
}
func sortCallback[N Named](ns []N, less func(a, b N) bool) {
	out := make([]int, len(ns))
	sort.Slice(out, func(i, j int) bool { return less(ns[i], ns[j]) && ns[i].Name() != "" })
}
type wrap struct{ visitor }

func promoted[N Named](ns []N, w wrap) string     { w.Visit(); return ns[0].Name() }
func promotedPtr[N Named](ns []N, w *wrap) string { w.Visit(); return ns[0].Name() }
func elemMethodRange[N Named](ns []N, fs []func() string) {
	f := ns[0].Name
	for _, f = range fs {
		_ = f()
	}
	_ = ns[1].Name()
}
func takeAddr[N Named](p *func(N) string) { _ = p }
func elemMethodAddr[N Named](ns []N) {
	f := N.Name
	takeAddr(&f)
	for _, x := range ns {
		_ = f(x)
	}
}
func elementTyped[N Named](first N, rest []N) string { return first.Name() + rest[0].Name() }

func sites(all, other []*item, one *item) {
	walk(all) // shape:walk
	reverse(all) // shape:reverse
	_ = first(all) // shape:first
	viaHelperRead(all) // shape:viaHelperRead
	viaHelperWrite(all) // shape:viaHelperWrite
	appends(all, one) // shape:appends
	copyIn(all, other) // shape:copyIn
	copyOut(all) // shape:copyOut
	slicesReverse(all) // shape:slicesReverse
	sortSlice(all) // shape:sortSlice
	closureWrite(all, one) // shape:closureWrite
	aliasWrite(all, one) // shape:aliasWrite
	_ = returns(all) // shape:returns
	_ = addr(all) // shape:addr
	recursive(all, 2) // shape:recursive
	rangeSub(all) // shape:rangeSub
	_ = capNil(all) // shape:capNil
	_ = zeroView(all) // shape:zeroView
	_ = spread(all) // shape:spread
	_ = cloned(all) // shape:cloned
	_ = lenOfReslice(all) // shape:lenOfReslice
	selfReslice(all) // shape:selfReslice
	_ = rebind(all, one) // shape:rebind
	clears(all) // shape:clears
	printed(all) // shape:printed
	funcValue(all) // shape:funcValue
	sent(all) // shape:sent
	_ = keptReslice(all) // shape:keptReslice
	sortedBy(all, func(a, b *item) bool { return a.n < b.n }) // shape:sortedBy
	boxWrite(all, one) // shape:boxWrite
	boxReverse(all) // shape:boxReverse
	_ = kept(all) // shape:kept
	_ = keptSpread(all...) // shape:keptSpread
	spawns(all) // shape:spawns
	spawnsCall(all) // shape:spawnsCall
	invokedRead(all) // shape:invokedRead
	deferredRead(all) // shape:deferredRead
	defer walk(all) // shape:deferred
	go walk(all) // shape:spawned
	defer names(all...) // shape:deferredSpread
	defer func() { walk(all) }() // shape:deferredClosure
	_ = callbackRead(all, func() {}) // shape:callbackRead
	callbackLoop(all, nil) // shape:callbackLoop
	callbackAfter(all, func() {}) // shape:callbackAfter
	callbackLoopRead(all, nil) // shape:callbackLoopRead
	_ = localFunc(all, nil) // shape:localFunc
	_ = methodValue(all, nil) // shape:methodValue
	_ = parenCall(all, nil) // shape:parenCall
	_ = fieldCall(all, opts{}) // shape:fieldCall
	_ = ptrFieldCall(all, nil) // shape:ptrFieldCall
	_ = mapFunc(all, nil) // shape:mapFunc
	_ = assertMethod(all, nil) // shape:assertMethod
	_ = methodExpr(all, nil) // shape:methodExpr
	_ = packageFunc(all) // shape:packageFunc
	_ = deferredCallback(all, nil) // shape:deferredCallback
	_ = spawnedCallback(all, nil) // shape:spawnedCallback
	_ = typeParamFunc(all, func() {}) // shape:typeParamFunc
	_ = rangeFuncs(all, nil) // shape:rangeFuncs
	_ = unusedClosure(all, nil) // shape:unusedClosure
	_ = concreteMethod(all, concrete{}) // shape:concreteMethod
	_ = declaredFunc(all) // shape:declaredFunc
	argumentRead(all, nil) // shape:argumentRead
	sortCallback(all, func(a, b *item) bool { return a.n < b.n }) // shape:sortCallback
	_ = promoted(all, wrap{}) // shape:promoted
	_ = promotedPtr(all, nil) // shape:promotedPtr
	elemMethodRange(all, nil) // shape:elemMethodRange
	elemMethodExpr(all) // shape:elemMethodExpr
	_ = elemMethodValue(all, one) // shape:elemMethodValue
	elemMethodMixed(all, nil) // shape:elemMethodMixed
	elemMethodParam(all, nil) // shape:elemMethodParam
	elemMethodAddr(all) // shape:elemMethodAddr
	_ = elementTyped(one, all) // shape:elementTyped
}
`

// sliceWideningShapes is each site's expected verdict: write is "" for a callee proven read-only, else a fragment of
// the write the refusal must name.
var sliceWideningShapes = []struct{ shape, arg, write string }{
	{"walk", "all", ""},
	{"reverse", "all", "an element is assigned at fx.go:"},
	{"first", "all", ""},
	{"viaHelperRead", "all", ""},
	{"viaHelperWrite", "all", "it is passed to reverse at fx.go:"},
	{"appends", "all", "it is append's destination at fx.go:"},
	{"copyIn", "all", "it is copy's destination at fx.go:"},
	{"copyIn", "other", ""},
	{"copyOut", "all", ""},
	{"slicesReverse", "all", "it is passed to slices.Reverse at fx.go:"},
	{"sortSlice", "all", "it is passed to sort.Slice at fx.go:"},
	{"closureWrite", "all", "an element is assigned at fx.go:"},
	{"aliasWrite", "all", "it is assigned to another variable at fx.go:"},
	{"returns", "all", "it is returned at fx.go:"},
	{"addr", "all", "an element's address is taken at fx.go:"},
	{"recursive", "all", ""},
	{"rangeSub", "all", ""},
	{"capNil", "all", ""},
	{"zeroView", "all", ""},
	{"spread", "all", ""},
	{"cloned", "all", ""},
	{"lenOfReslice", "all", ""},
	{"selfReslice", "all", ""},
	{"rebind", "all", ""},
	{"clears", "all", "it is passed to the builtin clear at fx.go:"},
	{"printed", "all", "it is passed in the variadic position of fmt.Println at fx.go:"},
	{"funcValue", "all", "it is passed to a call that is not a declared function at fx.go:"},
	{"sent", "all", "it is used where a read is not proven at fx.go:"},
	{"keptReslice", "all", "it is resliced and the reslice kept at fx.go:"},
	{"sortedBy", "all", "an element is assigned at fx.go:"},
	{"kept", "all", "it is captured by a closure at fx.go:"},
	{"keptSpread", "all", "it is captured by a closure at fx.go:"},
	{"spawns", "all", "it is used in a go statement at fx.go:"},
	{"spawnsCall", "all", "it is used in a go statement at fx.go:"},
	{"invokedRead", "all", ""},
	{"deferredRead", "all", ""},
	{"deferred", "all", "in a defer statement: the widened copy is made when the statement runs"},
	{"spawned", "all", "in a go statement: the widened copy is made when the statement runs"},
	{"deferredSpread", "all", "in a defer statement: the widened copy is made when the statement runs"},
	{"deferredClosure", "all", ""},
	{"callbackRead", "all", "it calls f at fx.go:"},
	{"callbackLoop", "all", ""},
	{"callbackAfter", "all", ""},
	{"callbackLoopRead", "all", "it calls v.Visit at fx.go:"},
	{"localFunc", "all", "it calls g at fx.go:"},
	{"methodValue", "all", "it calls g at fx.go:"},
	{"parenCall", "all", "it calls (f) at fx.go:"},
	{"fieldCall", "all", "it calls o.F at fx.go:"},
	{"ptrFieldCall", "all", "it calls o.F at fx.go:"},
	{"mapFunc", "all", `it calls m["k"] at fx.go:`},
	{"assertMethod", "all", "it calls v.(visitor).Visit at fx.go:"},
	{"methodExpr", "all", "it calls visitor.Visit at fx.go:"},
	{"packageFunc", "all", "it calls hook at fx.go:"},
	{"deferredCallback", "all", "it defers a call to f at fx.go:"},
	{"spawnedCallback", "all", "it starts f in a go statement at fx.go:"},
	{"typeParamFunc", "all", "it calls f at fx.go:"},
	{"rangeFuncs", "all", "it calls f at fx.go:"},
	{"unusedClosure", "all", ""},
	{"concreteMethod", "all", ""},
	{"declaredFunc", "all", ""},
	{"argumentRead", "all", ""},
	{"sortCallback", "all", "it is captured by a closure at fx.go:"},
	{"promoted", "all", "it calls w.Visit at fx.go:"},
	{"promotedPtr", "all", "it calls w.Visit at fx.go:"},
	{"elemMethodRange", "all", "it calls f at fx.go:"},
	{"elemMethodExpr", "all", ""},
	{"elemMethodValue", "all", ""},
	{"elemMethodMixed", "all", "it calls f at fx.go:"},
	{"elemMethodParam", "all", "it calls f at fx.go:"},
	{"elemMethodAddr", "all", "it calls f at fx.go:"},
	{"elementTyped", "all", ""},
}

// sliceWideningUnexamined is each site the gate must NOT examine: the call copies nothing there (the clause is
// elided, so N binds the box and the caller's slice is passed as it is).
var sliceWideningUnexamined = []struct{ shape, arg string }{
	{"boxWrite", "all"},
	{"boxReverse", "all"},
}

// TestSliceWideningVerdictPerShape: every shape's site is examined, each verdict is the expected one, and a refused
// site names its write. Flipping any one row's verdict turns this red on that shape (safety floor 13).
func TestSliceWideningVerdictPerShape(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/fx\n\ngo 1.24\n",
		"fx.go":  sliceWideningShapeFixture,
	})

	lines := map[string]int{}

	for i, line := range strings.Split(sliceWideningShapeFixture, "\n") {
		if at := strings.Index(line, "// shape:"); at >= 0 {
			lines[strings.TrimSpace(line[at+len("// shape:"):])] = i + 1
		}
	}

	type siteKey struct {
		line int
		arg  string
	}

	sites := map[siteKey]string{}

	for _, site := range sliceWideningSites(loadProductionForDir(t, dir)) {
		sites[siteKey{site.position.Line, site.arg}] = site.text
	}

	if len(sites) != len(sliceWideningShapes) {
		t.Errorf("%d sites examined, want %d (one per shape row)", len(sites), len(sliceWideningShapes))
	}

	for _, row := range sliceWideningShapes {
		line, ok := lines[row.shape]

		if !ok {
			t.Errorf("shape %s: no fixture line is marked shape:%s", row.shape, row.shape)
			continue
		}

		text, examined := sites[siteKey{line, row.arg}]

		switch {
		case !examined:
			t.Errorf("shape %s (%s): the site was not examined", row.shape, row.arg)
		case row.write == "" && text != "":
			t.Errorf("shape %s (%s): refused, want read-only:\n%s", row.shape, row.arg, text)
		case row.write != "" && text == "":
			t.Errorf("shape %s (%s): read-only, want refused naming %q", row.shape, row.arg, row.write)
		case row.write != "" && !strings.Contains(text, row.write):
			t.Errorf("shape %s (%s): the refusal does not name %q:\n%s", row.shape, row.arg, row.write, text)
		}
	}

	for _, row := range sliceWideningUnexamined {
		if line, ok := lines[row.shape]; !ok {
			t.Errorf("shape %s: no fixture line is marked shape:%s", row.shape, row.shape)
		} else if text, examined := sites[siteKey{line, row.arg}]; examined {
			t.Errorf("shape %s (%s): examined, but the call passes the caller's slice as it is: %q", row.shape, row.arg, text)
		}
	}
}

// The trigger-agreement fixture: read-only callees only, so the package converts, reached through every call form
// the converter treats differently (a local and a foreign callee, an explicit instantiation, a deferred closure, a go
// statement's closure, a closure). A call a defer or go statement runs directly is refused (its copy is made when the
// statement runs and read later), so those forms reach the widening through a closure, which widens when it runs.
var sliceWideningAgreementFixture = map[string]string{
	"go.mod": "module example/agree\n\ngo 1.24\n",
	"a/a.go": `package a

type Failing = interface{ Error() string }

func Walk[N Failing](ns []N) {
	for _, x := range ns {
		_ = x.Error()
	}
}
`,
	"agree.go": `package agree

import "example/agree/a"

type item struct{ n string }

func (i *item) Error() string { return i.n }

type failing = interface{ Error() string }

func walk[N failing](ns []N) int {
	n := 0
	for range ns {
		n++
	}
	return n
}

func calls(all []*item) {
	_ = walk(all)
	a.Walk(all)
	_ = walk[*item](all)
	defer func() { a.Walk(all) }()
	go func() { a.Walk(all) }()
	func() { _ = walk(all) }()
}
`,
}

// TestSliceWideningGateExaminesEveryWidenedArgument: every argument the emitter widens element-wise is one the gate
// examined. The emitter's widenings are counted in the converted output; the gate's examined sites come from the
// same load. The emitter widens a subset of the trigger's sites (it also needs the pair's adapter), and on this
// fixture the two counts are equal.
func TestSliceWideningGateExaminesEveryWidenedArgument(t *testing.T) {
	dir := t.TempDir()
	writeModuleFiles(t, dir, sliceWideningAgreementFixture)

	examined := sliceWideningSites(loadProductionForDir(t, dir))

	for _, site := range examined {
		if site.text != "" {
			t.Fatalf("the agreement fixture must convert, but %s was refused: %s", site.position, site.text)
		}
	}

	out := t.TempDir()
	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, out)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	emitted, err := os.ReadFile(filepath.Join(out, "agree.cs"))

	if err != nil {
		t.Fatal(err)
	}

	widened := strings.Count(string(emitted), "widen<")

	if widened == 0 || widened != len(examined) {
		t.Fatalf("the emitter widened %d argument(s) and the gate examined %d; every widened argument must be examined\n%s",
			widened, len(examined), emitted)
	}
}

// TestRecurseSkipsASliceWideningRefusal: under -recurse a package refused with GO2CS2006 is skipped like any other
// pre-emission refusal (recurseRefusal.go): it gets no project, the rest of the module converts, and the run ends
// nonzero naming it with its code.
func TestRecurseSkipsASliceWideningRefusal(t *testing.T) {
	module := t.TempDir()

	writeModuleFiles(t, module, map[string]string{
		"go.mod":             "module example.com/rw\n\ngo 1.24\n",
		"main.go":            "package main\n\nimport (\n\t\"example.com/rw/other\"\n\t\"example.com/rw/refused\"\n)\n\nfunc main() {\n\tother.Hello()\n\trefused.Run()\n}\n",
		"refused/refused.go": strings.Replace(strings.Replace(sliceWideningCallbackRepro, "package main", "package refused", 1), "func main() {", "func Run() {", 1),
		"other/other.go":     "package other\n\nimport \"fmt\"\n\nfunc Hello() { fmt.Println(\"hello\") }\n",
	})

	out := t.TempDir()
	output, exit := runCLIExit(t, module, "-recurse", "-go2cspath", t.TempDir(), ".", out)

	if exit == 0 {
		t.Errorf("exit 0; want nonzero, since a package was refused\n%s", output)
	}

	root := filepath.Join(out, "src", "example.com", "rw")

	if !hasProject(t, filepath.Join(root, "other")) {
		t.Errorf("other/ has no project; want it converted even though refused/ was refused\n%s", output)
	}

	if hasProject(t, filepath.Join(root, "refused")) {
		t.Errorf("refused/ has a project; want none, since it was refused")
	}

	for _, want := range []string{"error GO2CS2006", "  example.com/rw/refused  GO2CS2006"} {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q\n%s", want, output)
		}
	}
}
