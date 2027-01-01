// linknameForward_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ritchiecarroll/hashset"
)

// TestRecurseLinknameForwarder guards the cross-package //go:linkname forwarder: a bodyless function
// carrying `//go:linkname <local> <pkg>.<func>` must convert to a forwarder BODY that calls the
// target (bridging num:uintptr types through uintptr), not a throwing `partial` stub. This is how
// golang.org/x/sys/windows's LazyDLL/LazyProc reach syscall.loadlibrary/getprocaddress; a stub there
// left DLL loading dead. The fixture mirrors that exact shape (a *uint16 pass-through parameter and
// two num:uintptr results). Transpile-only: the emitted C# references syscall (which the fixture does
// not import), so it is asserted as text, never compiled.
func TestRecurseLinknameForwarder(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnapp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport _ \"unsafe\"\n\ntype Handle uintptr\ntype Errno uintptr\n\n"+
			"//go:linkname fwd syscall.loadlibrary\nfunc fwd(filename *uint16) (handle Handle, err Errno)\n\n"+
			"//go:linkname notfwd runtime.reflectcall\nfunc notfwd(x uintptr)\n\n"+
			"func main() {\n\t_, _ = fwd(nil)\n\tnotfwd(0)\n}\n")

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnapp", "main.cs"))

	// The forwarder BODY calls the WHITELISTED linkname target with the parameter passed through.
	// Fully qualified: a linkname forwarder's file need not IMPORT the target's package (that is
	// the whole point of //go:linkname), so no using alias exists to bind a short spelling — the
	// r35-time tzdata forwarder made this the emission rule for never-imported target packages.
	if !strings.Contains(mainCs, "go.syscall_package.loadlibrary(filename)") {
		t.Errorf("linkname forwarder body missing its target call (emitted a stub?):\n%s", mainCs)
	}

	// A NON-whitelisted target (an unimplemented runtime intrinsic — there is no C# runtime.reflectcall)
	// must NOT be forwarded; it stays a bodyless stub so the package still compiles.
	if strings.Contains(mainCs, "runtime.reflectcall") {
		t.Errorf("non-whitelisted linkname target runtime.reflectcall was forwarded (should stay a stub):\n%s", mainCs)
	}

	// Both num:uintptr results are bridged back through uintptr to the local result types.
	if !strings.Contains(mainCs, "(Handle)(uintptr)") || !strings.Contains(mainCs, "(Errno)(uintptr)") {
		t.Errorf("linkname forwarder missing the uintptr result bridge:\n%s", mainCs)
	}

	// It must NOT be emitted as a bodyless `partial` stub (the pre-fix behavior).
	if strings.Contains(mainCs, "fwd(ж<uint16> filename);") {
		t.Errorf("linkname func emitted as a bodyless partial stub, not a forwarder:\n%s", mainCs)
	}

	// The forwarder is not a Go frame: Go binds the pull to the target's symbol, so no frame of the
	// puller exists. It is a partial method marked `/*linkname*/`, whose generated declaring part carries
	// [StackTraceHidden], which runtime.Callers skips (managed_impl.cs, isGoSourceFrame) and
	// Exception.StackTrace omits (docs/PLAN-marker-comment-parity.md, section 11). Converted code carries
	// no attribute.
	if !strings.Contains(mainCs, linknameMarker+" public static partial (Handle handle, Errno err) fwd(") &&
		!strings.Contains(mainCs, linknameMarker+" internal static partial (Handle handle, Errno err) fwd(") {
		t.Errorf("linkname forwarder is not a partial method marked %s:\n%s", linknameMarker, mainCs)
	}

	if strings.Contains(mainCs, "StackTraceHidden") {
		t.Errorf("converted code carries [StackTraceHidden]; the forwarder's generated declaring part carries it:\n%s", mainCs)
	}
}

