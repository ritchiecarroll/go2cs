// addressReceiverOffExplicitAddress_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the receiver roots of normalizeDerefFieldAddressOperandsInLoad (addressDerefFieldOperand.go): a pointer
// method called off an explicit address converts exactly as Go's implicit spelling of the same call does. Before it,
// `(&d).Set(8)` with Set promoted through a value embed spelled the embed on the ж<> box, `(Ꮡd).inner.Set(8)`
// (CS1061), for every holder of the embed: a struct, a type defined over one, two hops down, a generic one, one
// declared in a function, and an address of a field or an element. `(&d).inner.Set(31)`, the field taken first, compiled
// to a box over a COPY of `d.inner` and dropped the write, as did the method value `(&d).inner.Set` bound off it.
// An explicit DEREFERENCE on the receiver's path did the same, older than the address cure: `(*op).base.inner.Set`
// taken as a method value or an argument, deferred, started with go, or called for the value its method returns,
// took the receiver's address off a box over a copy of `(*op).base`, and `(*d).inner.Set` in a method and
// `(*ap).arr[i].inner.Set` did not build (CS1061). A void call STATEMENT whose method takes its receiver by reference
// keeps its dereference and its emission (the `direct` control of addressDerefFieldOperand_test.go holds K5's); one
// whose method takes it as a box (sync.Mutex.Lock, a method that stores its receiver) is the implicit form, by the
// class the emitter reads once the load's syntax is final (normalizeLoadSyntax). An index of a dereferenced pointer to
// an array under a field, `(*ap)[1].base.inner`, is the pointer's index. The forms that converted before keep their
// emission byte for byte.

package main

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestMethodReceiverOffExplicitAddressIsTheImplicitForm(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/addrrecv\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"bytes"
	"iter"
	"sync"
	"sync/atomic"
)

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) *inner {
	i.v += n
	return i
}

func (i *inner) Sig(v int, ch chan bool) {
	i.v = v
	ch <- true
}

type base struct{ inner }

type defined base

type mid struct{ base }

type deep mid

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

type holder struct{ d defined }

func (i inner) Get() int { return i.v }

type pbase struct{ *inner }

type pdefined pbase

type outer struct{ base }

type aholder struct{ arr [2]defined }

type lk struct{ sync.Mutex }

type dlk lk

type st struct {
	mu   sync.Mutex
	once sync.Once
	n    atomic.Int64
	buf  bytes.Buffer
}

type wrap struct{ st }

type nmd struct{ s st }

func call(f func(int), v int) { f(v) }

// The method promoted through a value embed, off an explicit address, beside its implicit twin.
func viaStruct() int {
	var b base
	(&b).Set(1)
	return b.v
}

func twinStruct() int {
	var b base
	b.Set(1)
	return b.v
}

func viaDefined() int {
	var d defined
	(&d).Set(1)
	return d.v
}

func twinDefined() int {
	var d defined
	d.Set(1)
	return d.v
}

func viaTwoHops() int {
	var d deep
	(&d).Set(1)
	return d.v
}

func twinTwoHops() int {
	var d deep
	d.Set(1)
	return d.v
}

func viaGeneric() int {
	var g gdefined[int]
	(&g).Set(1)
	return g.v
}

func twinGeneric() int {
	var g gdefined[int]
	g.Set(1)
	return g.v
}

func viaFuncLocal() int {
	type local base
	var l local
	(&l).Set(1)
	return l.v
}

func twinFuncLocal() int {
	type local base
	var l local
	l.Set(1)
	return l.v
}

func viaField() int {
	var h holder
	(&h.d).Set(1)
	return h.d.v
}

func twinField() int {
	var h holder
	h.d.Set(1)
	return h.d.v
}

func viaFieldPtr(h *holder) {
	(&h.d).Set(1)
}

func twinFieldPtr(h *holder) {
	h.d.Set(1)
}

func viaElem() int {
	var a [2]defined
	(&a[1]).Set(1)
	return a[1].v
}

func twinElem() int {
	var a [2]defined
	a[1].Set(1)
	return a[1].v
}

func viaDefer() int {
	var d defined
	func() { defer (&d).Set(1) }()
	return d.v
}

func twinDefer() int {
	var d defined
	func() { defer d.Set(1) }()
	return d.v
}

// The field taken off the explicit address first: the call's receiver is that field's address.
func viaFieldCall() int {
	var d defined
	(&d).inner.Set(1)
	return d.v
}

