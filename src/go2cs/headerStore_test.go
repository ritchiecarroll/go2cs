// headerStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the converter half of a store through a slice's, string's or interface's header (headerStore.go): each such store is
// emitted through golib's committing HeaderStore or through the generated field property, whatever pointer it goes
// through, and a store that is not one keeps its emission. The runtime half is the behavioral rows HeaderStoreCommits and
// ReflectSliceLinknamePull.

package main

import (
	"bytes"
	"go/build"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestSliceAndStringHeaderStoresCommit(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertHeaderStoreFixture(t, `package main

import (
	"reflect"
	"unsafe"
)

type sliceHeader struct {
	Data     unsafe.Pointer
	Len, Cap int
}

// Not a header: the pointer second, a typed pointer, and a word too many.
type reversed struct {
	Len  int
	Data unsafe.Pointer
}
type typed struct {
	Data     *byte
	Len, Cap int
}
type four struct {
	Data       unsafe.Pointer
	Len, Cap, N int
}

type headerPointer *sliceHeader
type embedded struct{ *sliceHeader }
type valueEmbed struct{ sliceHeader }
type viewedEmbed struct {
	id int
	sliceHeader
}

// A header that is a field of a struct: laid over other memory, and not.
type viewed struct {
	id int
	h  sliceHeader
}
type unviewed struct {
	id int
	h  sliceHeader
}

func castWhole(p unsafe.Pointer, o sliceHeader)  { *(*sliceHeader)(p) = o }
func castCopy(p, q unsafe.Pointer)               { *(*sliceHeader)(p) = *(*sliceHeader)(q) }
func paramWhole(h *sliceHeader, o sliceHeader)   { *h = o }
func paramField(h *sliceHeader)                  { h.Len = 1 }
func paramStep(h *sliceHeader)                   { h.Len++ }
func paramStar(h *sliceHeader)                   { (*h).Len = 1 }
func (h *sliceHeader) recvField()                { h.Len = 1 }
func paramSwap(a, b *sliceHeader)                { *a, *b = *b, *a }
func numberField(b *[]byte)                      { (*reflect.SliceHeader)(unsafe.Pointer(b)).Len = 1 }
func throughPointer(h **sliceHeader)             { (*h).Len = 1 }
func throughTwo(h **sliceHeader)                 { (**h).Len = 1 }
func definedField(h headerPointer)               { h.Len = 1 }
func definedWhole(h headerPointer, o sliceHeader) { *h = o }
func embeddedField(e embedded)                   { e.Len = 1 }
func (e *embedded) embeddedRecv()                { e.Len = 1 }
func unnamedField(p unsafe.Pointer)              { (*struct { p unsafe.Pointer; n int })(p).n = 1 }
func unnamedValue(h *sliceHeader)                { *h = struct { Data unsafe.Pointer; Len, Cap int }{} }
func paramRead(h *sliceHeader) int               { return h.Len }
func paramSelect(h *sliceHeader, c chan int)     { select { case h.Len = <-c: } }
func paramInLiteral(h *sliceHeader)              { func() { h.Len = 1 }() }
func paramGiven(h, o *sliceHeader)               { func() { h.Len = 1 }(); h = o }

func viewedField(p unsafe.Pointer)                { (*viewed)(p).h.Len = 1 }
func viewedWhole(p unsafe.Pointer, o sliceHeader) { v := (*viewed)(p); v.h = o }
func viewedStep(p unsafe.Pointer)                 { v := (*viewed)(p); v.h.Len++ }
func viewedPromoted(p unsafe.Pointer)              { v := (*viewedEmbed)(p); (*v).Len = 1 }
func viewedRead(p unsafe.Pointer) int             { v := (*viewed)(p); v.id = 1; return v.h.Len }
func unviewedField(u *unviewed, o sliceHeader)    { u.h.Len = 1; u.h = o }

// A pointer whose type is a type parameter: its C# type is no box HeaderStore's type argument can be inferred from.
func typeParamWhole[P ~*sliceHeader](p P, o sliceHeader) { *p = o }
func typeParamCopy[P ~*sliceHeader](p, q P)              { *p = *q }
func typeParamField[P ~*sliceHeader](p P)                { (*p).Len = 1 }

func controls(r *reversed, ty *typed, f *four, v sliceHeader, w valueEmbed) int {
	w.Len = 1
	*r = reversed{}
	r.Len = 1
	*ty = typed{}
	ty.Len = 1
	*f = four{}
	f.Len = 1
	v.Len = 1
	return v.Len
}

func main() {
	var b, c []byte
	h := (*sliceHeader)(unsafe.Pointer(&b))
	castWhole(unsafe.Pointer(&c), *h)
	castCopy(unsafe.Pointer(&c), unsafe.Pointer(&b))
	paramWhole(h, *h)
	paramField(h)
	paramStep(h)
	paramStar(h)
	h.recvField()
	paramSwap(h, h)
	numberField(&b)
	throughPointer(&h)
	throughTwo(&h)
	definedField(h)
	definedWhole(h, *h)
	embeddedField(embedded{h})
	(&embedded{h}).embeddedRecv()
	unnamedField(unsafe.Pointer(&b))
	unnamedValue(h)
	var o struct { id int; b []byte }
	viewedField(unsafe.Pointer(&o))
	viewedWhole(unsafe.Pointer(&o), *h)
	viewedStep(unsafe.Pointer(&o))
	println(viewedRead(unsafe.Pointer(&o)))
	unviewedField(&unviewed{}, *h)
	typeParamWhole(h, *h)
	typeParamCopy(h, h)
	typeParamField(h)
	paramSelect(h, nil)
	paramInLiteral(h)
	paramGiven(h, h)
	println(paramRead(h), controls(&reversed{}, &typed{}, &four{}, *h, valueEmbed{}))
}
`)

	const store, copyStore = headerStoreClass + ".Store(", headerStoreClass + ".Copy("

	// A store lost its commit when it went through the box's value (`.Value`) or through the parameter's `ref` alias.
	for name, want := range map[string]string{
		"castWhole":   store,
		"castCopy":    copyStore,
		"paramWhole":  store + "h, o)",
		"paramField":  "h.Len = 1",
		"paramStep":   "h.Len++",
		"paramStar":   "h.Len = 1",
		"recvField":   "h.Len = 1",
		"numberField": "SliceHeader>().Len = 1",

		// A property is no out argument. A literal captures the parameter, and a box of it only where it is given another pointer.
		"paramSelect":    "h.Len = hᴛ1;",
		"paramInLiteral": "    h.Len = 1",
		"paramGiven":     "Ꮡh.ValueSlot.Len = 1",

		// The pointer is the box: *h of a **H, the box a defined pointer type wraps, the embedded pointer of a promoted
		// field. An unnamed struct has the property too, and one stored into a named header converts at the call.
		"throughPointer": "h.Len = 1",
		"throughTwo":     "h.Len = 1",
		"definedField":   "((ж<sliceHeader>)h).Len = 1",
		"definedWhole":   store + "((ж<sliceHeader>)h), o)",
		"embeddedField":  "e.sliceHeader.Len = 1",
		"embeddedRecv":   "e.sliceHeader.Len = 1",
		"unnamedField":   ").n = 1",
		"unnamedValue":   headerStoreClass + ".Store<sliceHeader>(h, ",

		// A header that is a field of a struct laid over other memory is stored through the field's own address: the
		// property of the struct answers a copy of it.
		"viewedField": ".Ꮡh.Len = 1",
		"viewedWhole": store + "v.Ꮡh, o)",
		"viewedStep":  "v.Ꮡh.Len++",

		// An embedded header has no expression of its own, so the store names the embedded field's address.
		"viewedPromoted": "v.of(viewedEmbed.ᏑsliceHeader).Len = 1",
	} {
		body := funcBody(t, mainCs, " "+name+"(")

		if !strings.Contains(body, want) || strings.Contains(body, ".Value.Len") || strings.Contains(body, ".Value.n") || strings.Contains(body, "DerefOrNull") {
			t.Errorf("%s does not store through the committing form %q:\n%s", name, want, body)
		}
	}

	if body := funcBody(t, mainCs, " paramSwap("); strings.Count(body, store) != 2 {
		t.Errorf("each header of a parallel assignment is stored by %s:\n%s", store, body)
	}

	// A parameter the body only reads keeps the `ref` form.
	if body := funcBody(t, mainCs, " paramRead("); !strings.Contains(body, "ref sliceHeader h") {
		t.Errorf("a header parameter that is only read lost its ref form:\n%s", body)
	}

	// A read of that field, and a store to one in a struct nothing is laid over, keep the plain form.
	for _, name := range []string{"viewedRead", "unviewedField"} {
		if body := funcBody(t, mainCs, " "+name+"("); strings.Contains(body, headerStoreClass) || strings.Contains(body, "Ꮡh.") {
			t.Errorf("%s took the committing store:\n%s", name, body)
		}
	}

	// The parentheses keep C# from skipping the store where p is nil.
	for name, want := range map[string]string{
		"typeParamWhole": store + "(p?.Box), o)",
		"typeParamCopy":  headerStoreClass + ".Copy((p?.Box), (q?.Box))",
		"typeParamField": "(p?.Box).Len = 1",
	} {
		if body := funcBody(t, mainCs, " "+name+"<"); !strings.Contains(body, want) {
			t.Errorf("%s does not store through its type parameter's box, %q:\n%s", name, want, body)
		}
	}

	if body := funcBody(t, mainCs, " controls("); strings.Contains(body, headerStoreClass) || strings.Contains(body, "heap(") {
		t.Errorf("a struct that is not a slice or string header took the committing store:\n%s", body)
	}
}

// TestInterfaceHeaderFieldStoresCommit holds an interface's header to the same rule: a field store is followed by golib's
// commit, whatever pointer it goes through, and a whole store through any pointer takes HeaderStore. A struct of the same
// two words that the package views no interface through (the runtime's listNode) keeps its emission.
func TestInterfaceHeaderFieldStoresCommit(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertHeaderStoreFixture(t, `package main

import "unsafe"

type eface struct{ rtype, data unsafe.Pointer }
type node struct{ prev, next unsafe.Pointer }

// The header of an interface that has methods starts with a pointer to an itab, as reflect2 declares it.
type itab struct{ inter, rtype unsafe.Pointer }
type iface struct {
	itab *itab
	data unsafe.Pointer
}
type pair struct {
	first *itab
	next  unsafe.Pointer
}

func face(e error, d unsafe.Pointer) { (*iface)(unsafe.Pointer(&e)).data = d }
func faces(h *iface, o iface)        { h.itab, h.data = o.itab, o.data; *h = o }
func pairs(p *pair, d unsafe.Pointer) { p.next = d; *p = pair{} }

func unnamed(i interface{}, r, d unsafe.Pointer) {
	(*struct{ typ, word unsafe.Pointer })(unsafe.Pointer(&i)).word = d
	h := (*struct{ typ, word unsafe.Pointer })(unsafe.Pointer(&i))
	h.typ = r
}

func pack(r, d unsafe.Pointer) interface{} {
	var i interface{}
	e := (*eface)(unsafe.Pointer(&i))
	e.rtype = r
	e.data = d
	return i
}
func tuple(e *eface, r, d unsafe.Pointer) { e.rtype, e.data = r, d }
func cast(i interface{}, d unsafe.Pointer) { (*eface)(unsafe.Pointer(&i)).data = d }
func whole(e *eface, o eface)              { *e = o }
func star(e *eface, d unsafe.Pointer)      { (*e).data = d }
func link(n *node, p unsafe.Pointer)       { n.prev = p; *n = node{} }
func defined(e efacePtr, d unsafe.Pointer) { e.data = d; *e = eface{} }
func star2(e **eface, d unsafe.Pointer)    { (*e).data = d }
func embed(w holder, d unsafe.Pointer)     { w.data = d }

func next() int                                  { return 0 }
func called(es []*eface, r unsafe.Pointer)       { es[next()].rtype, es[next()].rtype = r, r }
func order(es []*eface, a []int)                 { a[next()], es[0].rtype = next(), nil }
func moved(e, o *eface, d unsafe.Pointer)        { e.data, e = d, o }
func beside(e *eface, d unsafe.Pointer) (r error) { e.data, r = d, nil; return r }
func itself(e *eface, i *interface{}, o interface{}) { e.rtype, *i = nil, o }
func ranged(e *eface, ds []unsafe.Pointer, es chan eface) {
	for _, e.data = range ds {
	}
	for *e = range es {
	}
}
func recv(e *eface, ds chan unsafe.Pointer, es chan eface) {
	select {
	case e.data = <-ds:
	case *e = <-es:
	}
}

// The view is made from a pointer to an interface, and only here.
type viaPtr struct{ rtype, data unsafe.Pointer }

func ofPtr(i *interface{}, d unsafe.Pointer) { v := (*viaPtr)(unsafe.Pointer(i)); v.data = d }

type efacePtr *eface
type holder struct{ *eface }

// The two words as an array: the array's own Assign tells golib's box, so only the box has to reach it.
func words(i *interface{}) *[2]unsafe.Pointer { return (*[2]unsafe.Pointer)(unsafe.Pointer(i)) }
func setWords(p *[2]unsafe.Pointer, v [2]unsafe.Pointer) { *p = v }
func setAny[T any](p *T, v T) { *p = v }
func hand(i *interface{}) { setAny(words(i), [2]unsafe.Pointer{}) }

func read(e *eface) unsafe.Pointer         { return e.data }

func main() {
	var i interface{}
	e := (*eface)(unsafe.Pointer(&i))
	tuple(e, nil, nil)
	cast(i, nil)
	whole(e, *e)
	star(e, nil)
	link(&node{}, nil)
	defined(e, nil)
	star2(&e, nil)
	embed(holder{e}, nil)
	called([]*eface{e, e}, nil)
	order([]*eface{e}, []int{0})
	moved(e, e, nil)
	beside(e, nil)
	itself(e, &i, nil)
	ranged(e, nil, nil)
	recv(e, nil, nil)
	ofPtr(&i, nil)
	var f error
	face(f, nil)
	unnamed(f, nil, nil)
	faces((*iface)(unsafe.Pointer(&f)), iface{})
	pairs(&pair{}, nil)
	setWords(words(&i), [2]unsafe.Pointer{})
	hand(&i)
	println(pack(nil, nil) == nil, read(e) == nil)
}
`)

	const commit = headerStoreClass + ".Commit("

	for name, want := range map[string][]string{
		"pack":  {"e.rtype = r;", commit + "e);", "e.data = d;", commit + "e);", "return"},
		"tuple": {"(e.rtype, e.data) = (r, d);", commit + "e);"},
		"cast":  {"var headerᴛ1 = ", "headerᴛ1.data = d;", commit + "headerᴛ1);"},
		"whole": {headerStoreClass + ".Store(e, o);"},
		"star":  {"(e.Value).data = d;", commit + "e);"},

		"defined": {"e.data = d;", commit + "((ж<eface>)e));", headerStoreClass + ".Store(((ж<eface>)e), "},
		"star2":   {"var headerᴛ1 = ", "headerᴛ1.data = d;", commit + "headerᴛ1);"},
		"face":    {"var headerᴛ1 = ", "headerᴛ1.data = d;", commit + "headerᴛ1);"},
		"unnamed": {"var headerᴛ1 = ", "headerᴛ1.Value.word = d;", commit + "headerᴛ1);", "h.typ = r;", commit + "h);"},
		"faces":   {"(h.itab, h.data) = ", commit + "h);", headerStoreClass + ".Store(h, o);"},
		"called":  {"var evalᴛ1 = next();", "var evalᴛ2 = next();", "var headerᴛ1 = es[evalᴛ1];", "var headerᴛ2 = es[evalᴛ2];", "(headerᴛ1.rtype, headerᴛ2.rtype) = (r, r);", commit + "headerᴛ1);", commit + "headerᴛ2);"},
		"order":   {"var evalᴛ1 = next();", "var evalᴛ2 = next();", "var headerᴛ1 = es[0];", "(a[evalᴛ1], headerᴛ1.rtype) = (evalᴛ2, default", commit + "headerᴛ1);"},
		"moved":   {"var headerᴛ1 = e;", "(headerᴛ1.data, e) = (d, o);", commit + "headerᴛ1);"},
		"beside":  {"(e.data, r) = (d, ", commit + "e);"},
		"embed":   {"var headerᴛ1 = w.eface;", "headerᴛ1.Value.data = d;", commit + "headerᴛ1);"},
		"ranged":  {"foreach (", "e.data = vᴛ1; " + commit + "e);", "foreach (", headerStoreClass + ".Store(e, iᴛ1);"},
		"recv":    {"(out e.data)", commit + "e);", "(out var eᴛ1)", headerStoreClass + ".Store(e, eᴛ1);"},
		"ofPtr":   {"v.data = d;", commit + "v);"},

		"setWords": {"ж<array<@unsafe.Pointer>> p,", "p.Assign(v);"},
		"hand":     {"setAny(words(i), "},
	} {
		body := funcBody(t, mainCs, " "+name+"(")
		rest := body

		for _, step := range want {
			_, after, found := strings.Cut(rest, step)

			if !found {
				t.Errorf("%s does not emit %q in order:\n%s", name, step, body)
				break
			}

			rest = after
		}
	}

	// The commit would write the header over the interface that the same statement assigns.
	if body := funcBody(t, mainCs, " itself("); strings.Contains(body, headerStoreClass) {
		t.Errorf("itself assigns the interface beside its header's field, and took the committing store:\n%s", body)
	}

	for _, name := range []string{"link", "read", "pairs"} {
		if body := funcBody(t, mainCs, " "+name+"("); strings.Contains(body, headerStoreClass) {
			t.Errorf("%s stores through no interface header, and took the committing store:\n%s", name, body)
		}
	}
}

func convertHeaderStoreFixture(t *testing.T, source string) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/headerstore\n\ngo 1.23\n")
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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "headerstore", "main.cs"))
}