// TestRecurseLinknameBridgeShape holds the bridge forward to the one pull shape its bridge answers
// (linknameForwardBridgeShapes). Go accepts any signature for a pull, and a puller of reflect.typedmemmove may declare
// a typed first parameter; forwarding that pull to reflect.GoLinknameTypedmemmove(unsafe.Pointer, ...) would not
// compile (nothing converts a ж<T> to unsafe.Pointer), where the bodyless partial compiles and throws only if called.
// The fixture pulls the symbol twice: reflect2's all-unsafe.Pointer shape forwards, the typed shape (P3's probe,
// C45 TYPEDMEMMOVE-FORWARD review) does not. Transpile-only, asserted as text.
func TestRecurseLinknameBridgeShape(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnbridge\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport \"unsafe\"\n\ntype rtype struct{ size uintptr }\n\n"+
			"//go:linkname tmWords reflect.typedmemmove\nfunc tmWords(rtype unsafe.Pointer, dst, src unsafe.Pointer)\n\n"+
			"//go:linkname tmTyped reflect.typedmemmove\nfunc tmTyped(t *rtype, dst, src unsafe.Pointer)\n\n"+
			"func main() {\n\ttmWords(nil, nil, nil)\n\ttmTyped(nil, nil, nil)\n}\n")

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnbridge", "main.cs"))

	if got := strings.Count(mainCs, "go.reflect_package.GoLinknameTypedmemmove("); got != 1 {
		t.Errorf("want exactly one forward to the bridge (the all-unsafe.Pointer pull), got %d:\n%s", got, mainCs)
	}

	if !strings.Contains(mainCs, "go.reflect_package.GoLinknameTypedmemmove(rtype, dst, src)") {
		t.Errorf("the all-unsafe.Pointer pull does not forward to the bridge:\n%s", mainCs)
	}

	if !regexp.MustCompile(`static partial void tmTyped\(ж<rtype> t, @unsafe\.Pointer dst, @unsafe\.Pointer src\);`).MatchString(mainCs) {
		t.Errorf("the typed pull is not left the bodyless partial:\n%s", mainCs)
	}
}

// TestRecurseLinknameRuntimeBridges holds the runtime functions published modules pull by name (ristretto's memhash and
// clock, pebble's mallocgc) to their bridges, and a pull of another shape (a typed mallocgc, sonic's) to the partial.
// Transpile-only, asserted as text.
func TestRecurseLinknameRuntimeBridges(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnruntime\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport \"unsafe\"\n\ntype rtype struct{ size uintptr }\n\n"+
			"//go:linkname nanos runtime.nanotime\nfunc nanos() int64\n\n"+
			"//go:noescape\n//go:linkname memhash runtime.memhash\nfunc memhash(p unsafe.Pointer, h, s uintptr) uintptr\n\n"+
			"//go:linkname mallocgc runtime.mallocgc\nfunc mallocgc(size uintptr, typ unsafe.Pointer, needzero bool) unsafe.Pointer\n\n"+
			"//go:linkname mallocTyped runtime.mallocgc\nfunc mallocTyped(size uintptr, typ *rtype, needzero bool) unsafe.Pointer\n\n"+
			"//go:linkname throw runtime.throw\nfunc throw(s string)\n\n"+
			"//go:linkname typehash runtime.typehash\nfunc typehash(t uintptr, p unsafe.Pointer, h uintptr) uintptr\n\n"+
			"//go:linkname auxv runtime.getAuxv\nfunc auxv() []uintptr\n\n"+
			"func main() {\n\t_ = typehash(0, nil, 0)\n\t_ = nanos()\n\t_ = auxv()\n\t_ = memhash(nil, 0, 0)\n\t_ = mallocgc(0, nil, false)\n\t_ = mallocTyped(0, nil, false)\n\tthrow(\"\")\n}\n")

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnruntime", "main.cs"))

	for _, call := range []string{
		"go.runtime_package.GoLinknameNanotime()",
		"go.runtime_package.GoLinknameGetAuxv()",
		"go.runtime_package.GoLinknameMemhash(p, (uintptr)h, (uintptr)s)",
		"go.runtime_package.GoLinknameMallocgc((uintptr)size, typ, needzero)",
		"go.runtime_package.GoLinknameThrow(s)",
		"go.runtime_package.GoLinknameTypehash((uintptr)t, p, (uintptr)h)",
	} {
		if got := strings.Count(mainCs, call); got != 1 {
			t.Errorf("want exactly one forward %s, got %d:\n%s", call, got, mainCs)
		}
	}

	if !regexp.MustCompile(`static partial @unsafe\.Pointer mallocTyped\(uintptr size, ж<rtype> typ, bool needzero\);`).MatchString(mainCs) {
		t.Errorf("the typed mallocgc pull is not left the bodyless partial:\n%s", mainCs)
	}
}