func twinFieldCall() int {
	var d defined
	d.inner.Set(1)
	return d.v
}

// A method VALUE off that field binds the field's address as well.
func viaFieldMethodValue() int {
	var d defined
	f := (&d).inner.Set
	f(1)
	return d.v
}

func twinFieldMethodValue() int {
	var d defined
	f := d.inner.Set
	f(1)
	return d.v
}

// Controls that converted at e1e1c70955, and keep their form: a value method, a method promoted through an
// embedded POINTER, a method value off the explicit address, and a method declared on the variable's own type.
func ctlValueMethod() int {
	var d defined
	return (&d).Get()
}

func ctlPointerEmbed() int {
	pd := pdefined{&inner{}}
	(&pd).Set(1)
	return pd.v
}

func ctlMethodValue() int {
	var d defined
	f := (&d).Set
	f(1)
	return d.v
}

func ctlDirect() int {
	var i inner
	(&i).Set(1)
	return i.v
}

// The field path off an explicit DEREFERENCE, beside its implicit twin: a method value, an argument, a deferred and a
// go call, and a call whose method returns a value, two fields down, each boxed a copy of the first field.
func viaDerefMethodValue(op *outer) {
	f := (*op).base.inner.Set
	f(1)
}

func twinDerefMethodValue(op *outer) {
	f := op.base.inner.Set
	f(1)
}

func viaDerefMethodValueField(hp *holder) {
	h := (*hp).d.inner.Set
	h(1)
}

func twinDerefMethodValueField(hp *holder) {
	h := hp.d.inner.Set
	h(1)
}

func viaDerefArg(op *outer) {
	call((*op).base.inner.Set, 1)
}

func twinDerefArg(op *outer) {
	call(op.base.inner.Set, 1)
}

func viaDerefDefer(op *outer) {
	func() { defer (*op).base.inner.Set(1) }()
}

func twinDerefDefer(op *outer) {
	func() { defer op.base.inner.Set(1) }()
}

func viaDerefGo(op *outer, ch chan bool) {
	go (*op).base.inner.Sig(1, ch)
}

func twinDerefGo(op *outer, ch chan bool) {
	go op.base.inner.Sig(1, ch)
}

func viaDerefValueCall(op *outer) {
	(*op).base.inner.Add(1)
}

func twinDerefValueCall(op *outer) {
	op.base.inner.Add(1)
}

func viaDerefValueAssign(op *outer) int {
	r := (*op).base.inner.Add(1)
	return r.v
}

func twinDerefValueAssign(op *outer) int {
	r := op.base.inner.Add(1)
	return r.v
}

func viaDerefValueField(hp *holder) {
	(*hp).d.inner.Add(1)
}

func twinDerefValueField(hp *holder) {
	hp.d.inner.Add(1)
}

func viaDerefParen(p *defined) {
	(*(p)).inner.Add(1)
}

func twinDerefParen(p *defined) {
	(p).inner.Add(1)
}

func viaDerefStarAddress() int {
	var d defined
	(*&d).inner.Add(1)
	return d.v
}

func twinDerefStarAddress() int {
	var d defined
	d.inner.Add(1)
	return d.v
}

func viaDerefStarAddressValue() int {
	var d defined
	f := (*&d).inner.Set
	f(1)
	return d.v
}

func twinDerefStarAddressValue() int {
	var d defined
	f := d.inner.Set
	f(1)
	return d.v
}

// Inside a pointer-receiver method.
func (o *outer) viaDerefReceiverValue() func(int) {
	return (*o).base.inner.Set
}

func (o *outer) twinDerefReceiverValue() func(int) {
	return o.base.inner.Set
}

func (o *outer) viaDerefReceiverDefer(v int) {
	func() { defer (*o).base.inner.Set(v) }()
}

func (o *outer) twinDerefReceiverDefer(v int) {
	func() { defer o.base.inner.Set(v) }()
}

// Two that did not build (CS1061 on d.of, and on array.at) while their implicit twins did.
func (d *defined) viaDerefReceiverOneDown() func(int) {
	return (*d).inner.Set
}

func (d *defined) twinDerefReceiverOneDown() func(int) {
	return d.inner.Set
}

func viaDerefArrayElem(ap *aholder, i int) {
	h := (*ap).arr[i].inner.Set
	h(1)
	(*ap).arr[1].inner.Add(2)
}