// A store the converted header cannot commit is warned at conversion (GO2CS2029), once per site: the address of a
// field of a struct this package or the one that declares it views a slice through, a whole header a range or a select's
// receive assigns, a field of an interface's header stored in a for clause, and one stored beside an assignment to what may
// be the interface. An address in a struct of the same shape
// that views nothing, and a store the generated property or the statement after it commits, are not.
func TestHeaderStoreThatCannotCommitIsWarned(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/repro\n\ngo 1.24\n",
		"repro.go": `package repro

import (
	"reflect"
	"unsafe"

	"example/repro/lib"
)

type sliceHeader struct {
	Data     unsafe.Pointer
	Len, Cap int
}

type buffer struct {
	base unsafe.Pointer
	n    int
}

type embedded struct{ *sliceHeader }

func addressed(b *[]byte) {
	h := (*sliceHeader)(unsafe.Pointer(b))
	p := &h.Len
	*p = 2
	q := &(*reflect.SliceHeader)(unsafe.Pointer(b)).Cap
	*q = 2
	e := embedded{h}
	r := &e.Len
	*r = 2
	s := &h.Data
	*s = nil
	t := &(*reflect.StringHeader)(unsafe.Pointer(b)).Len
	*t = 2
}

func committed(b *[]byte) {
	h := (*sliceHeader)(unsafe.Pointer(b))
	h.Len = 2
	h.Cap--
	embedded{h}.Len = 1
	*h = sliceHeader{}
}

func received(b *[]byte, ch chan sliceHeader) {
	h := (*sliceHeader)(unsafe.Pointer(b))
	for *h = range ch {
	}
	select {
	case *h = <-ch:
	default:
	}
	*h = <-ch
}

func plain(b *buffer) *int { b.n = 1; return &b.n }

func value(h sliceHeader) *int { return &h.Len }

type eface struct{ rtype, data unsafe.Pointer }

func inInterface(i any, d unsafe.Pointer) {
	e := (*eface)(unsafe.Pointer(&i))
	e.data = d
	p := &e.data
	*p = d
	for e.rtype = d; e.rtype != d; e.data = d {
	}
}

func elsewhere(b *[]byte, p *lib.Pair) *int {
	h := lib.View(b)
	q := &h.Len
	*q = 2
	w := lib.Wrap(b)
	w.Len = 2
	return &p.N
}

type viewed struct {
	id int
	h  sliceHeader
}

type viewedEmbed struct {
	id int
	sliceHeader
}

func inViewed(p unsafe.Pointer, ch chan sliceHeader) {
	v := (*viewed)(p)
	v.h.Len = 2
	v.h = sliceHeader{}
	q := &v.h.Len
	*q = 2
	for v.h = range ch {
	}
	w := (*viewedEmbed)(p)
	w.id = 1
	w.Len = 2
	d := (*viewedDeep)(p)
	d.Len = 2
	r := &v.h.Data
	*r = nil
}

type viewedDeep struct {
	n int
	viewedEmbed
}

func set[T any](p *T, v T)             { *p = v }
func setIn[P ~*sliceHeader](p P)       { (*p).Len = 1 }


func given(b *[]byte, own *buffer) {
	h := (*sliceHeader)(unsafe.Pointer(b))
	set(h, sliceHeader{})
	setIn(h)
	reflect.ValueOf(h)
	set(own, buffer{})
	set(&sliceHeader{}, sliceHeader{})
}

type boxed struct{ v interface{} }

func besideInterface(e, o *eface, i *interface{}, b *boxed, d unsafe.Pointer) (err error) {
	e.data, *i = d, nil
	*b, e.rtype = boxed{}, d
	e.data, *o = d, eface{}
	var local interface{}
	e.data, local, err = d, 1, nil
	e.data, o.data, _ = d, d, local
	e.data, map[int]interface{}{}[1] = d, 1
	return err
}
`,
		"lib/lib.go": `package lib

import "unsafe"

type Header struct {
	Data     unsafe.Pointer
	Len, Cap int
}

type hidden struct {
	Data     unsafe.Pointer
	Len, Cap int
}

type Wrapper struct{ *hidden }

type Pair struct {
	P unsafe.Pointer
	N int
}

func View(b *[]byte) *Header { return (*Header)(unsafe.Pointer(b)) }
func Wrap(b *[]byte) Wrapper { return Wrapper{(*hidden)(unsafe.Pointer(b))} }
`,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, t.TempDir())
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	warnings := regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2029: a store (?:through &|to |in a for clause to )([^\n]*?) (?:does not reach|may be lost)`).FindAllStringSubmatch(stderr.String(), -1)
	want := []string{"31 h.Data", "33 (*reflect.StringHeader)(unsafe.Pointer(b)).Len", "65 e.data", "67 e.rtype", "67 e.data", "76 w.Len", "102 d.Len", "103 v.h.Data", "128 e.data", "129 e.rtype", "130 e.data"}

	for i := range warnings {
		if got := warnings[i][1] + " " + warnings[i][2]; i >= len(want) || got != want[i] {
			t.Errorf("warning %d is %q, want one of %q in order", i, got, want)
		}
	}

	if count := strings.Count(stderr.String(), diagnosticHeaderStoreLost); count != len(want) || len(warnings) != len(want) {
		t.Errorf("want %d %s warnings, got %d:\n%s", len(want), diagnosticHeaderStoreLost, count, stderr.String())
	}
}

// A slice or a string stored through a pointer converted from the address of a header the program built is warned at the
// store (GO2CS2029): the header does not get it. A pointer that may be to the slice variable itself is not.
func TestHeaderValueStoreIsWarned(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/repro\n\ngo 1.24\n",
		"repro.go": `package repro