// TestLinknameForwardOwnBodiesHoldTheirBody holds each linknameForwardOwnBodies entry to its reason: the row is a
// forward row, and the pulling package's hand-owned companion declares the body on every target, or in a file for all.
func TestLinknameForwardOwnBodiesHoldTheirBody(t *testing.T) {
	for target, pullers := range linknameForwardOwnBodies {
		if !linknameForwardTargets[target] {
			t.Errorf("linknameForwardOwnBodies entry %q has no linknameForwardTargets row, so there is no forward to withhold", target)
		}

		for pkgPath, symbol := range pullers {
			dir := filepath.Join(repoRootFromPackageDir(t), "src", "core", filepath.FromSlash(pkgPath))
			body := regexp.MustCompile(`static partial [^(\n;]*\b` + regexp.QuoteMeta(symbol) + `\([^;\n]*\)\s*(=>|\{|$)`)

			declaredIn := func(folder string) bool {
				files, _ := filepath.Glob(filepath.Join(folder, "*_impl.cs"))

				for _, file := range files {
					if content, err := os.ReadFile(file); err == nil && body.Match(content) {
						return true
					}
				}

				return false
			}

			if declaredIn(dir) || declaredIn(filepath.Join(dir, "windows")) && declaredIn(filepath.Join(dir, "linux")) && declaredIn(filepath.Join(dir, "darwin")) {
				continue
			}

			t.Errorf("linknameForwardOwnBodies entry %q in %s: no hand-owned companion declares a body for %s, so the pull it withholds is a throwing stub", target, pkgPath, symbol)
		}
	}
}

// TestPackageFuncAccessKeepsABridgedTargetsGoAccess pins the bridged exception in packageFuncAccess: a forward row's
// target is widened to public on its handle so the puller's forwarder can call it, but a bridged row's forwarder calls
// the bridge and never the target. reflect.mapassign has a Go body and a handle, and stays internal; a forward row
// with no bridge (syscall.utimensat, under linknameForwardHandleElsewhere) is still widened.
func TestPackageFuncAccessKeepsABridgedTargetsGoAccess(t *testing.T) {
	savedPath, savedHandles := currentPackagePath, linknameHandles
	defer func() { currentPackagePath, linknameHandles = savedPath, savedHandles }()

	linknameHandles = hashset.NewHashSet([]string{"mapassign"})
	currentPackagePath = "reflect"

	if got := packageFuncAccess("mapassign", true); got == "public" {
		t.Errorf("reflect.mapassign: access %q; a bridged row's target is never called by its forwarder, so it keeps its Go access", got)
	}

	currentPackagePath = "syscall"

	if got := packageFuncAccess("utimensat", true); got != "public" {
		t.Errorf("syscall.utimensat: access %q, want public (a forward row with no bridge is still widened)", got)
	}
}