func twinDerefArrayElem(ap *aholder, i int) {
	h := ap.arr[i].inner.Set
	h(1)
	ap.arr[1].inner.Add(2)
}

// Pins: forms off an explicit address that already convert as their twins.
func viaGoAddress(ch chan bool) {
	var g gdefined[int]
	go (&g).Sig(1, ch)
}

func twinGoAddress(ch chan bool) {
	var g gdefined[int]
	go g.Sig(1, ch)
}

func viaSliceElem(s []defined, i int) {
	(&s[i]).Set(1)
}

func twinSliceElem(s []defined, i int) {
	s[i].Set(1)
}

func viaForeignEmbed() {
	var dl dlk
	(&dl).Lock()
	dl.Unlock()
}

func twinForeignEmbed() {
	var dl dlk
	dl.Lock()
	dl.Unlock()
}

// A void call STATEMENT whose method takes its receiver as a BOX (sync.Mutex, sync.Once, atomic.Int64): a dereference
// on its path is the implicit form too, since the statement otherwise boxes a COPY of the first field.
func viaBoxLock(w *wrap) {
	(*w).st.mu.Lock()
}

func twinBoxLock(w *wrap) {
	w.st.mu.Lock()
}

func viaBoxUnlock(w *wrap) {
	(*w).st.mu.Unlock()
}

func twinBoxUnlock(w *wrap) {
	w.st.mu.Unlock()
}

func viaBoxOnce(w *wrap, f func()) {
	(*w).st.once.Do(f)
}

func twinBoxOnce(w *wrap, f func()) {
	w.st.once.Do(f)
}

func viaBoxStore(w *wrap) {
	(*w).st.n.Store(7)
}

func twinBoxStore(w *wrap) {
	w.st.n.Store(7)
}

func viaBoxNamed(nm *nmd) {
	(*nm).s.mu.Lock()
}

func twinBoxNamed(nm *nmd) {
	nm.s.mu.Lock()
}

func viaBoxOneDown(p *lk) {
	(*p).Mutex.Lock()
}

func twinBoxOneDown(p *lk) {
	p.Mutex.Lock()
}

func (w *wrap) viaBoxInside() {
	(*w).st.mu.Lock()
}

func (w *wrap) twinBoxInside() {
	w.st.mu.Lock()
}

// Controls that converted at e1e1c70955, and keep their form: a dereference ONE field down, called and as a method
// value, a method promoted to the dereferenced holder, and a dereference off a slice element, a map value, a double
// pointer and a call.
func ctlDerefOneDown(p *defined) int {
	(*p).inner.Set(1)
	f := (*p).inner.Set
	f(2)
	return p.v
}

func ctlDerefPromoted(hp *holder) {
	(*hp).d.Set(1)
}

func ctlDerefSlice(s []*defined) {
	(*s[0]).inner.Set(1)
}

func ctlDerefMap(m map[int]*defined) {
	(*m[0]).inner.Set(1)
}

func ctlDerefDouble(pp **defined) {
	(**pp).inner.Set(1)
}

func get(p *defined) *defined { return p }

func ctlDerefCall(p *defined) {
	(*get(p)).inner.Set(1)
}

// A void call statement whose method takes its receiver by reference (bytes.Buffer.Reset) binds it in place, and keeps
// its form.
func ctlBoxBufferReset(w *wrap) {
	(*w).st.buf.Reset()
}

// A method whose receiver becomes a box only once its range-over-func loop is lowered (the loop body is a function
// literal that captures the receiver): its class is the lowered program's, so a void call statement on a dereferenced
// path to it takes the implicit form, and a method that already stores its receiver did so before the lowering.
var keptInner *inner

func (i *inner) RangeAdd(seq iter.Seq[int]) {
	for v := range seq {
		i.v += v
	}
}

func (i *inner) RangeSet(seq iter.Seq[int]) {
	for v := range seq {
		i.Set(i.v + v)
	}
}

func (i *inner) RangeKeep(seq iter.Seq[int]) {
	keptInner = i
	for v := range seq {
		i.v += v
	}
}

type ginner[T any] struct{ v T }

func (g *ginner[T]) RangeAdd(seq iter.Seq[T]) {
	for v := range seq {
		g.v = v
	}
}

type gholder struct{ g ginner[int] }

type gouter struct{ h gholder }

func viaRangeAdd(m *mid, seq iter.Seq[int]) {
	(*m).base.inner.RangeAdd(seq)
}

func twinRangeAdd(m *mid, seq iter.Seq[int]) {
	m.base.inner.RangeAdd(seq)
}