import (
	"reflect"
	"unsafe"
)

type inner struct {
	S string
	K int
}

type words [3]uintptr

func local(b, c []byte, vs [][]byte) (reflect.SliceHeader, string) {
	h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 1, Cap: 1}
	p := (*[]byte)(unsafe.Pointer(&h))
	*p = c
	*(*[]byte)(unsafe.Pointer(&h)) = c
	*p = append(*p, 1)
	(*p)[0] = 2
	for _, *p = range vs {
	}
	var s reflect.StringHeader
	carried := unsafe.Pointer(&s)
	q := (*string)(carried)
	*q += "x"
	n := new(words)
	*(*[]byte)(unsafe.Pointer(n)) = c
	cap := &struct {
		string
		Cap int
	}{"a", 1}
	*(*[]byte)(unsafe.Pointer(cap)) = c
	return h, *q
}

func notHeaders(b *[]byte, c []byte, h *reflect.SliceHeader, up unsafe.Pointer) string {
	*b = c
	v := (*reflect.SliceHeader)(unsafe.Pointer(b))
	*(*[]byte)(unsafe.Pointer(v)) = c
	*(*[]byte)(unsafe.Pointer(h)) = c
	*(*[]byte)(up) = c
	i := inner{"a", 1}
	*(*string)(unsafe.Pointer(&i)) = "b"
	p := &c
	*p = nil
	return i.S
}
`,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, t.TempDir())
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	var got []string

	for _, warning := range regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2029: a store to ([^\n]*?) does not reach the header it points to, ([^\n]*?):`).FindAllStringSubmatch(stderr.String(), -1) {
		got = append(got, strings.Join(warning[1:], " "))
	}

	want := []string{"18 *p h", "19 *(*[]byte)(unsafe.Pointer(&h)) h", "20 *p h", "22 *p h", "27 *q s", "29 *(*[]byte)(unsafe.Pointer(n)) words", "34 *(*[]byte)(unsafe.Pointer(cap)) struct{string; Cap int}{…}"}

	if !slices.Equal(got, want) || strings.Count(stderr.String(), diagnosticHeaderStoreLost) != len(want) {
		t.Errorf("warnings\n got %q\nwant %q\n%s", got, want, stderr.String())
	}
}