// TestRecurseLinknameMapBridgeShapes holds the map and allocation bridge forwards (T36 MAP-FORWARDS) to the shapes
// their bridges answer: a result (makemap, mapaccess, unsafe_New) is returned from the bridge, and an iterator whose
// first two fields are unsafe.Pointer words passes the box and a ref to each word, in the puller's own field names.
// A slice header passed by value (typedslicecopy) passes its Data and Len, in the puller's own field names too.
// reflect2's typelinks2 pull, whose two results are slices, takes both from the typelinks bridge. A pull of another
// shape stays the bodyless partial: an iterator whose second field is not an unsafe.Pointer, a mapaccess whose key is
// typed, a typelinks pull whose offsets are one level of slice short, and a typedslicecopy pull whose headers have no Cap.
// Transpile-only, asserted as text.
func TestRecurseLinknameMapBridgeShapes(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnmap\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport \"unsafe\"\n\n"+
			"type hiter struct {\n\tk unsafe.Pointer\n\tv unsafe.Pointer\n\tt unsafe.Pointer\n}\n\n"+
			"type badIter struct {\n\tk unsafe.Pointer\n\tn int\n}\n\n"+
			"//go:linkname mapiterinit reflect.mapiterinit\nfunc mapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)\n\n"+
			"//go:linkname mapiternext reflect.mapiternext\nfunc mapiternext(it *hiter)\n\n"+
			"//go:linkname badNext reflect.mapiternext\nfunc badNext(it *badIter)\n\n"+
			"//go:linkname makemap reflect.makemap\nfunc makemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)\n\n"+
			"//go:linkname mapassign reflect.mapassign\nfunc mapassign(rtype unsafe.Pointer, m unsafe.Pointer, key, val unsafe.Pointer)\n\n"+
			"//go:linkname mapaccess reflect.mapaccess\nfunc mapaccess(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer) (val unsafe.Pointer)\n\n"+
			"//go:linkname typedAccess reflect.mapaccess\nfunc typedAccess(rtype unsafe.Pointer, m unsafe.Pointer, key *string) (val unsafe.Pointer)\n\n"+
			"//go:linkname unsafe_New reflect.unsafe_New\nfunc unsafe_New(rtype unsafe.Pointer) unsafe.Pointer\n\n"+
			"type header struct {\n\tdata unsafe.Pointer\n\tn int\n\tc int\n}\n\n"+
			"type shortHeader struct {\n\tdata unsafe.Pointer\n\tn int\n}\n\n"+
			"//go:linkname unsafe_NewArray reflect.unsafe_NewArray\nfunc unsafe_NewArray(rtype unsafe.Pointer, length int) unsafe.Pointer\n\n"+
			"//go:linkname typedslicecopy reflect.typedslicecopy\nfunc typedslicecopy(elemType unsafe.Pointer, dst, src header) int\n\n"+
			"//go:linkname shortCopy reflect.typedslicecopy\nfunc shortCopy(elemType unsafe.Pointer, dst, src shortHeader) int\n\n"+
			"//go:linkname typelinks2 reflect.typelinks\nfunc typelinks2() (sections []unsafe.Pointer, offset [][]int32)\n\n"+
			"//go:linkname flatLinks reflect.typelinks\nfunc flatLinks() (sections []unsafe.Pointer, offset []int32)\n\n"+
			"func main() {\n\tit := new(hiter)\n\tmapiterinit(nil, nil, it)\n\tmapiternext(it)\n\tbadNext(nil)\n"+
			"\tm := makemap(nil, 0)\n\tmapassign(nil, m, nil, nil)\n\t_ = mapaccess(nil, m, nil)\n\t_ = typedAccess(nil, m, nil)\n\t_ = unsafe_New(nil)\n"+
			"\t_, _ = typelinks2()\n\t_, _ = flatLinks()\n"+
			"\t_ = unsafe_NewArray(nil, 0)\n\t_ = typedslicecopy(nil, header{}, header{})\n\t_ = shortCopy(nil, shortHeader{}, shortHeader{})\n}\n")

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnmap", "main.cs"))

	for _, want := range []string{
		"go.reflect_package.GoLinknameMapiterinit(rtype, m, it, ref it.Value.k, ref it.Value.v);",
		"go.reflect_package.GoLinknameMapiternext(it, ref it.Value.k, ref it.Value.v);",
		"return go.reflect_package.GoLinknameMakemap(rtype, cap);",
		"go.reflect_package.GoLinknameMapassign(rtype, m, key, val);",
		"return go.reflect_package.GoLinknameMapaccess(rtype, m, key);",
		"return go.reflect_package.GoLinknameUnsafeNew(rtype);",
		"= go.reflect_package.GoLinknameTypelinks();",
		"return go.reflect_package.GoLinknameUnsafeNewArray(rtype, length);",
		"return go.reflect_package.GoLinknameTypedslicecopy(elemType, dst.data, dst.n, src.data, src.n);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing forward %q:\n%s", want, mainCs)
		}
	}

	if got := strings.Count(mainCs, "GoLinknameMapiternext("); got != 1 {
		t.Errorf("want one mapiternext forward (the badIter pull's second field is no unsafe.Pointer), got %d:\n%s", got, mainCs)
	}

	if got := strings.Count(mainCs, "GoLinknameMapaccess("); got != 1 {
		t.Errorf("want one mapaccess forward (the typed-key pull has another shape), got %d:\n%s", got, mainCs)
	}

	if got := strings.Count(mainCs, "GoLinknameTypelinks("); got != 1 {
		t.Errorf("want one typelinks forward (the flatLinks pull's offsets are []int32, not [][]int32), got %d:\n%s", got, mainCs)
	}

	for _, partial := range []string{`static partial void badNext\(ж<badIter> it\);`, `static partial @unsafe\.Pointer /\*val\*/ typedAccess\(`, `static partial \([^)]*\) flatLinks\(\);`, `static partial nint shortCopy\(`} {
		if !regexp.MustCompile(partial).MatchString(mainCs) {
			t.Errorf("a pull of another shape is not left the bodyless partial (%s):\n%s", partial, mainCs)
		}
	}
}