func viaRangeSet(m *mid, seq iter.Seq[int]) {
	(*m).base.inner.RangeSet(seq)
}

func twinRangeSet(m *mid, seq iter.Seq[int]) {
	m.base.inner.RangeSet(seq)
}

func viaRangeKeep(m *mid, seq iter.Seq[int]) {
	(*m).base.inner.RangeKeep(seq)
}

func twinRangeKeep(m *mid, seq iter.Seq[int]) {
	m.base.inner.RangeKeep(seq)
}

func (m *mid) viaRangeInside(seq iter.Seq[int]) {
	(*m).base.inner.RangeAdd(seq)
}

func (m *mid) twinRangeInside(seq iter.Seq[int]) {
	m.base.inner.RangeAdd(seq)
}

func viaRangeGeneric(o *gouter, seq iter.Seq[int]) {
	(*o).h.g.RangeAdd(seq)
}

func twinRangeGeneric(o *gouter, seq iter.Seq[int]) {
	o.h.g.RangeAdd(seq)
}

// A box-receiver void statement inside a range-over-func body is rewritten before the lowering moves it.
func viaRangeBodyBox(w *wrap, seq iter.Seq[int]) {
	for range seq {
		(*w).st.mu.Lock()
	}
}

func twinRangeBodyBox(w *wrap, seq iter.Seq[int]) {
	for range seq {
		w.st.mu.Lock()
	}
}

// A method whose only method value on its receiver is the parenthesized callee of a call is a by-reference method once
// the call is normalized (parenMethodCalls.go), so its void call statement keeps its form.
func (i *inner) ParenSet(v int) { (i.Set)(v) }

func ctlParenSet(m *mid) {
	(*m).base.inner.ParenSet(5)
}

func seq1(yield func(int) bool) {
	yield(1)
}

// A same-package method that stores its receiver takes it as a box; a pointer method whose void statement calls it on
// a dereferenced path takes a box once that statement is rewritten, and so on up the chain, so the rewrite repeats
// until nothing more is rewritten: KeepOne needs one pass, KeepTwo two, KeepThree three, and Ping and Pong call each
// other.
func (i *inner) Keep(v int) {
	i.v = v
	keptInner = i
}

type top struct{ m mid }

type wtop struct{ t top }

func viaBoxKeep(m *mid) {
	(*m).base.inner.Keep(1)
}

func twinBoxKeep(m *mid) {
	m.base.inner.Keep(1)
}

func (m *mid) viaKeepOne(v int) {
	(*m).base.inner.Keep(v)
}

func (m *mid) twinKeepOne(v int) {
	m.base.inner.Keep(v)
}

func (t *top) viaKeepTwo(v int) {
	(*t).m.viaKeepOne(v)
}

func (t *top) twinKeepTwo(v int) {
	t.m.viaKeepOne(v)
}

func viaKeepThree(w *wtop) {
	(*w).t.viaKeepTwo(1)
}

func twinKeepThree(w *wtop) {
	w.t.viaKeepTwo(1)
}

type ping struct {
	q  pong
	in inner
}

type pong struct {
	p  *ping
	in inner
}

func (p *ping) viaPing(n int) {
	if n > 0 {
		(*p).q.viaPong(n - 1)
	}
}

func (p *ping) twinPing(n int) {
	if n > 0 {
		p.q.viaPong(n - 1)
	}
}

func (q *pong) viaPong(n int) {
	(*q).in.Keep(n)

	if n > 0 && q.p != nil {
		q.p.viaPing(n - 1)
	}
}

func (q *pong) twinPong(n int) {
	q.in.Keep(n)

	if n > 0 && q.p != nil {
		q.p.viaPing(n - 1)
	}
}

// An index of a dereferenced pointer to an array under a field is the pointer's index, ap[1].base.inner: the
// explicit form boxed a copy of the element's field, so the write was lost, as a receiver, a method value, a box void
// statement, an address operand and through two indexes.
func viaIndexAdd(ap *[2]mid) {
	(*ap)[1].base.inner.Add(1)
}

func twinIndexAdd(ap *[2]mid) {
	ap[1].base.inner.Add(1)
}

func viaIndexMethodValue(ap *[2]mid) {
	f := (*ap)[0].base.inner.Set
	f(15)
}

func twinIndexMethodValue(ap *[2]mid) {
	f := ap[0].base.inner.Set
	f(15)
}