// A pointer or a slice stored through a pointer converted from a variable of another type is written back by golib, in every
// file of the package that converts it, and the forms that cannot be are warned about.
func TestPointerWordStoresCommit(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertHeaderStoreFixture(t, `package main

import "unsafe"

type word struct{ p unsafe.Pointer }

func cast(p unsafe.Pointer) **int32       { return (**int32)(p) }
func through(p **int32)                   { *p = nil }
func whole(p unsafe.Pointer, v word)      { *(*[]word)(p) = append(*(*[]word)(p), v) }
func tuple(p **int32) (n int)             { *p, n = nil, 1; return }
func unviewed(p **int64)                  { *p = nil }
func element(p **int32)                   { **p = 3 }
func struct2(p *[]struct{ a, b unsafe.Pointer }) { *p = nil }
func param(p **int32, v *int32) int32     { *p = (v); return *v }
func word1(p **int32, v unsafe.Pointer)   { *(*unsafe.Pointer)(unsafe.Pointer(p)) = v }
func wordNil(p **int32)                   { *(*unsafe.Pointer)(unsafe.Pointer(p)) = nil }
func wordOther(p **int64, v *int64)       { *(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(v) }

type holder[T any] struct{ p *T }

func Generic[T any](g *T, v T)            { *g = v }
func Exchange[T any](a, b *T)             { *a, *b = *b, *a }
func Pair[T any](a, b *T, v, w T)         { *a, *b = v, w }
func Number[T int | float64](k *T, v T)   { *k = v }
func (h holder[T]) set(v T)               { *h.p = v }
func viewed[T any](u *T, v T)             { *u = v }
func plain[T any](l *T, v T)              { *l = v }

func hand(p unsafe.Pointer) (n int) {
	viewed(cast(p), nil)
	viewed(&n, 1)
	plain(&n, 1)
	return n
}

func main() {}
`)

	for _, want := range []string{
		"HeaderStore.StoreSlot<ж<int32>>(p, default)",
		"HeaderStore.AppendSlot(@unsafe.Pointer.To<slice<word>>(p), v)",
		"(ж<int32> pᴛ2, n) = (default, 1)",
		"HeaderStore.StoreSlot(p, Ꮡv)",
		"HeaderStore.StoreSlot<ж<int32>>(p, @unsafe.Pointer.To<int32>(v))",
		"HeaderStore.StoreSlot<ж<int32>>(p, nil)",
		"p.ValueSlot = v;",
		" assign(g, v)",
		" swap(a, b)",
		" assign(aᴛ1, aᴛ2)",
		" assign(h.p, v)",
		" assign(u, v)",
		"plain<T>(ref T l, T v)",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("no %q in:\n%s", want, mainCs)
		}
	}

	if count := strings.Count(mainCs, "StoreSlot") + strings.Count(mainCs, " assign(") - strings.Count(mainCs, " assign(ref "); count != 10 {
		t.Errorf("%d committing stores, want 10 in:\n%s", count, mainCs)
	}
}