// TestRecurseLinknameAuxiliaryVector holds the forward of golang.org/x/sys's pull of runtime.getAuxv (cpu/runtime_auxv_go121.go and
// unix/auxv.go, both of this shape): it was a throwing stub, so unix.Auxv ended every converted program that called it.
func TestRecurseLinknameAuxiliaryVector(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnauxv\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport _ \"unsafe\"\n\n"+
			"//go:linkname runtime_getAuxv runtime.getAuxv\nfunc runtime_getAuxv() []uintptr\n\n"+
			"func main() {\n\t_ = runtime_getAuxv()\n}\n")

	goRoot := build.Default.GOROOT
	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnauxv", "main.cs"))

	if want := "return go.runtime_package.GoLinknameGetAuxv();"; strings.Count(mainCs, want) != 1 {
		t.Errorf("want one forward %q:\n%s", want, mainCs)
	}
}

// TestRecurseLinknameSocketOptionShapes holds the socket option forwards to golang.org/x/net's two declarations
// (internal/socket/sys_unix.go): a *uint32 length for getsockopt, a uintptr length for setsockopt, an error result.
// A pull whose length is a *int32, and one that answers a bool, stay bodyless partials.
func TestRecurseLinknameSocketOptionShapes(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnsock\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport \"unsafe\"\n\n"+
			"//go:linkname getOption syscall.getsockopt\nfunc getOption(s, level, name int, val unsafe.Pointer, vallen *uint32) error\n\n"+
			"//go:linkname setOption syscall.setsockopt\nfunc setOption(s, level, name int, val unsafe.Pointer, vallen uintptr) error\n\n"+
			"//go:linkname signedGet syscall.getsockopt\nfunc signedGet(s, level, name int, val unsafe.Pointer, vallen *int32) error\n\n"+
			"//go:linkname boolSet syscall.setsockopt\nfunc boolSet(s, level, name int, val unsafe.Pointer, vallen uintptr) bool\n\n"+
			"func main() {\n\t_ = getOption(0, 0, 0, nil, nil)\n\t_ = setOption(0, 0, 0, nil, 0)\n\t_ = signedGet(0, 0, 0, nil, nil)\n\t_ = boolSet(0, 0, 0, nil, 0)\n}\n")

	goRoot := build.Default.GOROOT
	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnsock", "main.cs"))

	for _, want := range []string{
		"return go.syscall_package.GoLinknameGetsockopt(s, level, name, val, vallen);",
		"return go.syscall_package.GoLinknameSetsockopt(s, level, name, val, (uintptr)vallen);",
	} {
		if got := strings.Count(mainCs, want); got != 1 {
			t.Errorf("want one forward %q, got %d:\n%s", want, got, mainCs)
		}
	}

	for _, name := range []string{"signedGet", "boolSet"} {
		if !regexp.MustCompile(`static partial [^\n]*\b` + name + `\([^\n]*\);`).MatchString(mainCs) {
			t.Errorf("a pull of another shape is not left the bodyless partial (%s):\n%s", name, mainCs)
		}
	}
}