func viaIndexKeep(ap *[2]mid) {
	(*ap)[1].base.inner.Keep(3)
}

func twinIndexKeep(ap *[2]mid) {
	ap[1].base.inner.Keep(3)
}

func viaIndexAddress(ap *[2]mid) {
	p := &(*ap)[0].base.inner
	p.v = 21
}

func twinIndexAddress(ap *[2]mid) {
	p := &ap[0].base.inner
	p.v = 21
}

func viaIndexTwo(aap *[2][2]mid) {
	(*aap)[1][0].base.inner.Add(2)
}

func twinIndexTwo(aap *[2][2]mid) {
	aap[1][0].base.inner.Add(2)
}

// The same through a DEFINED pointer type, whose underlying type is the pointer to the array.
type mids *[2]mid

func viaDefIndexAdd(np mids) {
	(*np)[1].base.inner.Add(1)
}

func twinDefIndexAdd(np mids) {
	np[1].base.inner.Add(1)
}

func viaDefIndexMethodValue(np mids) {
	f := (*np)[1].base.inner.Set
	f(2)
}

func twinDefIndexMethodValue(np mids) {
	f := np[1].base.inner.Set
	f(2)
}

func viaDefIndexKeep(np mids) {
	(*np)[1].base.inner.Keep(5)
}

func twinDefIndexKeep(np mids) {
	np[1].base.inner.Keep(5)
}

func viaDefIndexAddress(np mids) {
	p := &(*np)[0].base.inner
	p.v = 3
}

func twinDefIndexAddress(np mids) {
	p := &np[0].base.inner
	p.v = 3
}

// Controls: a by-reference void statement and a pointer to a slice, which indexes only through its dereference, keep
// their form; a method on the element itself and the element's own address take the pointer's element, ap.at<mid>(1).
func ctlIndexSet(ap *[2]mid) {
	(*ap)[1].base.inner.Set(5)
}

func ctlIndexElemKeep(ap *[2]mid) {
	(*ap)[1].Keep(7)
}

func ctlIndexElemAddress(ap *[2]mid) *mid {
	return &(*ap)[1]
}

// An element of a TYPE PARAMETER's array: through a pointer to one, p *A (Go has no implicit twin), through a type
// parameter whose core type is the POINTER, and through a local of one. Each is aliased through its array's box (the
// array-element seat; arrayElementBoxReceiver_test.go holds the shapes past these).
func coreTypeParamIndexKeep[A ~[2]mid](tp *A, v int) {
	(*tp)[1].base.inner.Keep(v)
}

func coreTypeParamElemAddress[A ~[2]mid](tp *A) *mid {
	return &(*tp)[1]
}

func corePtrTypeParamIndexKeep[P ~*[2]mid](p P, v int) {
	(*p)[1].base.inner.Keep(v)
}

func coreLocalTypeParamIndexKeep[A ~[2]mid](v int) {
	var a A
	a[1].base.inner.Keep(v)
}

func ctlIndexSlice(sp *[]mid) {
	(*sp)[1].base.inner.Add(1)
	g := (*sp)[0].base.inner.Set
	g(4)
	(*sp)[1].base.inner.Keep(6)
}