// The stores golib is not told of are warned about, and this package's own functions, whose stores are told, are not.
func TestPointerWordStoreThatCannotCommitIsWarned(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod": "module example/repro\n\ngo 1.24\n",
		"repro.go": `package repro

import (
	"reflect"
	"unsafe"

	"example/repro/lib"
)

type word struct{ p unsafe.Pointer }

func own(p **int32)                 { *p = nil }
func generic[T any](p *T, v T)      { *p = v }
func grow[T any](p *[]T, v T)       { *p = append(*p, v) }
func over[P ~**int32](p P)          { *p = nil }
func set2(p **int32, v *int32)      { *p = v }

type holder[T any] struct {
	n int
	p *T
}
type list[T any] []*T

func plain(p **int64, q *[]string)  { generic(p, nil); grow(q, ""); reflect.ValueOf(p) }

func stores(p, s unsafe.Pointer, other func(**int32)) {
	vp, sp := (**int32)(p), (*[]word)(s)
	generic(vp, nil)
	lib.Each(vp, nil)
	lib.Every(nil, vp)
	lib.Set(vp, nil)
	grow(sp, word{}) // want
	over(vp)
	lib.Over(vp) // want
	other(vp)        // want
	reflect.ValueOf(vp)
	for _, *vp = range []*int32{nil} {
	}
	(*sp)[0] = word{} // want
	copy(*sp, []word{}) // want
	lib.Fill(*sp, word{}) // want
	h := holder[*int32]{1, vp}
	_ = lib.Holder[*int32]{P: vp}
	_ = list[*int32]{vp}
	h.p = vp
	var held func(**int32, *int32) = generic
	held(vp, nil) // want
	instance := generic[*int32]
	instance(vp, nil) // want
	var told func(**int32, *int32) = set2
	told(vp, nil)
	h.n = 2
	own(vp)
	closure := func(q **int32) { *q = nil }
	closure(vp)
	func(q **int32) { *q = nil }(vp)
	mine := own
	mine(vp)
	generic(&vp, nil)
	*vp = nil
	*sp = append(*sp, word{})
}
`,
		"lib/lib.go": `package lib

type Holder[T any] struct{ P *T }

func Each[T any](p *T, vs []T) {
	for _, *p = range vs {
	}
}

func Every[T any](v T, ps ...*T) { *ps[0] = v }

func Set[T any](p *T, v T) { *p = v }

func Over[P ~**int32](p P) { *p = nil }

func Fill[T any](s []T, v T) { s[0] = v }
`,
	})

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	cmd := exec.Command(driverBinary(t), "-go2cspath", treeSrc, dir, t.TempDir())
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = &bytes.Buffer{}, &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("conversion failed: %v\nstderr:\n%s", err, stderr.String())
	}

	source, err := os.ReadFile(filepath.Join(dir, "repro.go"))

	if err != nil {
		t.Fatal(err)
	}

	var want, got []string

	for i, line := range strings.Split(string(source), "\n") {
		if strings.Contains(line, "// want") {
			want = append(want, strconv.Itoa(i+1))
		}
	}

	for _, warning := range regexp.MustCompile(`repro\.go\((\d+),\d+\): warning GO2CS2029: `).FindAllStringSubmatch(stderr.String(), -1) {
		got = append(got, warning[1])
	}

	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("warned at lines %v, want %v:\n%s", got, want, stderr.String())
	}
}