// TestLinknameMarkerIsTheOnlyForwarderSignal holds section 11 row 6 with comments carried: Go's own //go:linkname line
// is carried above a pull forwarder AND above a bodied function the converter makes a no-inline carrier (runtime's
// mutexevent shape: a push on a function that reads runtime.Caller), so only the `/*linkname*/` marker may tell them
// apart. The forwarder carries it; the carrier is `partial` with no marker, which go2cs-gen reads as no-inline.
func TestLinknameMarkerIsTheOnlyForwarderSignal(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/lnmark\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport (\n\t\"runtime\"\n\t_ \"unsafe\"\n)\n\ntype Handle uintptr\ntype Errno uintptr\n\n"+
			"//go:linkname fwd syscall.loadlibrary\nfunc fwd(filename *uint16) (handle Handle, err Errno)\n\n"+
			"//go:linkname pushed example.com/other.pushed\nfunc pushed() string {\n\t_, file, _, _ := runtime.Caller(0)\n\treturn file\n}\n\n"+
			"func main() {\n\t_, _ = fwd(nil)\n\t_ = pushed()\n}\n")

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
		includeComments:     true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "lnmark", "main.cs")), "\r\n", "\n")

	if !strings.Contains(mainCs, "//go:linkname fwd syscall.loadlibrary\n"+linknameMarker+" internal static partial (Handle handle, Errno err) fwd(") {
		t.Errorf("the pull forwarder must carry Go's line AND the marker:\n%s", mainCs)
	}

	if !strings.Contains(mainCs, "//go:linkname pushed example.com/other.pushed\ninternal static partial @string pushed() {") {
		t.Errorf("the no-inline carrier under Go's line must be `partial` with no marker:\n%s", mainCs)
	}

	if got := strings.Count(mainCs, linknameMarker); got != 1 {
		t.Errorf("got %d %s, want 1 (the forwarder only):\n%s", got, linknameMarker, mainCs)
	}
}