func main() {
	ctlValueMethod()
	ctlPointerEmbed()
	ctlMethodValue()
	ctlDirect()
	viaStruct()
	twinStruct()
	viaDefined()
	twinDefined()
	viaTwoHops()
	twinTwoHops()
	viaGeneric()
	twinGeneric()
	viaFuncLocal()
	twinFuncLocal()
	viaField()
	twinField()
	viaFieldPtr(&holder{})
	twinFieldPtr(&holder{})
	viaElem()
	twinElem()
	viaDefer()
	twinDefer()
	viaFieldCall()
	twinFieldCall()
	viaFieldMethodValue()
	twinFieldMethodValue()
	ch := make(chan bool, 4)
	viaDerefMethodValue(&outer{})
	twinDerefMethodValue(&outer{})
	viaDerefMethodValueField(&holder{})
	twinDerefMethodValueField(&holder{})
	viaDerefArg(&outer{})
	twinDerefArg(&outer{})
	viaDerefDefer(&outer{})
	twinDerefDefer(&outer{})
	viaDerefGo(&outer{}, ch)
	twinDerefGo(&outer{}, ch)
	viaDerefValueCall(&outer{})
	twinDerefValueCall(&outer{})
	viaDerefValueAssign(&outer{})
	twinDerefValueAssign(&outer{})
	viaDerefValueField(&holder{})
	twinDerefValueField(&holder{})
	viaDerefParen(&defined{})
	twinDerefParen(&defined{})
	viaDerefStarAddress()
	twinDerefStarAddress()
	viaDerefStarAddressValue()
	twinDerefStarAddressValue()
	o := &outer{}
	o.viaDerefReceiverValue()(1)
	o.twinDerefReceiverValue()(1)
	o.viaDerefReceiverDefer(1)
	o.twinDerefReceiverDefer(1)
	d := &defined{}
	d.viaDerefReceiverOneDown()(1)
	d.twinDerefReceiverOneDown()(1)
	viaDerefArrayElem(&aholder{}, 1)
	twinDerefArrayElem(&aholder{}, 1)
	viaGoAddress(ch)
	twinGoAddress(ch)
	viaSliceElem(make([]defined, 2), 1)
	twinSliceElem(make([]defined, 2), 1)
	viaForeignEmbed()
	twinForeignEmbed()
	ctlDerefOneDown(&defined{})
	ctlDerefPromoted(&holder{})
	ctlDerefSlice([]*defined{{}})
	ctlDerefMap(map[int]*defined{0: {}})
	dp := &defined{}
	ctlDerefDouble(&dp)
	ctlDerefCall(&defined{})
	w := &wrap{}
	viaBoxLock(w)
	viaBoxUnlock(w)
	twinBoxLock(w)
	twinBoxUnlock(w)
	viaBoxOnce(w, func() {})
	twinBoxOnce(w, func() {})
	viaBoxStore(w)
	twinBoxStore(w)
	viaBoxNamed(&nmd{})
	twinBoxNamed(&nmd{})
	viaBoxOneDown(&lk{})
	twinBoxOneDown(&lk{})
	(&wrap{}).viaBoxInside()
	(&wrap{}).twinBoxInside()
	ctlBoxBufferReset(w)
	viaRangeAdd(&mid{}, seq1)
	twinRangeAdd(&mid{}, seq1)
	viaRangeSet(&mid{}, seq1)
	twinRangeSet(&mid{}, seq1)
	viaRangeKeep(&mid{}, seq1)
	twinRangeKeep(&mid{}, seq1)
	(&mid{}).viaRangeInside(seq1)
	(&mid{}).twinRangeInside(seq1)
	viaRangeGeneric(&gouter{}, seq1)
	twinRangeGeneric(&gouter{}, seq1)
	viaRangeBodyBox(&wrap{}, seq1)
	twinRangeBodyBox(&wrap{}, seq1)
	ctlParenSet(&mid{})
	viaBoxKeep(&mid{})
	twinBoxKeep(&mid{})
	(&mid{}).viaKeepOne(1)
	(&mid{}).twinKeepOne(1)
	(&top{}).viaKeepTwo(1)
	(&top{}).twinKeepTwo(1)
	viaKeepThree(&wtop{})
	twinKeepThree(&wtop{})
	pp := &ping{}
	pp.q.p = pp
	pp.viaPing(2)
	pp.twinPing(2)
	pp.q.viaPong(2)
	pp.q.twinPong(2)
	ap := &[2]mid{}
	viaIndexAdd(ap)
	twinIndexAdd(ap)
	viaIndexMethodValue(ap)
	twinIndexMethodValue(ap)
	viaIndexKeep(ap)
	twinIndexKeep(ap)
	viaIndexAddress(ap)
	twinIndexAddress(ap)
	viaIndexTwo(&[2][2]mid{})
	twinIndexTwo(&[2][2]mid{})
	np := mids(&[2]mid{})
	viaDefIndexAdd(np)
	twinDefIndexAdd(np)
	viaDefIndexMethodValue(np)
	twinDefIndexMethodValue(np)
	viaDefIndexKeep(np)
	twinDefIndexKeep(np)
	viaDefIndexAddress(np)
	twinDefIndexAddress(np)
	ctlIndexSet(ap)
	ctlIndexElemKeep(ap)
	_ = ctlIndexElemAddress(ap)
	ctlIndexSlice(&[]mid{{}, {}})
	coreTypeParamIndexKeep(ap, 4)
	_ = coreTypeParamElemAddress(ap)
	corePtrTypeParamIndexKeep(ap, 5)
	coreLocalTypeParamIndexKeep[[2]mid](6)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "addrrecv", "main.cs"))

	// Each explicit form converts to its implicit twin's body, its own name aside (a function-local type and a
	// function literal are named for their enclosing function), and never spells a member on the box or a box over
	// a copy.
	for _, shape := range []string{"Struct", "Defined", "TwoHops", "Generic", "FuncLocal", "Field", "FieldPtr", "Elem",
		"Defer", "FieldCall", "FieldMethodValue",
		"DerefMethodValue", "DerefMethodValueField", "DerefArg", "DerefDefer", "DerefGo", "DerefValueCall",
		"DerefValueAssign", "DerefValueField", "DerefParen", "DerefStarAddress", "DerefStarAddressValue",
		"DerefReceiverValue", "DerefReceiverDefer", "DerefReceiverOneDown", "DerefArrayElem",
		"GoAddress", "SliceElem", "ForeignEmbed",
		"BoxLock", "BoxUnlock", "BoxOnce", "BoxStore", "BoxNamed", "BoxOneDown", "BoxInside",
		"RangeAdd", "RangeSet", "RangeKeep", "RangeInside", "RangeGeneric", "RangeBodyBox",
		"BoxKeep", "KeepOne", "KeepTwo", "KeepThree", "Ping", "Pong",
		"IndexAdd", "IndexMethodValue", "IndexKeep", "IndexAddress", "IndexTwo",
		"DefIndexAdd", "DefIndexMethodValue", "DefIndexKeep", "DefIndexAddress"} {
		explicit := strings.ReplaceAll(emittedFunctionBody(t, mainCs, "via"+shape), "via"+shape, "F")
		implicit := strings.ReplaceAll(emittedFunctionBody(t, mainCs, "twin"+shape), "twin"+shape, "F")

		if explicit != implicit {
			t.Errorf("via%s: the explicit form converts to\n%s\nnot its implicit twin's\n%s", shape, explicit, implicit)
		}

		for _, never := range []string{").inner.", ").@base.", "Ꮡ(("} {
			if strings.Contains(explicit, never) {
				t.Errorf("via%s: %q in\n%s", shape, never, explicit)
			}
		}
	}

	// Each control's body is byte-identical to its emission at e1e1c70955, but for the two ctlIndexElem ones, which took
	// the element's address off a copy of the array value until 2026-12-22.
	controls := []struct {
		function string
		want     []string
	}{
		{"ctlValueMethod", []string{"return (Ꮡd).Get();"}},
		{"ctlPointerEmbed", []string{"(Ꮡpd).Set(1);"}},
		{"ctlMethodValue", []string{"var recvʗ1 = (Ꮡd).of(defined.Ꮡinner);", `var f = [GoWrapper("(*inner).Set-fm")] (nint p1) => recvʗ1.Set(p1);`}},
		{"ctlDirect", []string{"(Ꮡi).Set(1);"}},
		{"ctlDerefOneDown", []string{"(p).inner.Set(1);", "var f = Ꮡp.of(defined.Ꮡinner).Set;"}},
		{"ctlDerefPromoted", []string{"(hp).d.inner.Set(1);"}},
		{"ctlDerefSlice", []string{"(s[0].Value).inner.Set(1);"}},
		{"ctlDerefMap", []string{"(m[0].Value).inner.Set(1);"}},
		{"ctlDerefDouble", []string{"ctlDerefDouble(ref ж<defined> pp)", "(pp.Value).inner.Set(1);"}},
		{"ctlDerefCall", []string{"(get(p).Value).inner.Set(1);"}},
		{"ctlBoxBufferReset", []string{"(w).st.buf.Reset();"}},
		{"ctlParenSet", []string{"(m).@base.inner.ParenSet(5);"}},
		{"ctlIndexSet", []string{"(ap)[1].@base.inner.Set(5);"}},
		{"ctlIndexElemKeep", []string{"ap.at<mid>(1).Keep(7);"}},
		{"ctlIndexElemAddress", []string{"return ap.at<mid>(1);"}},
		{"ctlIndexSlice", []string{"Ꮡ((sp), 1).Ꮡbase.Ꮡinner.Add(1);", "var g = Ꮡ((sp), 0).Ꮡbase.Ꮡinner.Set;",
			"Ꮡ((sp), 1).Ꮡbase.Ꮡinner.Keep(6);"}},
	}

	// A type parameter's array: a generic function's header does not end in `(`, so its lines are read off the unit.
	for _, want := range []string{"tp.at<mid>(1).Ꮡbase.Ꮡinner.Keep(v);", "return tp.at<mid>(1);",
		"(p?.Box).at<mid>(1).Ꮡbase.Ꮡinner.Keep(v);", "Ꮡa.at<mid>(1).Ꮡbase.Ꮡinner.Keep(v);",
		"ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);"} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("type parameter array: want %q in the unit", want)
		}
	}

	for _, control := range controls {
		body := emittedFunctionBody(t, mainCs, control.function)

		for _, want := range control.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", control.function, want, body)
			}
		}
	}
}