// A file is read once for its conversions of an unsafe.Pointer; each later load of it reads the declarations that hold one.
// The types answered must be the later load's own, a file without any must answer none, and another target starts anew.
func TestTheTypesAFileViewsAreRememberedByDeclaration(t *testing.T) {
	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":   "module views\n\ngo 1.26\n",
		"plain.go": "package views\n\ntype plain struct{ n int }\n\nfunc id(p *plain) *plain { return (*plain)(p) }\n",
		"views.go": `package views

import "unsafe"

type header struct{ data, count uintptr }

func none(n int) int { return int(n) }

func one(p unsafe.Pointer) uintptr { return (*header)(p).data }

type word *uint32

var two = func(p unsafe.Pointer) (word, **header) { return word(p), (**header)(p) }
`,
	})

	keepViewFilesOf("a test's target")

	want := []string{"views.header", "uint32", "*views.header"}

	for load := range 3 {
		loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, ".")

		if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
			t.Fatalf("load %d: %v, %v", load, err, loaded)
		}

		pkg := loaded[0]

		packageLock.Lock()
		viewed := typesViewedIn(pkg)
		packageLock.Unlock()

		var got []string

		for _, view := range viewed {
			got = append(got, view.String())
		}

		if !slices.Equal(got, want) {
			t.Errorf("load %d answered %v, want %v", load, got, want)
		}

		if named, isNamed := viewed[0].(*types.Named); !isNamed || named.Obj().Pkg() != pkg.Types {
			t.Errorf("load %d answered another load's type", load)
		}
	}

	remembered := map[string][]int{}

	for file, declarations := range viewFiles {
		remembered[filepath.Base(file.name)] = declarations
	}

	if len(remembered) != 2 || len(remembered["plain.go"]) != 0 || !slices.Equal(remembered["views.go"], []int{3, 5}) {
		t.Errorf("remembered %v, want declarations 3 and 5 of views.go and none of plain.go", remembered)
	}

	keepViewFilesOf("another target")

	if len(viewFiles) != 0 {
		t.Errorf("another target kept %v", viewFiles)
	}
}