// TestRecurseLinknameForwardDefinition guards the forward rows whose Go symbol is DEFINED UNDER
// ANOTHER NAME (linknameForwardDefinitions) -- time's shape: `//go:linkname legacyAbsClock
// time.absClock` gives the symbol time.absClock its body in a func named legacyAbsClock, and
// time_test pulls the symbol by the name the definition gives it, not by the func's own name. The
// C# class has no member called absClock, so a forwarder spelled from the symbol calls nothing.
//
// Four properties, one per fixture row:
//
//   - a symbol with a FREE-FUNCTION name forwards to the definition's C# name;
//   - a symbol with a METHOD-SHAPED name (time.Time.abs, pkg.T.abs) forwards to the definition too,
//     and resolves the definition's PACKAGE -- splitting the symbol at its last dot names a package
//     "pkg.T" that does not exist;
//   - each definition is emitted `public`, because the forwarder calls it from another assembly and
//     its Go name is unexported;
//   - a forward row with NO definition row still forwards to the symbol's own name, and a func in
//     the defining package that no row names keeps its Go accessibility -- the definitions map is
//     consulted for its own rows only.
//
// The registries are keyed by stdlib import paths, so the fixture's rows are injected for the
// duration of the test rather than parked in production. Transpile-only: the emitted C# is asserted
// as text, never compiled.
//
// RED PROOF: drop the linknameForwardDefinitions lookup from funcLinknameForward, or the
// linknameForwardDefinitionSources arm from packageFuncAccess -- the first two or the third
// assertion group goes red respectively.
func TestRecurseLinknameForwardDefinition(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	const (
		pullerPath = "example.com/lnfwd"
		defPath    = "example.com/lnfwd/def"
	)

	targets := []string{defPath + ".T.abs", defPath + ".clock", defPath + ".plainTarget"}

	definitions := map[string]string{
		defPath + ".T.abs": defPath + ".legacyTAbs",
		defPath + ".clock": defPath + ".legacyClock",
	}

	for _, target := range targets {
		linknameForwardTargets[target] = true
	}

	for target, definition := range definitions {
		linknameForwardDefinitions[target] = definition
		linknameForwardDefinitionSources[definition] = true
	}

	defer func() {
		for _, target := range targets {
			delete(linknameForwardTargets, target)
		}

		for target, definition := range definitions {
			delete(linknameForwardDefinitions, target)
			delete(linknameForwardDefinitionSources, definition)
		}
	}()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module "+pullerPath+"\n\ngo 1.23\n")

	// The PULLING side -- time_test's shape: bodyless funcs under two-arg directives naming the
	// symbols, one of them method-shaped.
	writeModuleFile(t, filepath.Join(appDir, "main.go"),
		"package main\n\nimport (\n\t_ \"unsafe\"\n\n\t\""+defPath+"\"\n)\n\n"+
			"//go:linkname tAbs "+defPath+".T.abs\nfunc tAbs(def.T) uint64\n\n"+
			"//go:linkname clock "+defPath+".clock\nfunc clock(uint64) (hour, min int)\n\n"+
			"//go:linkname plain "+defPath+".plainTarget\nfunc plain() int\n\n"+
			"func main() {\n\th, m := clock(tAbs(def.New(1)))\n\tprintln(h, m, plain(), def.Use())\n}\n")

	// The DEFINING side -- time's shape: each symbol's body lives in a func of another name under a
	// two-arg directive naming the defining package's own symbol. plainTarget is the control: an
	// ordinary handle-opened target whose func name IS the symbol.
	writeModuleFile(t, filepath.Join(appDir, "def", "def.go"),
		"package def\n\nimport _ \"unsafe\"\n\ntype T struct{ n uint64 }\n\n"+
			"func New(n uint64) T { return T{n} }\n\n"+
			"//go:linkname legacyTAbs "+defPath+".T.abs\nfunc legacyTAbs(t T) uint64 { return t.n + 1 }\n\n"+
			"//go:linkname legacyClock "+defPath+".clock\nfunc legacyClock(abs uint64) (hour, min int) { return int(abs), int(abs) + 1 }\n\n"+
			"//go:linkname plainTarget\nfunc plainTarget() int { return 7 }\n\n"+
			"func untouched() int { return 0 }\n\n"+
			"func Use() int { return untouched() }\n")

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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	outRoot := filepath.Join(options.go2csPath, "src", "example.com", "lnfwd")
	mainCs := readGenerated(t, filepath.Join(outRoot, "main.cs"))
	defCs := readGenerated(t, filepath.Join(outRoot, "def", "def.cs"))

	// The free-function symbol forwards to its definition, not to a member named after the symbol.
	if !strings.Contains(mainCs, ".legacyClock(") {
		t.Errorf("clock did not forward to its definition legacyClock:\n%s", mainCs)
	}

	if strings.Contains(mainCs, ".clock(") {
		t.Errorf("clock forwarded to a member named after the SYMBOL, which the defining class does not have (CS0117):\n%s", mainCs)
	}

	// The method-shaped symbol forwards to its definition in the defining PACKAGE.
	if !strings.Contains(mainCs, ".legacyTAbs(") {
		t.Errorf("tAbs did not forward to its definition legacyTAbs:\n%s", mainCs)
	}

	if strings.Contains(mainCs, ".abs(") || strings.Contains(mainCs, "T_package") {
		t.Errorf("tAbs was routed by splitting the method-shaped symbol at its last dot:\n%s", mainCs)
	}

	if regexp.MustCompile(`static partial [^{\n]*\);`).MatchString(mainCs) {
		t.Errorf("a pull is still a bodyless partial stub (PartialStubGenerator throws on the first call):\n%s", mainCs)
	}

	// The control row: no definition row, so the forwarder spells the symbol's own name.
	if !strings.Contains(mainCs, ".plainTarget()") {
		t.Errorf("a forward row with no definition row stopped forwarding to its own symbol:\n%s", mainCs)
	}

	// Each definition is public: the forwarder reaches it across an assembly boundary.
	if !strings.Contains(defCs, "public static uint64 legacyTAbs(") {
		t.Errorf("definition legacyTAbs not publicized for the cross-assembly forwarder:\n%s", defCs)
	}

	if !strings.Contains(defCs, "public static (nint hour, nint min) legacyClock(") {
		t.Errorf("definition legacyClock not publicized for the cross-assembly forwarder:\n%s", defCs)
	}

	// The widening is bounded by the rows: a func no row names keeps its Go accessibility.
	if !strings.Contains(defCs, "internal static nint untouched(") {
		t.Errorf("an unnamed func in the defining package lost its Go accessibility: the definition access rule widens more than its rows:\n%s", defCs)
	}
}

// TestAGoLinknameCommentIsNeverTheMarker holds the marker's safety rule (docs/PLAN-marker-comment-parity.md, 6): a Go block
// comment that opens the way the forwarder marker does is carried with a space after its `/*`, so go2cs-gen never reads it.
func TestAGoLinknameCommentIsNeverTheMarker(t *testing.T) {
	for carried, want := range map[string]string{
		linknameMarker:          "/* linkname*/",
		"/*linkname: a note */": "/* linkname: a note */",
		"/* linkname*/":         "/* linkname*/",
		"// linkname":           "// linkname",
	} {
		if got := carriedComment(carried); got != want {
			t.Errorf("carriedComment(%q) = %q, want %q", carried, got, want)
		}
	}
}