// TestBoxReceiverVoidStatementAcrossPackagesAndTestVariants carries the box-receiver void statement through the two
// paths the receiver test does not: a box method declared in ANOTHER package of the module, whose class is read from
// that package's body, and a box void statement in an internal test file, converted by the -tests driver, whose test
// variant holds the production file's tree as well.
func TestBoxReceiverVoidStatementAcrossPackagesAndTestVariants(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFiles(t, appDir, map[string]string{
		"go.mod": "module example.com/boxvariants\n\ngo 1.23\n",
		"lib/lib.go": `package lib

var Kept *Inner

type Inner struct{ V int }

func (i *Inner) Keep(v int) {
	i.V = v
	Kept = i
}
`,
		"main.go": `package main

import (
	"sync"

	"example.com/boxvariants/lib"
)

type st struct {
	mu sync.Mutex
	in lib.Inner
}

type wrap struct{ st }

func viaForeignKeep(w *wrap) {
	(*w).st.in.Keep(1)
}

func twinForeignKeep(w *wrap) {
	w.st.in.Keep(1)
}

func main() {
	viaForeignKeep(&wrap{})
	twinForeignKeep(&wrap{})
}
`,
		"main_test.go": `package main

import "testing"

func viaTestLock(w *wrap) {
	(*w).st.mu.Lock()
}

func twinTestLock(w *wrap) {
	w.st.mu.Lock()
}

func viaTestForeignKeep(w *wrap) {
	(*w).st.in.Keep(2)
}

func twinTestForeignKeep(w *wrap) {
	w.st.in.Keep(2)
}

func TestLock(t *testing.T) {
	w := &wrap{}
	viaTestLock(w)

	if w.mu.TryLock() {
		t.Fatal("the lock was taken on a copy")
	}

	twinTestLock(&wrap{})
	viaTestForeignKeep(w)
	twinTestForeignKeep(w)
}
`,
	})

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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "boxvariants", "main.cs"))
	sameBody(t, "production", mainCs, "ForeignKeep")

	// The -tests driver, as assemblyIdentity_test.go runs it.
	testsOut := t.TempDir()
	resetPackageState(&packages.Package{})
	packageNamespace = "go"

	testOptions := Options{
		goRoot:              goRoot,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		convertTests:        true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
	}

	saved := hasSiblingInternalTestFiles
	hasSiblingInternalTestFiles = true
	t.Cleanup(func() { hasSiblingInternalTestFiles = saved })

	if err := processTestConversion(appDir, testsOut, testOptions); err != nil {
		t.Fatalf("processTestConversion: %v", err)
	}

	emitted, err := filepath.Glob(filepath.Join(testsOut, "*.cs"))

	if err != nil || len(emitted) == 0 {
		t.Fatalf("the -tests driver wrote no C# (%v)", err)
	}

	var all strings.Builder

	for _, path := range emitted {
		data, err := os.ReadFile(path)

		if err != nil {
			t.Fatal(err)
		}

		all.Write(data)
	}

	sameBody(t, "-tests", all.String(), "TestLock")
	sameBody(t, "-tests", all.String(), "TestForeignKeep")
}

// sameBody fails unless the explicit form "via"+shape converts to its implicit twin's body, its own name aside, and
// spells no box over a copy.
func sameBody(t *testing.T, driver, cs, shape string) {
	t.Helper()

	explicit := strings.ReplaceAll(emittedFunctionBody(t, cs, "via"+shape), "via"+shape, "F")
	implicit := strings.ReplaceAll(emittedFunctionBody(t, cs, "twin"+shape), "twin"+shape, "F")

	if explicit != implicit {
		t.Errorf("%s via%s: the explicit form converts to\n%s\nnot its implicit twin's\n%s", driver, shape, explicit, implicit)
	}

	if strings.Contains(explicit, "Ꮡ((") {
		t.Errorf("%s via%s: a box over a copy in\n%s", driver, shape, explicit)
	}
}
