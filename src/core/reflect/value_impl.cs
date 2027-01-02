// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are derived from or inspired by Go, whose notices they carry (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - The flag guards, Append and AppendSlice: DERIVED FROM src/reflect/value.go, Go 1.26.11, funcs Append,
//   AppendSlice; methods flag.mustBe, flag.mustBeExportedSlow, flag.mustBeAssignable, flag.mustBeAssignableSlow. Go's
//   bodies.
// - The Value members value.cs displaces here: INSPIRED BY src/reflect/value.go, Go 1.26.11, funcs ValueOf,
//   unpackEface, valueInterface, TypeAssert, Copy, Zero, New, NewAt, MakeSlice, SliceAt, MakeMap, MakeChan,
//   MakeMapWithSize, valueMethodName, Select; methods Value.Interface, Value.Bool, Value.Int, Value.Uint,
//   Value.Float, Value.Complex, Value.String, Value.IsNil, Value.Index, Value.Slice, Value.Slice3, Value.Cap,
//   Value.SetLen, Value.SetCap, Value.Grow, Value.extendSlice, Value.IsZero, Value.Elem, Value.Addr, Value.Bytes,
//   Value.SetBytes, Value.runes, Value.setRunes, Value.NumField, Value.Field, Value.UnsafePointer, Value.Pointer,
//   Value.UnsafeAddr, Value.InterfaceData, Value.Set, Value.Close, Value.SetBool, Value.SetInt, Value.SetUint,
//   Value.SetFloat, Value.SetComplex, Value.SetString, Value.SetPointer, Value.SetZero, Value.Call, Value.Method, Value.CallSlice,
//   flag.mustBeExported, Value.Type, Value.recv, Value.send, Value.Convert, Value.MethodByName, Value.Clear. The same
//   contract over the boxed managed value: Go's guards, panics and doc comments are kept, the reads and writes go
//   through golib's GoReflect bridge; where a body departs from Go's shape its own comment says so.
// - The map members: INSPIRED BY src/reflect/map.go, Go 1.26.11, func MapOf; methods Value.MapRange, Value.MapKeys,
//   Value.MapIndex, Value.SetMapIndex, MapIter.Next, MapIter.Key, MapIter.Value, MapIter.Reset, Value.SetIterKey,
//   Value.SetIterValue, rtype.Key. The same contract over managed maps.
// - The Type members: INSPIRED BY src/reflect/type.go, Go 1.26.11, funcs toType, TypeFor, implements,
//   haveIdenticalUnderlyingType, PointerTo, ArrayOf, SliceOf, FuncOf, ChanOf, StructOf; methods Kind.String,
//   rtype.Name, rtype.PkgPath, rtype.Elem, rtype.Len, rtype.NumField, rtype.NumMethod, interfaceType.Method,
//   rtype.Field, structType.FieldByIndex, structType.FieldByName, structType.FieldByNameFunc, rtype.Implements, rtype.ChanDir, rtype.NumIn,
//   rtype.In, rtype.NumOut, rtype.Out, rtype.IsVariadic. The same contract over descriptors synthesized from managed
//   types.
// - Swapper: INSPIRED BY src/reflect/swapper.go, Go 1.26.11, func Swapper. The same swap, through golib's slice
//   indexer.
// - GoLinknameTypedmemmove: INSPIRED BY src/runtime/mbarrier.go, Go 1.26.11, func reflect_typedmemmove (the body a
//   //go:linkname pull of reflect.typedmemmove reaches in Go). The same copy of one value of the descriptor's type,
//   through NewAt's resolution and Value.Set; a pointer that resolution cannot reach is refused by name.
// - GoLinknameMapiterinit, GoLinknameMapiternext, GoLinknameMakemap, GoLinknameMapassign, GoLinknameMapaccess,
//   GoLinknameUnsafeNew: INSPIRED BY src/runtime/linkname_shim.go, Go 1.26.12, funcs reflect_mapiterinit,
//   reflect_mapiternext; src/runtime/map.go, funcs reflect_makemap, reflect_mapaccess, reflect_mapassign;
//   src/runtime/malloc.go, func reflect_unsafe_New (the bodies those pulls reach in Go). The same contracts through
//   reflect's own MapRange, MakeMapWithSize, SetMapIndex, MapIndex and New; an entry's word is a copy of the entry.
// - GoLinknameUnsafeNewArray, GoLinknameTypedslicecopy: INSPIRED BY src/runtime/malloc.go, Go 1.26.12, func
//   reflect_unsafe_NewArray, and src/runtime/mbarrier.go, func reflect_typedslicecopy (the bodies those pulls reach in
//   Go). The same contracts through reflect's own MakeSlice, SliceAt and Copy.
// - GoLinknameTypelinks, makeReflectValue, unwrapShell, makeTypedValue, packInterfaceValue, the token helpers,
//   canonType, tryConvertOnlyShape, fieldByMatch, the haveIdentical*Shape helpers and the other unexported
//   helpers: original go2cs code. The managed-model machinery the members call, golib's GoReflect bridge beneath
//   them.

using go.golib;
using go;
using go.@internal;
using GoSigDims = go.golib.GoSigDims;
using System;
using System.Collections;
using System.Reflection;
using abi = go.@internal.abi_package;
using strconv = go.strconv_package;
using @unsafe = go.unsafe_package;
// value.cs declares this alias file-scoped, so a member MOVED here for hand-owning cannot see it.
// Spelled identically to the emission so the displaced signature matches the generated one exactly.
using ꓸꓸꓸValue = go.variadic<go.reflect_package.Value>;

// Hand-finished conversion (the reflection bridge — Phase 4, value side). Go's reflect.Value reads the
// value through v.ptr as flat memory at computed field/element offsets — reinterpreting an interface's
// data word — which has no managed form. Instead, reflect.Value carries the boxed managed value
// DIRECTLY (a companion `partial struct Value { object boxed }` field), and the value-reader methods
// read it with System.Reflection + the golib container interfaces (IArray for slices/arrays, ж<T> for
// pointers). The entry (ValueOf/unpackEface) sets typ_ (the Phase-1 synthetic abi.Type, Kind_ from the
// managed System.Type) and the flag's Kind bits, so Kind()/IsValid()/CanAddr() keep working from
// value.cs (Type() is hand-owned below so it returns a CANONICAL reflect.Type). The converter skips
// these declarations via the manualConversionFuncs registry
// (go2cs/manualTypeOperations.go); this module marker also makes go2cs skip re-converting this file.
// INCREMENT 1: scalars, slices, arrays, pointers. Struct Field/NumField + map MapRange land next.
// See docs/phase4/DESIGN-reflection-bridge.md.

[module: GoManualConversion]

namespace go;

using static reflect_package;

partial class reflect_package {

// The managed backing for a Value: the boxed Go value this Value represents (null for the zero
// Value — or for a VALID typed-nil/nil-interface Value, distinguished by typ_/flag being set),
// plus, when the Value is ADDRESSABLE (flagAddr), the ж<T> box it ALIASES: every read goes
// through the box lazily (a write through another alias of the same box — poser.As's direct
// `x.Value = …` — must be visible to a later Interface() read), and Set writes through it.
partial struct Value : IGoDeepEquatable, go.golib.IReflectValueWords {
    [GoReflectCompanion] internal object? boxed;
    [GoReflectCompanion] internal object? addrBox;

    // The interface SHELL the value arrived in, when makeReflectValue unwrapped one (null otherwise).
    // An IDENTITY TOKEN only: Equals and GetHashCode below are its two readers, and no accessor
    // reads it. A value adapter boxes its wrapped value afresh per read, so two ValueOf calls over
    // ONE interface value carry two boxes; the shell is the one object both calls share, as the
    // data word is in Go.
    [GoReflectCompanion] internal object? shell;

    // The LIVE value this Value represents (read-through for an addressable Value). A Type.Method(i).Func is
    // carried unbound (GoReflect.LazyMethodFunc) and binds here, at its first use.
    internal object? live => addrBox is null ? (boxed is GoReflect.LazyMethodFunc lazy ? lazy.Func : boxed) : GoReflect.ReadPointerSlot(addrBox);

    // The words of `(*iface)(unsafe.Pointer(&v))`, a program's own read of a Value's first two words (golib's ValueHeaderBox).
    (object? Type, object? Storage, object? Held) go.golib.IReflectValueWords.HeaderSources => (typ_, addrBox, live);

    // Go compares two Values as structs: typ_, ptr and flag. Its ptr is the datum's ADDRESS -- an
    // addressable Value's slot, a pointer-shaped value itself (pointer, map, chan, func,
    // unsafe.Pointer), or else a fresh allocation per ValueOf / MapKeys copy -- so two Values of one
    // type over different data never compare equal, and a copy of a Value always does. The managed
    // ptr is default! for every value-derived Value; the datum lives in the companions, so equality
    // compares their identity the way Go compares the address. The generated memberwise pair saw
    // only typ_, ptr and flag, so every two Values of one type and flag were equal and hashed alike
    // (mapstructure's map[reflect.Value]struct{} of a map's keys held ONE key). It steps aside for
    // this declaration (TypeGenerator.DeclaresOwnEquality). Two slots are compared as pointers are: each
    // Index(i) of a slice makes a box of its own over the one element.
    //
    // Stated limitation: Go converts an integer below 256 to an interface through its static
    // staticuint64s table, so reflect.ValueOf(5) == reflect.ValueOf(5) is true in Go; two managed
    // boxings are two identities, so it is false here. No measured consumer.
    public bool Equals(Value other) =>
        typ_ == other.typ_ && ptr == other.ptr && GoFlag == other.GoFlag &&
        Equals(addrBox, other.addrBox) &&
        (addrBox is not null || ReferenceEquals(Identity, other.Identity) || (PointerShapedDatum && Equals(boxed, other.boxed)));

    // DeepEqual of two Values compares the same three words: the type and the data are addresses to it. In Go one
    // address stands for every use of one constant, for each of the small numbers, for the empty string, the nil
    // slice and the zero value, and two managed boxings of one of these are two identities: values of the same words
    // are equal here. Stated limitation: they are not in Go when each was computed, as in ValueOf(n) == ValueOf(n)
    // for an int n of 300.
    bool IGoDeepEquatable.GoDeepEquals(object other) => other is Value value && (Equals(value) ||
        typ_ != nil && typ_ == value.typ_ && ptr == value.ptr && GoFlag == value.GoFlag &&
        addrBox is null && value.addrBox is null && SameWords(this, value));

    // SameWords tells whether two values of one type can be one constant, or one place read twice: the same bits, with no
    // pointer followed. v.Field(0) of a struct that is not addressable boxes its slice anew for each call, so two slices are
    // so as nil or as one window of one array, and two interfaces as nil or as one box.
    private static bool SameWords(Value x, Value y) {
        var kind = x.Kind();

        if (kind == String)
            return x.String() == y.String();

        if (kind == Slice)
            return x.IsNil() ? y.IsNil() : !y.IsNil() && x.Pointer() == y.Pointer() && x.Len() == y.Len() && x.Cap() == y.Cap();

        if (kind == Interface)
            return x.IsNil() ? y.IsNil() : ReferenceEquals(x.live, y.live);

        if (kind == Struct) {
            for (nint i = 0; i < x.NumField(); i++) {
                if (!SameWords(x.Field(i), y.Field(i)))
                    return false;
            }

            return true;
        }

        if (kind == Array) {
            for (nint i = 0; i < x.Len(); i++) {
                if (!SameWords(x.Index(i), y.Index(i)))
                    return false;
            }

            return true;
        }

        return Equals(x.live, y.live);
    }

    // The flag as Go has it. flagChanDirUnknown is the bridge's own note, and the way a Value was read decides on it: without
    // the mask reflect.ValueOf(m).MapIndex(k) == reflect.ValueOf(m[k]) was false for a map of channels.
    private uintptr GoFlag => (uintptr)flag & ~((uintptr)flagChanDirUnknown | (uintptr)flagDeclared);

    public override int GetHashCode() => global::go.golib.HashCode.Combine(
        typ_,
        ptr,
        GoFlag,
        addrBox?.GetHashCode() ?? 0,
        addrBox is not null ? 0 : PointerShapedDatum ? boxed?.GetHashCode() ?? 0 : System.Runtime.CompilerServices.RuntimeHelpers.GetHashCode(Identity));

    // The object whose identity stands for Go's data word: the shell the value arrived in, or else
    // the box itself.
    private object? Identity => shell ?? boxed;

    // A pointer-shaped kind held directly (not through a slot): its Go ptr IS the value, so two
    // Values of the same pointer, map, chan or func are equal -- compared by the value's own Go
    // identity (ж<T> by reference, map<K,V> and channel<T> by their backing, a delegate by target
    // and method), never by the box that carries it.
    private bool PointerShapedDatum =>
        (flag & flagIndir) == 0 && flag.kind() is var k &&
        (k == Ptr || k == Map || k == Chan || k == Func || k == UnsafePointer);
}

// makeReflectValue builds a Value carrying a boxed managed value, typed by its GO DYNAMIC type.
// typ_ is the Phase-1 synthetic abi.Type (Kind_ classified from the managed System.Type); the flag
// holds the Kind so Kind()/IsValid() resolve from value.cs unchanged. Used where Go derives the
// type from the VALUE (ValueOf, interface Elem); slot-derived Values use makeTypedValue.
//
// The value may arrive inside an interface SHELL: a structural shell (`Δ<iface>ᴛObj`, or the
// generic `Δ<iface><T>`), a value adapter (`<pkg>_<Type>ᴠ<iface>`) or a pointer adapter. Go's
// dynamic value is the WRAPPED one, so the Value is built over it here, once, and every accessor
// reads what it reads for the same value held directly. Kind() and Type() already resolved
// through the shell; the accessors read the box, and a named slice or map behind a shell printed
// EMPTY, Len answered 0 and Int died on a cast. The shell stays on the Value as its identity
// token only (see Value.shell).
internal static Value makeReflectValue(object? boxed) {
    if (boxed is null) {
        return new Value(nil);
    }
    object datum = unwrapShell(boxed);
    var t = abi.TypeOf(datum);
    var v = new Value(t, default!, ((flag)(uintptr)(uint8)GoReflect.KindOf(GoReflect.GoDynamicTypeOf(datum))));
    if (datum is go.golib.NamedTypeValue named) {
        v.boxed = named.Value; // t is the type beside it (packInterfaceValue)
        return v;
    }
    v.flag |= flagDeclared;
    v.boxed = datum;
    v.shell = ReferenceEquals(datum, boxed) ? null : boxed;
    return v;
}

// unwrapShell returns the Go dynamic value an interface shell stands in for, or boxed itself when
// it is no shell. The order is IsNil's: the structural chain first, then one adapter. A shell
// around a NIL keeps the WHOLE shell, as golib's own unwrap rule does: no value exists to stand
// in for it, and the type lives on the shell alone. A shell or adapter over a null FUNC is the one
// nil that has a stand-in: the canonical nil func of its type (GoReflect.NilFuncOf), the datum a
// nil func held directly already is.
internal static object unwrapShell(object boxed) {
    object cur = boxed;
    while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter) {
        cur = interfaceAdapter.Value;
    }
    return cur switch {
        IжAdapter { Box: not null } pointerAdapter => pointerAdapter.Box,
        IValueAdapter { Value: not null } valueAdapter => valueAdapter.Value,
        IGoAdapter => (object?)GoReflect.NilFuncOf(cur) ?? boxed,
        _ => cur
    };
}

// makeTypedValue builds a Value typed by a STATIC slot type (a struct field's declared type, a
// slice's element type, a func's out type) — Go's rule for every slot-derived Value: an
// interface-typed slot reports Kind Interface regardless of the dynamic value, and a nil-valued
// slot is a VALID nil Value of the slot's kind (never the invalid zero Value). inheritRO carries
// the parent's read-only bits (Go's flagRO stickiness).
internal static Value makeTypedValue(object? boxed, System.Type staticType, nint[]? arrayDims, flag inheritRO, GoChanDir chanDir = GoChanDir.Unstamped, nint[]? keyDims = null) {
    return makeTypedValue(boxed, staticType, arrayDims, inheritRO, chanDir == GoChanDir.Unstamped ? null : new[] { chanDir }, keyDims);
}

// Increment D: the chain form. A channel FIELD's nested directions and element dims arrive here
// from the field's cargo; the scalar form above is every pre-D caller's entry and lifts to it.
internal static Value makeTypedValue(object? boxed, System.Type staticType, nint[]? arrayDims, flag inheritRO, GoChanDir[]? chanDirChain, nint[]? keyDims) {
    var t = abi.synthType(staticType, arrayDims, null, chanDirChain, keyDims);
    var v = new Value(t, default!, ((flag)(uintptr)(uint8)GoReflect.KindOf(staticType)) | ((flag)(inheritRO & (flag)(flagRO | flagDeclared))));
    v.boxed = boxed;
    return v;
}

// Set on a Value of an unnamed channel type whose direction the bridge does not know. It lies in the bits of a method's
// number, which only a Value with flagMethod has, and never a channel.
internal static readonly flag flagChanDirUnknown = (flag)(uintptr)(1U << 30);

// Set on a Value that a variable of the program holds, from ValueOf on through the elements, fields and pointees read from it.
// Where its type names a defined interface type, []main.Any, it goes back into an interface as the program would put it there
// (golib's DeclaredType), and a Value that reflect made from a type as a NamedTypeValue.
internal static readonly flag flagDeclared = (flag)(uintptr)(1U << 29);

// inherited is what a Value read out of v takes over: whether it is read-only, and flagDeclared.
internal static flag inherited(Value v) => (flag)(v.flag.ro() | (flag)(v.flag & flagDeclared));

// withoutChanDir marks a Value read out of an element, a pointee or a func result, if it is a channel: the container's
// managed type says channel<T>, and neither it nor its descriptor says which direction Go's type has.
internal static Value withoutChanDir(Value v) {
    if (v.typ_ != nil && v.kind() == Chan && v.typ_.Value.chanDirChain is not { Length: > 0 } && !GoReflect.HasGoName(v.typ_.Value.sysType)) {
        v.flag |= flagChanDirUnknown;
    }
    return v;
}

// isNilGoValue answers Go nilness for a boxed container/pointer/func value — since 2026-08-18 a
// direct delegation to golib's GoReflect.IsNilGoValue, where the rule moved so
// internal/reflectlite's mirror IsNil reads the SAME nilness (its own switch lacked the
// generated-operator probe, so a nil slice/chan read out of a struct field answered NOT nil —
// reflectlite's TestIsNil rows).
internal static bool isNilGoValue(object? cur) {
    return GoReflect.IsNilGoValue(cur);
}

// ValueOf returns a new Value initialized to the concrete value stored in the interface i.
public static Value ValueOf(any i) {
    return i == default! ? new Value(nil) : makeReflectValue(i);
}

internal static Value unpackEface(any i) {
    return ValueOf(i);
}

} partial class reflectᴛValue {

// Interface returns v's current value as an interface{}. A valid typed-nil pointer Value
// yields its canonical nil box — a NON-nil `any` holding `(*T)(nil)`, exactly Go's packEface
// (the type is never erased to a bare null one call after X2 restored it).
public static any /*i*/ Interface(this Value v) {
    return valueInterface(v, true);
}

} partial class reflect_package {

// valueInterface carries Go's two preconditions, and the `safe` parameter is what selects between
// them — it was accepted and IGNORED here, which is why an unexported field's value could be handed
// out through Interface() when Go refuses it (reflect's own TestUnexported).
//
// The distinction the parameter draws is not incidental: reflect calls valueInterface(v, FALSE)
// from its own internals — Field/MapIndex walks that legitimately read read-only values — and
// valueInterface(v, TRUE) from Value.Interface(), the exported door. Collapsing the two either lets
// the read-only value escape to a caller (what happened) or breaks reflect's internal walks. Go's
// text is embedded verbatim because reflect's tests match on it.
internal static any /*i*/ valueInterface(Value v, bool safe) {
    if (v.flag == 0) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Interface"u8, Invalid)));
    }
    if (safe && (flag)(v.flag & flagRO) != 0) {
        throw panic("reflect.Value.Interface: cannot return value obtained from unexported field or method");
    }
    return packInterfaceValue(v);
}

// TypeAssert is semantically equivalent to:
//
//	v2, ok := v.Interface().(T)
//
// Hand-owned to that DEFINITION. Go 1.25 implements it by reinterpreting the Value's data word through unsafe:
// for an interface T it fabricates an eface `abi.EmptyInterface{Type: v.typ(), Data: nil}` and asserts that, and
// for a concrete T it compares descriptors and reads `*(*T)(v.ptr)`. Managed storage has no data word. The
// fabricated eface was a dereference of an order token, and it panicked on every Go 1.26 json, asn1, gob and xml
// marshal path, all of which call TypeAssert. The descriptor compare would also have read a dimless
// TypeFor[[2]int]() against a value-built [2]int as different types.
//
// Go's own two preconditions come first, with TypeAssert's texts: an invalid Value, and a read-only one (Go refuses
// those before Interface() would, under its own name). The general answer is the Value's interface value
// (valueInterface, the one Interface() answers) asserted by golib's ordinary Go type assertion. Two arms keep Go's
// ALLOCATION profile, which reflect's TestTypeAssertAllocs measures. An addressable Value's interface value is a
// fresh box per read, which Go does not pay:
//   - a CONCRETE T reads the slot itself, `ж<T>.Value`, or unboxes the stored value. Anything else takes the
//     general answer, so a match is never decided on the C# type alone;
//   - an INTERFACE T over a concrete Value decides on the TYPE first (builtin.TypeImplements, the cached method-set
//     probe `_<T>` itself uses). That is Go's nil-data eface probe, so a failing assertion allocates nothing.
public static (T, bool) TypeAssert<T>(Value v) {
    if (v.flag == 0) {
        throw panic(Ꮡ(new ValueError("reflect.TypeAssert"u8, Invalid)));
    }
    if ((flag)(v.flag & flagRO) != 0) {
        throw panic("reflect.TypeAssert: cannot return value obtained from unexported field or method");
    }
    if ((flag)(v.flag & flagMethod) != 0) {
        v = makeMethodValue("TypeAssert"u8, v);
    }
    if (v.kind() != Interface && typeof(T) != typeof(object)) {
        if (!typeof(T).IsInterface) {
            if (v.typ_ != nil && GoReflect.IsBuiltOverCarrier(v.typ_.Value.sysType)) {
                return valueInterface(v, false)._<T>(ᐧ, []);
            }
            if (v.addrBox is ж<T> box) {
                return (box.Value, true);
            }
            if (v.addrBox is null && v.boxed is T value) {
                return (value, true);
            }
        }
        else if (!global::go.builtin.TypeImplements<T>(v.typ_ == nil ? null : v.typ_.Value.sysType)) {
            return (default!, false);
        }
    }
    return valueInterface(v, false)._<T>(ᐧ, []);
}

// packInterfaceValue is the bridge's packEface: it builds the interface value for v, and Go's
// rule for that is entirely about the TYPE half. An eface carries (type, data word), so a
// POINTER-kinded Value whose data word is nil packs as a NON-nil interface holding
// (type=*T, value=nil) — Go's typed nil. Managed storage has no data word to keep the type
// beside: a *T slot physically holds C# `null`, and handing that straight out ERASES the type.
// Everything downstream then reads the nil INTERFACE instead: `i == nil` answers true, `%T`
// prints <nil>, and `i.(Iface)` takes the failure arm — so a method written to handle its nil
// receiver never runs. That last one is not hypothetical; it is the whole of
// `func (x *Int) GobEncode() { if x == nil { … } }`, which encoding/gob reaches as
// `v.Interface().(GobEncoder)` for every zero-filled element of a `make([]*Int, 1)`.
//
// So a null read out of a POINTER-kinded slot is re-encoded as the CANONICAL typed nil for
// that slot's static type — ж<T>.NilBox, the one instance `reflect.Zero` of a pointer kind
// already yields (GoReflect.ZeroValueOf) and every emitted nil→*T conversion already produces.
// One nil encoding system-wide; this is the READ path joining the encoding the write path and
// the fabrication path have always used. Because it is that same instance, the packed value
// also compares equal to a language-level `(*T)(nil)` and asserts through the ordinary witness
// machinery — nothing here is a second nil representation.
//
// POINTER KINDS ONLY. An interface- or func-typed slot holding null IS the nil interface / nil
// func — Go packs THAT as the nil eface, and re-encoding it would invert the bug rather than
// fix it. A slot whose static type resolves to no canonical nil (a shape with neither ж<T>'s
// NilBox nor a generated wrapper's NilInstance) keeps the null it had, so this can only ever
// ADD type information, never substitute a wrong one.
internal static any /*i*/ packInterfaceValue(Value v) {
    any packed = packDatum(v);
    // A type that reflect built over a defined interface type, []main.Any, keeps its name beside the value.
    return packed is null or NilFuncValue || v.typ_ == nil ? packed! : go.golib.NamedTypeValue.Of(packed, interfaceSysType(v), (flag)(v.flag & flagDeclared) != 0);
}

// interfaceSysType is the managed type that names v's Go type where v goes into an interface. A *<-chan int and a func(<-chan int) have
// the direction beside the managed type in their descriptor (GoReflect.ChanDirections.cs), and no value of theirs says it. A channel does.
private static System.Type? interfaceSysType(Value v) {
    ref var t = ref v.typ_.Value;
    return t.sysType is { } st && (t.chanDirChain is not null && v.kind() == Pointer || t.funcInChanDirs is not null || t.funcOutChanDirs is not null)
        ? GoReflect.StateChanDirections(st, t.chanDirChain, t.funcInChanDirs, t.funcOutChanDirs)
        : t.sysType;
}

private static any /*i*/ packDatum(Value v) {
    object? cur = v.live;
    if (cur is not null) {
        if (v.addrBox is not null && ownsArrayStorage(cur)) {
            // An array (or a struct holding one) boxed out of its slot still shares the slot's backing, so the box is no
            // copy: a later in-place Set or SetZero of the slot reached the interface value. Clone() is packEface's one
            // malloc here, and it charges the counter itself.
            return ((ICloneable)cur).Clone();
        }
        if (v.addrBox is not null && copiesAddressableValue(v.kind()) && cur.GetType().IsValueType) {
            // Go's packEface copies an ADDRESSABLE value of an indirect type into a fresh allocation, so a later
            // Set cannot reach the interface value it returned: one malloc, which reflect's TestTypeAssertAllocs
            // asserts (TypeAssert[any](ValueOf(&val).Elem()) wants exactly 1). The read above made that same one
            // copy, a fresh box of the slot's value, outside golib's allocation sites, so the counter never saw
            // it and testing.AllocsPerRun reported 24 BYTES against Go's count of 1. It is charged here, once.
            AllocationCounter.Count();
        }
        // A NIL slice or map whose type carries array lengths packs as the interned box that carries them, the one a
        // converted conversion of the same nil into an interface yields (GoReflect.NilContainerBoxOfDims): a fresh box
        // of a nil slice<T> or map<K, V> has no backing or store to measure, so the interface value read [][?]uint8.
        if (v.typ_ != nil && (v.typ_.Value.arrayDims is { Length: > 0 } || v.typ_.Value.keyDims is { Length: > 0 }) &&
            cur is ISlice { IsNil: true } or IMap { IsNil: true }) {
            return GoReflect.NilContainerBoxOfDims(cur, v.typ_.Value.arrayDims, v.typ_.Value.keyDims);
        }
        // A channel read out of a `<-chan T` slot that nothing was stored in (var w struct{ Done <-chan T }) names its
        // direction in v's type only. Go's eface holds the type, and interface equality compares it (channel<T>.GoEquals), so
        // the value takes the direction along: without it v.Interface() == any((<-chan T)(nil)) read false.
        if (cur is IChannel { Direction: GoChanDir.Unstamped } channel && v.typ_ != nil && v.typ_.Value.chanDirChain is { Length: > 0 } chain &&
            !ChanCargo.SameDirections(channel.Cargo?.DirChain, chain)) {
            return GoReflect.WithChanCargo(cur, ChanCargo.Of(chain, channel.Cargo?.ElemDims));
        }
        // A nil channel read out of a []<-chan T has no direction in v's type either: its slice's managed type names none
        // (withoutChanDir). It goes into the interface as a nil channel of ANY direction, so that comparing it with
        // any((<-chan T)(nil)), and asserting it to <-chan T, answer as Go does. Go's answer for the other two is false.
        if ((flag)(v.flag & flagChanDirUnknown) != 0 && cur is IChannel { Direction: GoChanDir.Unstamped } unstamped && isNilGoValue(cur)) {
            return GoReflect.WithChanCargo(cur, ChanCargo.Unknown(unstamped.Cargo));
        }
        return cur;
    }
    Kind k = v.kind();
    // A nil FUNC packs as (type=func-type, value=nil) exactly as a nil pointer does — the
    // delegate-shaped half of the one-nil-encoding rule (GoReflect.CanonicalNilFunc; a null
    // delegate slot is correct IN the slot and type-erasing in interface space, where `%T`
    // must print `func(int8, int32)` — reflectlite's TestFunctionValue/TestTypes rows).
    if (k == Func) {
        System.Type? ft = v.typ_ == nil ? null : interfaceSysType(v);
        return (ft is null ? null : (flag)(v.flag & flagDeclared) != 0 ? GoReflect.DeclaredNilFunc(ft) : GoReflect.CanonicalNilFunc(ft))!;
    }
    if (k != Pointer && k != UnsafePointer) {
        return cur!;
    }
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    return (st is null ? null : GoReflect.CanonicalNilPointer(GoReflect.IsBuiltOverCarrier(st) ? GoReflect.StoredTypeOf(st) : st))!;
}

// Whether Go's Interface() of an ADDRESSABLE Value of kind k copies the datum (packEface's IfaceIndir arm). A
// pointer-shaped kind is stored in the interface word itself, and an Interface-kind slot is returned as the
// interface it holds (valueInterface's special case, before packEface), so neither allocates in Go.
private static bool copiesAddressableValue(Kind k) =>
    k != Ptr && k != Map && k != Chan && k != Func && k != UnsafePointer && k != Interface;

// storedDatum is what a reflect WRITE path stores for x into a slot of kind slotKind. An INTERFACE
// slot takes the interface packing of x -- packInterfaceValue, the same re-encoding Interface()
// applies -- so a nil pointer or nil func read out of a struct FIELD (typed in typ_, null in its
// datum) lands as Go's typed nil (type=*T, value=nil) rather than as the nil interface. Set and
// SetMapIndex marshalled the raw datum, so `%T` of the stored value read <nil> where Go reads
// *main.Nested (mapstructure's decodeMapFromStruct, which stores a nil *Nested field with
// SetMapIndex). Append writes through Set. Any other slot keeps the datum: a typed nil is an
// INTERFACE-space encoding, and a *T slot holds the plain null.
internal static object? storedDatum(Value x, Kind slotKind, System.Type slotType) =>
    slotKind == Interface ? packInterfaceValue(x) : transferDatum(x, slotType);

// transferDatum is the datum a value takes when it leaves an ADDRESSABLE location for another one (a map entry, a
// channel, a call argument). Go copies the value there. A managed array (or a struct holding one) read out of its
// slot is a second handle on the slot's backing, so it is cloned: a later in-place store to the slot (Set, SetZero,
// which assign into the existing array since the in-place reassignment) would otherwise reach the stored value.
// encoding/gob's decodeMap reuses one reflect.New element and zeroes it after every SetMapIndex.
//
// A channel read out of a `<-chan T` field names its direction in x's type only. Into a slot of a DEFINED channel type
// (`type C chan T`), or of one whose direction the caller knows, the value carries it along, so the marshalling refuses the
// pair as Go does. An unnamed slot's own direction is not known at every one of these writes, so nothing is added there.
internal static object? transferDatum(Value x, System.Type slotType, GoChanDir slotDir = GoChanDir.Unstamped) {
    object? cur = x.live;
    if (GoReflect.ChanCarrierDirection(slotType) is var carried && carried != GoChanDir.Unstamped) {
        (slotType, slotDir) = (GoReflect.StoredTypeOf(slotType), carried);
    }
    if (cur is IChannel { Direction: GoChanDir.Unstamped } channel && typeof(IChannel).IsAssignableFrom(slotType) && (slotDir != GoChanDir.Unstamped || GoReflect.HasGoName(slotType)) &&
        x.kind() == Chan && chanDirChainOfReflectType(x.Type()) is { Length: > 0 } chain && chain[0] is GoChanDir.Send or GoChanDir.Recv) {
        return GoReflect.WithChanCargo(cur, ChanCargo.Of(chain, channel.Cargo?.ElemDims));
    }
    return copiedDatum(x);
}

// copiedDatum is x's datum as Go reads it out of the variable x is: an array, or a struct with one, in storage of its own.
internal static object? copiedDatum(Value x) {
    object? cur = x.live;
    return x.addrBox is not null && ownsArrayStorage(cur) ? ((ICloneable)cur).Clone() : cur;
}

// refusesInterfaceSource reports whether Go refuses to assign x to a slot of slotType because of x's DECLARED type.
// A Value read out of an interface-typed field, element or variable has that interface as its type, and Go's assignTo
// asks it alone: the methods of the value held do not count, and neither does its being nil. The marshalling below sees
// the held value only, so a zeroer holding a Stringer was stored into a Stringer slot, and an any holding an int into an
// int slot, where Go panics.
//
// Go refuses too where the two types differ only in the name of a defined interface type: a []interface {} for a slot of
// type []main.Any. Both are stored as slice<object>, so the marshalling below sees one type.
internal static bool refusesInterfaceSource(Value x, System.Type slotType, ж<abi.Type>? Ꮡslots) {
    // The direction of a channel slot is not asked here, but by the marshalling (openChanDir): a chan int goes into a <-chan int.
    if (GoReflect.IsBuiltOverCarrier(slotType)) {
        GoChanDir[]? chain = null, ins = null, outs = null;
        GoReflect.SplitChanDirections(ref slotType, ref chain, ref ins, ref outs);
    }
    if (x.kind() != Interface && x.typ_ != nil && x.typ_.Value.sysType is { } given && given != slotType &&
        (GoReflect.IsBuiltOverCarrier(given) || GoReflect.IsBuiltOverCarrier(slotType)) && GoReflect.StoredTypeOf(given) == GoReflect.StoredTypeOf(slotType) &&
        (x.typ_.Value.exact || Ꮡslots is not null && !Ꮡslots.IsNilPointer && Ꮡslots.Value.exact || !GoReflect.TypesMeet(given, slotType))) {
        return true;
    }
    if (x.kind() != Interface || x.typ_.Value.sysType is not { } declared) {
        return false;
    }
    declared = GoReflect.StoredTypeOf(declared);
    slotType = GoReflect.StoredTypeOf(slotType);
    if (declared == slotType || slotType == typeof(object)) {
        return false;
    }
    return !slotType.IsInterface || !GoReflect.GoImplements(slotType, declared);
}

// The type Go names when it refuses x: x's own. For an interface-typed x that is the interface, not what it holds, and a
// channel's has its direction, which only the Value's type has.
internal static string sourceTypeName(Value x) =>
    x.kind() == Interface || x.kind() == Chan || x.typ_ != nil && GoReflect.IsBuiltOverCarrier(x.typ_.Value.sysType) ? (string)x.Type().String() : GoReflect.GoTypeName(x.live?.GetType());

private static bool ownsArrayStorage([System.Diagnostics.CodeAnalysis.NotNullWhen(true)] object? datum) =>
    datum is IArray and not ISlice or IGoValueClone;

} partial class reflectᴛValue {

// mustBeKind is Go's per-accessor kind check. Go writes it inline in each accessor — a switch whose
// default is `panic(&ValueError{"reflect.Value.X", v.kind()})` — and reflect's own tests assert the
// resulting text ("call of reflect.Value.Bool on float64 Value"), so the ValueError carries both the
// method name and the offending kind rather than a message built here.
//
// WHY THIS IS NOT MERELY A MISSING CHECK. Without it these accessors did not fail to panic; they
// failed in three DIFFERENT wrong ways, measured against go1.23.12: Bool() reached `(bool)cur!` and
// threw a raw InvalidCastException, which is NOT a Go panic and which `recover()` cannot catch — so a
// caller that Go lets recover from instead died, taking the process with it. Int() and Len() answered
// quietly with a wrong value, which is worse than dying. A Go panic is recoverable by contract; that
// is the property being restored here, not just the message.
//
// WHY THE PARAMETERS ARE SPANS. Every caller passes a "…"u8 literal and a fixed kind list, and this
// runs on EVERY accessor call, so it must cost nothing when the kind is accepted: Go's inline switch
// allocates nothing. As `@string method, params ΔKind[] accepted` it paid two heap objects per call:
// a fresh @string copied from the literal (a counted golib allocation) and the params array (an
// uncounted one that AllocsPerRun's byte cross-check still sees). Measured at fa18863b94 by a
// stack-attributed counter: that @string was the whole of encoding/binary's TestSizeAllocs 1-per-run
// for its slice and array forms, and 33 of TestAppendAllocs' 75. As spans, the literal is copied into
// a @string only on the panic path.
internal static void mustBeKind(this Value v, ReadOnlySpan<byte> method, params ReadOnlySpan<Kind> accepted) {
    Kind k = v.kind();
    foreach (Kind a in accepted) {
        if (k == a) {
            return;
        }
    }
    throw panic(Ꮡ(new ValueError(method, k)));
}

public static bool Bool(this Value v) {
    v.mustBeKind("reflect.Value.Bool"u8, reflect_package.Bool);
    object? cur = v.live;
    if (cur is bool b) {
        return b;
    }
    // A named bool type unwraps to its underlying (the read mirror of SetBool).
    if (cur is not null && GoReflect.TryUnwrapWrapperValue(cur, out object? unwrapped) && unwrapped is bool ub) {
        return ub;
    }
    return (bool)cur!;
}

public static int64 Int(this Value v) {
    v.mustBeKind("reflect.Value.Int"u8, reflect_package.Int, Int8, Int16, Int32, Int64);
    return numericValue(v.live) switch {
        nint n => (int64)n,
        int i => i,
        long l => l,
        short s => s,
        sbyte b => b,
        var n => System.Convert.ToInt64(n)
    };
}

public static uint64 Uint(this Value v) {
    v.mustBeKind("reflect.Value.Uint"u8, reflect_package.Uint, Uint8, Uint16, Uint32, Uint64, Uintptr);
    return numericValue(v.live) switch {
        nuint n => (uint64)n,
        uintptr up => (uint64)up.Value,
        uint u => u,
        ulong l => l,
        ushort s => s,
        byte b => b,
        var n => System.Convert.ToUInt64(n)
    };
}

public static float64 Float(this Value v) {
    v.mustBeKind("reflect.Value.Float"u8, Float32, Float64);
    return System.Convert.ToDouble(numericValue(v.live));
}

} partial class reflect_package {

// numericValue unwraps a NAMED numeric type (`type Celsius float64` → a [GoType("num:float64")] struct)
// to its underlying primitive so Int/Uint/Float can read it — a primitive (int/double/…) or golib
// uintptr is returned unchanged; a wrapper struct yields its single primitive field.
internal static object? numericValue(object? boxed) {
    if (boxed is null || boxed.GetType().IsPrimitive || boxed is uintptr) {
        return boxed;
    }
    foreach (FieldInfo f in boxed.GetType().GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)) {
        object? val = f.GetValue(boxed);
        if (val is not null && (val.GetType().IsPrimitive || val is uintptr)) {
            return val;
        }
    }
    return boxed;
}

} partial class reflectᴛValue {

public static complex128 Complex(this Value v) {
    v.mustBeKind("reflect.Value.Complex"u8, Complex64, Complex128);
    // golib complex64 is its own struct — an unbox-cast to Complex would throw; and a named
    // complex wrapper unwraps to its underlying first (the read mirror of SetComplex).
    object? cur = v.live;
    if (cur is not null && GoReflect.TryUnwrapWrapperValue(cur, out object? unwrapped)) {
        cur = unwrapped;
    }
    return cur switch {
        complex128 c => c,
        complex64 c64 => (complex128)c64,
        _ => (complex128)cur!
    };
}

public static @string String(this Value v) {
    // fmt only calls String() for Kind String; a boxed @string returns itself (a named string
    // wrapper unwraps), anything else the Go "<T Value>" placeholder.
    //
    // The live object may be a VALUE ADAPTER first. When a package boxes ANOTHER package's named
    // type into an interface and cannot see a GoImplement record for it, go2cs-gen mints a
    // `<pkg>_<Type>ᴠ<iface>` shell (IValueAdapter) around the value -- and Go's dynamic type is the
    // WRAPPED value, never the shell, which is why golib already unwraps here for `==`, type
    // asserts, type switches and %T. reflect did not, so a foreign named STRING reached the
    // placeholder below while Kind() -- which resolves through the type descriptor -- correctly
    // answered String. reflect.DeepEqual's string arm is `v1.String() == v2.String()`, so the
    // placeholder made two equal values compare UNEQUAL: net's TestResolveIPAddr/TCPAddr/UDPAddr
    // failed on `!reflect.DeepEqual(err, tt.err)` with both sides printing "unknown network l2tp".
    //
    // TryUnwrapWrapperValue cannot cover this: it demands a GoType-marked wrapper carrying a
    // private `m_value`, and an adapter shell is neither. A value whose Kind() says String must
    // never render "<T Value>".
    //
    // Only the zero Value is invalid. A nil pointer, func or interface also has no live object, and it has its type.
    // And only Kind String gives the text: an interface slot that holds a string is "<interface {} Value>".
    if (v.flag == 0) {
        return "<invalid Value>";
    }

    object? live = v.kind() == reflect_package.String ? v.live : null;

    if (live is IValueAdapter adapter) {
        live = adapter.Value;
    }
    if (live is @string s) {
        return s;
    }
    if (live is not null && GoReflect.TryUnwrapWrapperValue(live, out object? unwrapped) && unwrapped is @string us) {
        return us;
    }
    return (@string)("<" + v.Type().String().ToString() + " Value>");
}

// IsNil reports whether its argument v is nil (v must be a chan, func, interface, map, pointer, or slice).
// STRUCTURAL nil for pointers (INilPointer — the canonical typed-nil form): a heap box holding a
// nil value is a NON-nil pointer holding nil, and an adapter-held *T asks its receiver box.
// Slices/channels/named wrappers answer through their own generated `== nil` operator — the same
// nilness the emitted comparisons observe (isNilGoValue).
public static bool IsNil(this Value v) {
    v.mustBeKind("reflect.Value.IsNil"u8, Chan, Func, Map, reflect_package.Pointer, reflect_package.UnsafePointer, reflect_package.Interface, reflect_package.Slice);
    // An INTERFACE-kind value's nilness is a property of the INTERFACE, never of whatever
    // pointer it happens to carry: an interface holding a typed nil `(*T)(nil)` is a NON-nil
    // interface (Go packs (type=*T, value=nil) — packInterfaceValue's own encoding). The
    // unwrap below asked the POINTEE instead and inverted the answer, and IsZero for an
    // interface IS IsNil, so encoding/gob's `!state.sendZero && v.IsZero()` skipped the field
    // outright and its "gob: cannot encode nil pointer inside interface" path was unreachable
    // (TestNilPointerInsideInterface; the ReflectTypedNilInterface behavioral shape pins both
    // directions with the nil-interface control).
    if (v.kind() == reflect_package.Interface) {
        return v.live is null;
    }
    object? cur = v.live;
    while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter) {
        cur = interfaceAdapter.Value;
    }
    if (cur is IжAdapter { Box: not null } pointerAdapter) {
        cur = pointerAdapter.Box;
    }
    // A value-sourced adapter wrapping a NIL delegate (a named func type held in an interface)
    // is a non-null SHELL around a null wrapped value, as reflectPointerToken unwraps it too —
    // asked about the shell, a nil Greeter read as non-nil.
    if (cur is IValueAdapter valueAdapter) {
        cur = valueAdapter.Value;
    }
    return isNilGoValue(cur);
}

// Len returns v's length (v must be an Array, Chan, Map, Slice, String, or pointer-to-Array).
// A NAMED string unwraps to the string it wraps, exactly as String() does: every other named
// container answers through the golib interface its wrapper implements (a named slice is an
// IArray, a named map an IMap), but a `type NS string` wrapper implements none of them, so
// without this arm it fell to the 0 default — SILENTLY, because 0 is a real length. IsZero's
// String arm is `Len() == 0`, so that made every non-empty named string report itself ZERO,
// and encoding/gob then omitted such a field from the wire entirely.
public static nint Len(this Value v) {
    v.mustBeKind("reflect.Value.Len"u8, Array, Chan, Map, reflect_package.Slice, reflect_package.String, reflect_package.Pointer);
    object? cur = v.live;
    // Go's Ptr arm (lenNonSlice), mirroring Cap's one method up: pointer-to-array answers the
    // array TYPE's length; pointer-to-anything-else panics with Go's own text. The kind gate above
    // already admitted ΔPointer — HALF the arm had landed — but the switch below had no pointer
    // case, so every pointer Value fell to the `_ => 0` default: a SILENT wrong for ptr-to-array
    // ("Len = 0 want 3", TestValue_Len) and a missing panic for ptr-to-slice, both faces of the
    // same absent arm.
    if (v.kind() == reflect_package.Pointer) {
        var elem = v.typ().Elem();
        if (elem != nil && elem.Value.Kind() == abi.Array) {
            if (elem.Value.arrayDims is { Length: > 0 } dims) {
                return dims[0];
            }
            return cur is not null && GoReflect.ReadPointerSlot(cur) is IArray pa ? pa.Length : 0;
        }
        throw panic("reflect: call of reflect.Value.Len on ptr to non-array Value");
    }
    if (cur is not null && cur is not @string && v.kind() == reflect_package.String && GoReflect.TryUnwrapWrapperValue(cur, out object? unwrapped)) {
        cur = unwrapped;
    }
    return cur switch {
        @string s => s.Length,
        IArray a => a.Length,
        // A Go array held inline (a go.arrays member) is not an IArray; its reflection face is IGoInlineArray.
        global::go.golib.IGoInlineArray inline => inline.Length,
        IMap m => m.Length,
        // Go's Len covers Chan too — `len(ch)` is the count of buffered elements — and this arm was
        // simply missing, so every channel Value reported 0 while Cap answered correctly one method
        // away. Silent for the same reason the named-string arm above was: 0 is a real length. It
        // surfaced when Value.Recv started working and a test could finally ask what a channel it
        // had just drained still held.
        IChannel c => c.Length,
        _ => 0
    };
}

// Index returns v's i'th element (v must be an Array, Slice, or String). Slice elements are
// ALWAYS addressable (the shared backing store is the address — golib slices alias their T[]
// across struct copies); array elements are addressable iff the array Value is, routed through
// ж.at<E>() so a lazily-backed named-array wrapper materializes on the REAL storage (the
// pallocBits lesson). The element Value is typed by the STATIC element type and inherits the
// parent's read-only bits (Go flag stickiness).
public static Value Index(this Value v, nint i) {
    v.mustBeKind("reflect.Value.Index"u8, reflect_package.Slice, Array, reflect_package.String);
    Kind k = v.kind();
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(st);
    flag ro = inherited(v);
    if (k == reflect_package.Slice && elemType is not null) {
        object? liveSlice = v.live;
        if (liveSlice is not IArray sliceArr || (nuint)i >= (nuint)sliceArr.Length) {
            throw panic("reflect: slice index out of range");
        }
        // A slice has no length of its own, so its carried dims ARE its element's and pass down
        // unshifted (abi.Elem's rule): `[][4]bool`'s element reads `[4]bool`, not the erased `[]bool`.
        var elem = makeTypedValue(null, elemType, v.typ_ == nil ? null : v.typ_.Value.arrayDims, ro);
        elem.flag |= flagAddr | flagIndir;
        elem.addrBox = GoReflect.ElementAliasBoxOfValue(liveSlice, elemType, i);
        return withoutChanDir(elem);
    }
    if (k == Array && elemType is not null) {
        object? liveArr = v.live;
        // A Go array held inline (a go.arrays member) reads an element through IGoInlineArray: a copy, never addressable,
        // which is what fmt and the other value readers need. Its addressable form goes through its owner (GoReflect).
        if (liveArr is global::go.golib.IGoInlineArray inline) {
            if ((nuint)i >= (nuint)inline.Length) {
                throw panic("reflect: array index out of range");
            }
            return withoutChanDir(makeTypedValue(inline[i], elemType, v.typ_.Value.arrayDims is { Length: > 1 } inlineDims ? inlineDims[1..] : null, ro));
        }
        if (liveArr is not IArray arr || (nuint)i >= (nuint)arr.Length) {
            throw panic("reflect: array index out of range");
        }
        nint[]? elemDims = v.typ_.Value.arrayDims is { Length: > 1 } dims ? dims[1..] : null;
        // Fix W (B1 §3.1): the box test walks the base chain, so a per-kind subclass addrBox still
        // takes the element-alias route (an addrBox is always a real box, never @unsafe.Pointer).
        if (v.addrBox is not null && GoReflect.TryBoxPointee(v.addrBox.GetType(), out _)) {
            var elem = makeTypedValue(null, elemType, elemDims, ro);
            elem.flag |= flagAddr | flagIndir;
            elem.addrBox = GoReflect.ElementAliasBoxOfBox(v.addrBox, elemType, i);
            return withoutChanDir(elem);
        }
        return withoutChanDir(makeTypedValue(arr[i], elemType, elemDims, ro));
    }
    // A STRING indexes to its i'th BYTE as a uint8 Value — never addressable (Go's strings are
    // immutable, so its own arm sets flagIndir but no flagAddr) and typed by the byte type rather
    // than by the string's, which is why it cannot share the element-type route above: a string
    // Value has no ElementType at all. text/template's `index` builtin is the measured consumer
    // (`{{index `x` 0}}`), and it reached the ValueError below — "call of reflect.Value.Index on
    // string Value" — for every string, which is Go's message for a kind that does NOT support
    // indexing at all.
    if (k == reflect_package.String) {
        @string s = goStringOf(v);
        if ((nuint)i >= (nuint)s.Length) {
            throw panic("reflect: string index out of range");
        }
        return makeTypedValue(s[i], typeof(uint8), null, ro);
    }
    throw panic(Ꮡ(new ValueError("reflect.Value.Index", v.kind())));
}

} partial class reflect_package {

// The @string behind a string-kinded Value, unwrapping a NAMED string wrapper the same way Len
// does — a `type NS string` wrapper implements none of the golib container interfaces, so it has
// to be unwrapped explicitly or it reads as the zero string. One helper, so Index, Slice and Len
// can never disagree about what a named string's bytes are.
internal static @string goStringOf(Value v) {
    object? cur = v.live;
    if (cur is not null && cur is not @string && GoReflect.TryUnwrapWrapperValue(cur, out object? unwrapped)) {
        cur = unwrapped;
    }
    return cur is @string s ? s : default;
}

// Slice returns v[i:j] (v must be an Array, Slice, or String; an array must be addressable).
// The result SHARES the source's backing store — golib slices window their T[] — which the
// round-trip consumers depend on (encoding/binary's TestSliceRoundTrip decodes through the
// window into the original array).
// Copy copies src's elements into dst until dst is full or src is exhausted, returning the count.
// dst and src must share an element type; as a special case src may be a String when dst's element
// type is byte.
//
// The auto form reinterprets BOTH operands' data words as flat `unsafeheader.Slice` headers
// (`*(*unsafeheader.Slice)(dst.ptr)`) and hands them to typedslicecopy — a raw memory move with no
// managed form, and on the bridge's never-populated ptr slot it dereferenced a nil ж outright
// (`op_OnesComplement`). encoding/asn1's parseField copies every parsed []byte into its destination
// through it, so this NRE was crypto/x509's ParsePKCS8PrivateKey and therefore crypto/ecdsa's
// TestEqual. golib's own copy (GoReflect.CopyElements) keeps the aliasing exact: a slice VALUE windows
// the backing store it shares with its parent, so a write into the window is a write the parent sees
// — which is what Go's typedslicecopy does to the same memory. It copies each element's value, and
// the two operands may overlap.
public static nint Copy(Value dst, Value src) {
    Kind dk = dst.kind();
    if (dk != Array && dk != Slice) {
        throw panic(Ꮡ(new ValueError("reflect.Copy"u8, dk)));
    }
    if (dk == Array) {
        // Go's Copy is a package-level func, so its climb finds `reflect.Copy` (no `reflect.Value.`
        // prefix) and answers "unknown method" -- measured. Threading "" reproduces that.
        dst.flag.mustBeAssignable("");
    }
    dst.flag.mustBeExported("");
    System.Type? dstElem = GoReflect.DescribedElementType(dst.typ_ == nil ? null : dst.typ_.Value.sysType);
    Kind sk = src.kind();
    bool stringCopy = false;
    if (sk != Array && sk != Slice) {
        stringCopy = sk == String && dstElem == typeof(byte);
        if (!stringCopy) {
            throw panic(Ꮡ(new ValueError("reflect.Copy"u8, sk)));
        }
    }
    src.flag.mustBeExported("");
    if (!stringCopy) {
        System.Type? srcElem = GoReflect.DescribedElementType(src.typ_ == nil ? null : src.typ_.Value.sysType);
        if (dstElem is null || srcElem is null || !GoReflect.TypesMeet(dstElem, srcElem) || !sameElemLengths(dst, src, dstElem)) {
            throw panic("reflect.Copy: "u8 + dst.Type().Elem().String() + " != "u8 + src.Type().Elem().String());
        }
    }
    // A nil container on either side copies nothing — Go's headers report length 0 there.
    if ((dk == Array ? addressedArray(dst, dstElem) : dst.live) is not IArray dstArr) {
        return 0;
    }
    nint n;
    if (stringCopy) {
        @string s = src.live is @string str ? str : default;
        n = dstArr.Length < s.Length ? dstArr.Length : s.Length;
        for (nint i = 0; i < n; i++) {
            dstArr[i] = s[i];
        }
        return n;
    }
    if (src.live is not IArray srcArr) {
        return 0;
    }
    n = dstArr.Length < srcArr.Length ? dstArr.Length : srcArr.Length;
    // An element that is an array, or holds one, is copied into dst's own storage, so dst and src share none
    // of it afterwards. dst and src may overlap, as in Go.
    GoReflect.CopyElements(dstArr, srcArr, dstElem!, n);
    return n;
}

// The value of an addressable array, sharing the variable's storage. A defined array type (`type hash [32]byte`) makes
// its storage on first use, and a zero one read out of its box would make it in the copy, where the variable never sees
// what is stored. Taking an element's address makes it in the variable first, as Value.Index does.
internal static object? addressedArray(Value v, System.Type? elemType) {
    // Elements that are not golib's array (native memory, an array held inline in its struct): v.live is a copy of them,
    // and a slice of the variable shares them.
    if (elemType is not null && v.addrBox is not null && GoReflect.ArrayWindowOfBox(v.addrBox, elemType) is {} window) {
        return window;
    }
    object? live = v.live;
    if (elemType is null || v.addrBox is null || live is not IArray { Length: > 0 } || !GoReflect.TryBoxPointee(v.addrBox.GetType(), out _)) {
        return live;
    }
    System.Type arrayType = live.GetType();
    if (arrayType.IsGenericType && arrayType.GetGenericTypeDefinition() == typeof(array<>)) {
        return live;
    }
    GoReflect.ElementAliasBoxOfBox(v.addrBox, elemType, 0);
    return v.live;
}

// The array<T> holding an addressable array variable's elements, which a slice of the variable shares: a defined
// array type (`type hash [4]byte`) is a wrapper around one.
internal static object? arrayStorage(Value v, System.Type? elemType) {
    object? live = addressedArray(v, elemType);
    if (live is not IArray or ISlice || live.GetType() is { IsGenericType: true } type && type.GetGenericTypeDefinition() == typeof(array<>)) {
        return live;
    }
    return GoReflect.TryUnwrapWrapperValue(live, out object? storage) ? storage : live;
}

// The bound of Slice and Slice3: a slice's capacity, an array's length.
internal static nint sliceBound(object container) => container switch {
    ISlice s => s.Capacity,
    IArray a => a.Length,
    _ => 0
};

// Whether the elements of two sequences of one C# element type are one Go type as far as is known: `[2]int` and `[3]int`
// are both array<nint>, and their lengths are the descriptors' dims. A length nothing carried is taken to match.
internal static bool sameElemLengths(Value x, Value y, System.Type elemType) {
    if (!elemType.IsGenericType || elemType.GetGenericTypeDefinition() != typeof(array<>)) {
        return true;
    }
    nint[]? xs = reflectᴛValue.windowElemDims(x, x.kind());
    nint[]? ys = reflectᴛValue.windowElemDims(y, y.kind());
    return xs is null || ys is null || xs.Length != ys.Length || xs.AsSpan().SequenceEqual(ys);
}

} partial class reflectᴛValue {

// windowElemDims is the dims a Slice/Slice3 result carries: its element's, since a slice has no
// length of its own. A slice source hands its dims down unshifted and an array source its tail,
// abi.Elem's rule; without them `[][4]int32`'s window reads its element as the erased `[]int32`.
internal static nint[]? windowElemDims(Value v, Kind k) {
    nint[]? dims = v.typ_ == nil ? null : v.typ_.Value.arrayDims;
    return k == Array ? (dims is { Length: > 1 } ? dims[1..] : null) : dims;
}

// windowValue answers the Value of a window that Slice or Slice3 took of v. A slice's window has v's OWN type, as Go's
// `typ = (*sliceType)(unsafe.Pointer(v.typ()))` says, so a window of `type L []int` is an L with L's methods and
// satisfies `v.Slice(1, 3).Interface().(L)`. An array's window has the type []E.
internal static Value windowValue(Value v, Kind k, System.Type st, System.Type elemType, object window) {
    if (k == Array) {
        // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed Value.Slice and Value.Slice3 over a value-type struct nothing else instantiates
        return makeTypedValue(window, typeof(slice<>).MakeGenericType(elemType), windowElemDims(v, k), inherited(v));
    }
    if (window.GetType() != st) {
        if (!GoReflect.TryConvertTo(window, st, out object? named)) {
            throw panic("reflect.Value.Slice: window is not convertible to the slice type");
        }
        window = named!;
    }
    var r = new Value(v.typ_, default!, ((flag)(uintptr)(uint8)k) | inherited(v));
    r.boxed = window;
    return r;
}

public static Value Slice(this Value v, nint i, nint j) {
    v.mustBeKind("reflect.Value.Slice"u8, reflect_package.Slice, Array, reflect_package.String);
    Kind k = v.kind();
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(st);
    // A STRING slices to a string of v's OWN type — Go returns `Value{v.typ(), ...}`, so a named
    // string stays named — and needs no addressability, since the result copies no storage the
    // caller could write through. text/template's `slice` builtin is the measured consumer.
    if (k == reflect_package.String) {
        @string s = goStringOf(v);
        if (i < 0 || j < i || j > s.Length) {
            throw panic("reflect.Value.Slice: string slice index out of bounds");
        }
        @string sub = s[((int)i)..((int)j)];
        object boxedWindow = sub;
        if (st is not null && st != typeof(@string) && GoReflect.TryConvertTo(sub, st, out object? named)) {
            boxedWindow = named;
        }
        return makeTypedValue(boxedWindow, st ?? typeof(@string), null, v.flag.ro());
    }
    if (elemType is null || (k != Array && k != reflect_package.Slice)) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Slice", v.kind())));
    }
    if (k == Array && (flag)(v.flag & flagAddr) == 0) {
        throw panic("reflect.Value.Slice: slice of unaddressable array");
    }
    object? liveContainer = k == Array ? arrayStorage(v, elemType) : v.live;
    if (liveContainer is null) {
        throw panic("reflect.Value.Slice: slice of nil container");
    }
    if (i < 0 || j < i || j > sliceBound(liveContainer)) {
        throw panic("reflect.Value.Slice: slice index out of bounds");
    }
    object window = GoReflect.SliceWindow(liveContainer, elemType, i, j);
    return windowValue(v, k, st!, elemType, window);
}

// Slice3 is the 3-index form of the slice operation — v[i:j:k] — where k bounds the result's
// CAPACITY. Array and Slice only; Go's own Slice3 has no String arm, because a string has no
// capacity to bound.
//
// The auto form is the same raw-header walk Slice's was: it reinterprets v.ptr as an
// unsafeheader.Slice and edits Data/Len/Cap in place. The bridge never populates ptr, so
// `(ж<unsafeheader.Slice>)(uintptr)(v.ptr)` dereferenced nil outright — which is why this
// surfaced as "invalid memory address or nil pointer dereference" rather than as a missing
// feature. text/template's `slice` builtin with three indexes is the measured consumer
// (`{{slice .SICap 6 10 10}}`); it is bridged here over the SAME golib window machinery Slice
// uses, so the two-index and three-index forms cannot disagree about what a window is.
public static Value Slice3(this Value v, nint i, nint j, nint k) {
    Kind kind = v.kind();
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(st);
    if (elemType is null || (kind != Array && kind != reflect_package.Slice)) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Slice3", v.kind())));
    }
    if (kind == Array && (flag)(v.flag & flagAddr) == 0) {
        throw panic("reflect.Value.Slice3: slice of unaddressable array");
    }
    object? liveContainer = kind == Array ? arrayStorage(v, elemType) : v.live;
    if (liveContainer is null) {
        throw panic("reflect.Value.Slice3: slice of nil container");
    }
    // Go bounds Slice3 by the source's CAPACITY (an array's is its length), and reports its own
    // message — checked here rather than left to the golib window, whose bounds panic is the
    // backstop and carries golib's wording.
    if (i < 0 || j < i || k < j || k > sliceBound(liveContainer)) {
        throw panic("reflect.Value.Slice3: slice index out of bounds");
    }
    object window = GoReflect.SliceWindow(liveContainer, elemType, i, j, k);
    return windowValue(v, kind, st!, elemType, window);
}

// Cap returns v's capacity (v must be an Array, Chan, or Slice) through the golib container
// interfaces — the auto form reads the never-populated v.ptr slice header (gob's decodeSlice
// probes `value.Cap() < n` before allocating). A valid nil container Value answers 0 (Go).
public static nint Cap(this Value v) {
    object? cur = v.live;
    Kind k = v.kind();
    // Go's Ptr arm (capNonSlice): a pointer to an ARRAY answers the array TYPE's length — from the
    // type, so it works on a nil pointer too — and a pointer to anything else panics with its own
    // text, not the generic ValueError. The descriptor route is Go's `v.typ().Elem().Len()`
    // verbatim: a POINTER descriptor hands its pointee's dims down unshifted (the cargo rule), so
    // Elem() carries the array's length. A live pointee is the fallback for a descriptor whose
    // dims were never measured.
    //
    // KNOWN RESIDUAL, measured: the NIL half of TestValue_Cap/Len stays red. Go's answer for a nil
    // *[3]int is 3 because the length lives in the TYPE; the managed `ж<array<T>>` carries no
    // length and the canonical typed-nil box is keyed by type alone, so BOTH routes below honestly
    // answer 0 there — the dims exist nowhere in the value or its managed type. This is the third
    // member of the construction-position cargo family (channel direction landed 2026-09-01; the
    // func type word is the typed-nil-func arc): a typed-nil pointer-to-array needs its pointee
    // dims stamped at the nil CONSTRUCTION (`a = nil` on a *[3]int), converter-side work of the
    // same shape as chanDirNilValue. Fixing the live and panic-text halves without buying the nil
    // half with a guess is the r39d pattern: answer what is knowable, name what is not.
    if (k == reflect_package.Pointer) {
        var elem = v.typ().Elem();
        if (elem != nil && elem.Value.Kind() == abi.Array) {
            if (elem.Value.arrayDims is { Length: > 0 } dims) {
                return dims[0];
            }
            return cur is not null && GoReflect.ReadPointerSlot(cur) is IArray pa ? pa.Length : 0;
        }
        throw panic("reflect: call of reflect.Value.Cap on ptr to non-array Value");
    }
    if (cur is null && (k == reflect_package.Slice || k == Array || k == Chan)) {
        return 0;
    }
    return cur switch {
        ISlice s => s.Capacity,
        IArray a => a.Length,
        IChannel c => c.Capacity,
        _ => throw panic(Ꮡ(new ValueError("reflect.Value.Cap", v.kind())))
    };
}

// SetLen sets v's length to n (v must be an addressable Slice; 0 <= n <= cap, Go's panic).
// The managed slice value is a HEADER struct, so the re-lengthened window (same backing, same
// capacity — Go's s[:n]) is written back through the aliased box, coerced for a NAMED slice
// wrapper slot via the single convertibility relation.
public static void SetLen(this Value v, nint n) {
    v.flag.mustBeAssignable();
    v.flag.mustBe(reflect_package.Slice);
    System.Type? slotType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(slotType);
    object? live = v.live;
    if (slotType is null || elemType is null || v.addrBox is null || live is null) {
        throw panic("reflect: SetLen using unaddressable value");
    }
    if (live is not ISlice s || n < 0 || n > s.Capacity) {
        throw panic("reflect: slice length out of range in SetLen");
    }
    object window = GoReflect.SliceWindow(live, elemType, 0, n);
    // Elements Grow made while their array length was not known (json's array decoder grows, then sets the length).
    GoReflect.RefuseUnsizedElements(window, s.Length, n);
    if (!GoReflect.TryConvertTo(window, slotType, out object? converted)) {
        throw panic("reflect: SetLen window is not assignable to the slice slot");
    }
    GoReflect.WritePointerSlot(v.addrBox, converted);
}

// SetCap sets v's capacity to n (v must be an addressable Slice; len <= n <= cap, Go's panic).
// The fifth member of the raw-slice-header family -- Slice, Slice3, Grow, extendSlice and SetLen
// preceded it: the auto form re-capped through `(ж<unsafeheader.Slice>)(uintptr)(v.ptr)`, the
// never-populated header, and died inside `~` on every call (TestSetLenCap). Go's s[:len:n] is a
// three-index window over the same backing, written back through the aliased box exactly as
// SetLen writes its two-index one.
public static void SetCap(this Value v, nint n) {
    v.flag.mustBeAssignable();
    v.flag.mustBe(reflect_package.Slice);
    System.Type? slotType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(slotType);
    object? live = v.live;
    if (slotType is null || elemType is null || v.addrBox is null || live is null) {
        throw panic("reflect: SetCap using unaddressable value");
    }
    if (live is not ISlice s || n < s.Length || n > s.Capacity) {
        throw panic("reflect: slice capacity out of range in SetCap");
    }
    object window = GoReflect.SliceWindow(live, elemType, 0, s.Length, n);
    if (!GoReflect.TryConvertTo(window, slotType, out object? converted)) {
        throw panic("reflect: SetCap window is not assignable to the slice slot");
    }
    GoReflect.WritePointerSlot(v.addrBox, converted);
}

// Grow increases v's capacity, if necessary, to guarantee space for another n elements (v must
// be an addressable Slice). The LENGTH is unchanged and the contents are preserved — Go's
// growslice contract, which encoding/gob's decUint8Slice and decodeArrayHelper lean on to
// allocate incrementally once a decoded slice passes internal/saferio's 10 MiB chunk.
//
// The auto form reads a *unsafeheader.Slice off the never-populated v.ptr, so it nil-deref'd for
// every caller. Here the reallocation is an ordinary managed one, written back through the
// aliased box like SetLen — and, like SetLen, coerced into a NAMED slice wrapper's slot through
// the single convertibility relation. Growing WITHIN the existing capacity writes nothing at
// all: Go reallocates only past the capacity, and a spurious write would detach any other view
// still sharing the backing store.
public static void Grow(this Value v, nint n) {
    v.flag.mustBeAssignable();
    v.flag.mustBe(reflect_package.Slice);
    if (n < 0) {
        throw panic("reflect.Value.Grow: negative len");
    }
    System.Type? slotType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(slotType);
    if (slotType is null || elemType is null || v.addrBox is null) {
        throw panic("reflect: Grow using unaddressable value");
    }
    object? live = v.live;
    object? grown = GoReflect.GrowSlice(live, elemType, n);
    if (ReferenceEquals(grown, live)) {
        return;
    }
    // A reallocation's storage past the old capacity is fresh, and Go zeroes it: an element whose zero must be
    // built (an unnamed array, or a struct holding one) gets it here, as MakeSlice's whole capacity does.
    if (grown is not null && live is ISlice before) {
        GoReflect.FillElementZeros(grown, arrayDimsOfReflectType(v.Type().Elem()), before.Capacity);
    }
    if (grown is null || !GoReflect.TryConvertTo(grown, slotType, out object? converted)) {
        throw panic("reflect: Grow result is not assignable to the slice slot");
    }
    GoReflect.WritePointerSlot(v.addrBox, converted);
}

// extendSlice returns a NEW slice Value whose length is n greater — the backing operation under
// reflect.Append and AppendSlice.
//
// The FOURTH member of the raw-slice-header family, and the last one still auto-converted: Slice,
// Slice3 and Grow each carry the same note above, because Go reads and edits the header through
// `*(*unsafeheader.Slice)(v.ptr)` and the bridge never populates `ptr`. So
// `~(ж<unsafeheader.Slice>)(uintptr)(v.ptr)` dereferenced nil for every caller, which is why this
// surfaced as "invalid memory address or nil pointer dereference" inside `~` rather than as a
// missing feature (TestAppend and TestImplicitAppendConversion, measured 2026-09-01).
//
// Unlike Grow this needs NO addressability, and Go says why in its own comment: it shallow-copies
// the header first, so the growth is "fine to treat as assignable since we allocate a new slice
// header" — the SOURCE slice is never mutated. The managed form is the same shape over the same
// golib window machinery Slice and Slice3 use: grow the capacity, then take a 0..len+n window. When
// GrowSlice does not reallocate, that window SHARES the backing store, which is exactly Go's
// semantics for an append that fits within capacity — and is why the window is taken from the
// grown container rather than from a fresh one.
//
// The result carries v's OWN type where it can: appending to a named slice type yields that named
// type in Go, so the window is coerced back through the single convertibility relation Grow uses,
// falling back to the plain `slice<T>` when it will not convert.
internal static Value extendSlice(this Value v, nint n) {
    v.flag.mustBeExported();
    v.flag.mustBe(reflect_package.Slice);
    if (n < 0) {
        throw panic("reflect.Value.extendSlice: negative len");
    }
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elemType = GoReflect.DescribedElementType(st);
    if (elemType is null) {
        throw panic(Ꮡ(new ValueError("reflect.Value.extendSlice", v.kind())));
    }
    object? live = v.live;
    if (live is not ISlice source) {
        throw panic("reflect.Value.extendSlice: slice of nil container");
    }
    nint want = source.Length + n;
    object grown = GoReflect.GrowSlice(live, elemType, n) ?? live;
    // Grow's rule: storage a reallocation adds is filled with the element's Go zero from the old capacity on.
    if (!ReferenceEquals(grown, live)) {
        GoReflect.FillElementZeros(grown, arrayDimsOfReflectType(v.Type().Elem()), source.Capacity);
    }
    object window = GoReflect.SliceWindow(grown, elemType, 0, want);
    if (st is not null && GoReflect.TryConvertTo(window, st, out object? named)) {
        window = named;
    }
    // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed reflect.Append (extendSlice) over a value-type struct nothing else instantiates
    return makeTypedValue(window, st ?? typeof(slice<>).MakeGenericType(elemType), v.typ_ == nil ? null : v.typ_.Value.arrayDims, (flag)(v.flag & (flag)(flagRO | flagDeclared)));
}

// IsZero reports whether v is the zero value for its type.
//
// Go's own form is three DESCRIPTOR reads over flat memory — an `Equal` function pointer against
// the shared zeroVal buffer, a TFlagRegularMemory all-bits-zero scan, and `v.ptr == nil` when
// the value is not indirect — and a synthesized descriptor populates none of them. The
// consequence was total rather than partial: the Array and Struct arms both fell to
// `v.ptr == nil`, which the bridge never populates, so EVERY array and EVERY struct reported
// itself zero whatever it held. That is silent, not a fault, because `true` is the right answer
// for the zero value of the same type.
//
// The managed answer is Go's own recursive definition with the memory shortcuts removed: a
// composite is zero exactly when every element or field is. That is strictly the WALK the
// shortcuts stand in for, so it needs no descriptor state — only Index/Field/NumField, which
// the bridge already answers, and which is why the walk and the leaves land together.
public static bool IsZero(this Value v) {
    Kind k = v.kind();
    if (k == reflect_package.Bool) {
        return !v.Bool();
    }
    if (k == reflect_package.Int || k == Int8 || k == Int16 || k == Int32 || k == Int64) {
        return v.Int() == 0;
    }
    if (k == reflect_package.Uint || k == Uint8 || k == Uint16 || k == Uint32 || k == Uint64 || k == Uintptr) {
        return v.Uint() == 0;
    }
    if (k == Float32 || k == Float64) {
        return v.Float() == 0D;
    }
    if (k == Complex64 || k == Complex128) {
        return v.Complex() == 0D;
    }
    if (k == Chan || k == Func || k == reflect_package.Interface || k == Map || k == reflect_package.Pointer || k == reflect_package.Slice || k == reflect_package.UnsafePointer) {
        return v.IsNil();
    }
    if (k == reflect_package.String) {
        return v.Len() == 0;
    }
    if (k == Array) {
        nint n = v.Len();
        for (nint i = 0; i < n; i++) {
            if (!v.Index(i).IsZero()) {
                return false;
            }
        }
        return true;
    }
    if (k == Struct) {
        nint n = v.NumField();
        for (nint i = 0; i < n; i++) {
            // Go skips the BLANK field: `_` is padding that carries no value identity.
            if (!v.Field(i).IsZero() && v.Type().Field(i).Name != "_"u8) {
                return false;
            }
        }
        return true;
    }
    // Go panics for an invalid Value and for any kind it has no rule for.
    throw panic(Ꮡ(new ValueError("reflect.Value.IsZero", v.kind())));
}

// Elem returns the value that the interface v contains or that the pointer v points to.
// The pointer form returns an ADDRESSABLE Value ALIASING the receiver box (Go: "the returned
// value's address is v's value") — reads go through the box lazily and Set writes through it.
// An adapter-held *T aliases the adapter's receiver box; a structurally nil pointer yields the
// invalid zero Value (Go).
public static Value Elem(this Value v) {
    v.mustBeKind("reflect.Value.Elem"u8, reflect_package.Interface, reflect_package.Pointer);
    Kind k = v.kind();
    if (k == reflect_package.Interface) {
        // Go's interface arm ORs the parent's read-only bits into the unpacked value
        // (`if x.flag != 0 { x.flag |= v.flag.ro() }`), and dropping them here is not cosmetic: it
        // LAUNDERS a read-only Value. An unexported interface-typed field is read-only, but the
        // value Elem() handed back was not, so Interface() and Call() on it were both allowed where
        // Go refuses (reflect's own TestCallPanic reaches this by the single .Elem() that separates
        // its second badCall from its first). The pointer arm below has always carried the bits;
        // this arm simply never did.
        //
        // The bits go through ro(), as Go's do: ANY read-only bit on the parent becomes
        // flagStickyRO, never flagEmbedRO. Copying the parent's bits verbatim carried flagEmbedRO
        // across — the bit an unexported EMBEDDED interface field has — and a field of the unpacked
        // value then read as reached through an unexported embed: CanInterface() answered true
        // for `reflect.ValueOf(w{E{}}).Field(0).Elem().Field(0)` over `type w struct{ error }`,
        // where Go answers false.
        Value elem = makeReflectValue(v.live);
        if (elem.flag != 0) {
            elem.flag |= v.flag.ro();
        }
        return elem;
    }
    if (k == reflect_package.Pointer) {
        object? cur = v.live;
        while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter) {
            cur = interfaceAdapter.Value;
        }
        if (cur is IжAdapter { Box: not null } pointerAdapter) {
            cur = pointerAdapter.Box;
        }
        if (cur is null || (cur is INilPointer nilable && nilable.IsNilPointer)) {
            return new Value(nil);
        }
        if (!GoReflect.TryPointerBoxElement(cur.GetType(), out System.Type? pointee)) {
            // An OPAQUE managed handle, not a pointer box — the value-side twin of the descent
            // rule. KindOf reports Pointer for every managed reference it does not otherwise
            // recognize (one word wide, never looked inside), and a hand-owned shim's backing
            // object is exactly that: sync.Pool's poolState (sync.Mutex, sync.RWMutex and
            // sync.WaitGroup each held one more, until they took Go's layout).
            // Nothing behind such a handle has a Go representation, so there is no pointee to
            // hand back and the walk STOPS here with the invalid Value — the same answer a nil
            // pointer already gives. Reading a slot instead threw "Not a pointer box type" and
            // took out every DeepEqual over a struct holding a sync primitive; and the blindness
            // is what makes two such structs compare deeply equal, which is Go's own answer
            // (Go compares the primitives' state WORDS, and a used-then-released lock is back at
            // its zero state — crypto/tls's TestCloneNonFuncFields is the measured case).
            return new Value(nil);
        }
        // An array pointee reveals its real dims through the live value behind the box (the
        // TestSliceRoundTrip path: ValueOf(&[100]T{}).Elem().Type() must carry 100) — but the
        // DESCRIPTOR wins wherever it carries them, because a pointer's cargo IS its pointee's, and
        // in Go a `*[3]int` has element type `[3]int` whatever its backing currently holds.
        //
        // The ordering is load-bearing at exactly one place, and it is a decode target:
        // encoding/gob's `decIndirect` walks a `***[3]int` field by allocating each level from
        // `value.Type().Elem()`, so a hop that answered from the live value alone would read the nil
        // pointer it is standing on, drop the cargo, allocate a ZERO-length array from the
        // dimension-less descriptor — and the NEXT hop would then measure that zero as the truth.
        // This is the same rule rtype.Elem and abi.Elem apply on the type side (a pointer hands its
        // cargo down UNSHIFTED); a value the bridge hands out must describe itself the same way.
        // Carried dims descend through EVERY pointer hop, not only the one whose pointee is the
        // array: `***[3]int`'s intermediate pointees are pointers, and a hop that answered null for
        // them would lose the cargo two levels before the array it describes. That is precisely
        // rtype.Elem's `throughPointer ? dims : …`.
        nint[]? carriedDims = v.typ_ == nil ? null : v.typ_.Value.arrayDims;
        nint[]? dims = carriedDims is { Length: > 0 } ? carriedDims
                     : GoReflect.KindOf(pointee) == GoReflect.Array ? GoReflect.ArrayDimsOfValue(GoReflect.ReadPointerSlot(cur))
                     : null;
        // A CHANNEL pointee reveals its direction the same way — off the value behind the box,
        // which for `new(chan<- string)` is the direction-carrying nil the converter seeded.
        GoChanDir pointeeDir = GoReflect.KindOf(pointee) == GoReflect.Chan ? GoReflect.ChanDirOfValue(GoReflect.ReadPointerSlot(cur)) : GoChanDir.Unstamped;
        // A MAP pointee's KEY dims descend from the descriptor: abi.TypeOf filled them from the carrier
        // or, for a live pointer, from the map itself (GoReflect.PointeeMapKeyDims).
        nint[]? pointeeKeyDims = v.typ_ == nil ? null : v.typ_.Value.keyDims;
        // The box holds a value of `type Any interface{}` as an object; only the descriptor has the type's own name, in a
        // descriptor carrier. reflect.New(t).Elem().Type() is t.
        if (v.typ_ != nil && v.typ_.Value.sysType is { } stated && stated != cur.GetType() &&
            GoReflect.TryPointerBoxElement(stated, out System.Type? named) && named != pointee && GoReflect.StoredTypeOf(named) == pointee) {
            pointee = named;
        }
        var t = abi.synthType(pointee, dims, null, pointeeDir, pointeeKeyDims);
        var elem = new Value(t, default!, ((flag)(uintptr)(uint8)GoReflect.KindOf(pointee)) | flagAddr | flagIndir | ((flag)(v.flag & (flag)(flagRO | flagDeclared))));
        // The pointee's address box is the ж<T> itself, never a named-pointer wrapper around it:
        // `type sPtr *s` makes Elem() the same addressable value Go has for the *s it converts from
        // (see GoReflect.AddressBoxOf for the three readers that depend on it).
        elem.addrBox = GoReflect.AddressBoxOf(cur);
        return exactlyLike(v.typ_, withoutChanDir(elem));
    }
    throw panic(Ꮡ(new ValueError("reflect.Value.Elem", v.kind())));
}

// Addr returns a pointer Value representing the address of v (v must be addressable). The bridge
// already HOLDS that address: an addressable Value ALIASES the ж<T> box its storage lives in
// (addrBox), so Addr just surfaces that box as a Pointer-kind Value — and Elem on the result
// aliases the same box, which is exactly Go's `v.Addr().Elem()` equivalence (#32772). The auto
// form derives the pointer TYPE through ptrTo → typesByString → the typelinks() runtime stub: the
// linker-built type table has no managed form, so every Addr threw NotImplementedException. gob's
// gobEncodeOpFor/gobDecodeOpFor climb one level with Addr for every GobEncoder-implementing field,
// which is why all eleven GobEncoder round-trip tests died there.
public static Value Addr(this Value v) {
    if ((flag)(v.flag & flagAddr) == 0) {
        throw panic("reflect.Value.Addr of unaddressable value");
    }
    if (v.addrBox is null) {
        // flagAddr without an aliased box is a bridge invariant violation, not a Go state — fail
        // loud rather than hand back a pointer to a detached copy.
        throw panic("reflect.Value.Addr of value with no aliased storage");
    }
    var p = makeReflectValue(v.addrBox);
    // A pointer to a value whose type names a defined interface type names it too: *main.Any, *[]main.Any.
    if (v.typ_ != nil && v.typ_.Value.sysType is { } pointee && GoReflect.StoredTypeOf(pointee) != pointee) {
        p.typ_ = PointerTo(v.Type()).common();
    }
    // Preserve flagRO instead of using v.flag.ro() so that v.Addr().Elem() is equivalent to v.
    p.flag |= (flag)(v.flag & flagRO);
    if ((flag)(v.flag & flagDeclared) == 0) {
        p.flag &= (flag)~(uintptr)flagDeclared;
    }
    return p;
}

// Bytes returns v's underlying value (v's underlying value must be a slice of bytes or an addressable array of bytes).
// A named []byte wrapper answers through its ISlice<byte> view (sharing the backing store).
//
// The ARRAY arm is Go's bytesSlow Array case (reflect/value.go), and it is NOT optional: fmt's
// printValue calls Bytes() whenever `f.Kind() == Slice || f.CanAddr()`, so an addressable byte
// array — `Sprintf("%s", &[3]byte{'a','b','c'})`, whose pointer deref IS addressable — reaches
// here as a `go.array<byte>` and used to fall to the catch-all conversion, throwing
// InvalidCastException (array<byte> declares no conversion to slice<byte>). Go returns
// `unsafe.Slice(p, n)`, an ALIAS of the array's storage rather than a copy, which array<T>.Slice
// reproduces exactly (it windows the same backing store), so a write through the returned slice
// is still visible in the array — the semantics Go's callers may rely on.
public static slice<byte> Bytes(this Value v) {
    v.mustBeKind("reflect.Value.Bytes"u8, reflect_package.Slice, Array);
    object? live = v.live;
    if (live is not null && GoReflect.KindOf(live.GetType()) == GoReflect.Array) {
        // Go's bytesSlow, Array arm, in Go's ORDER: the element KIND decides (a defined `type B byte`
        // element qualifies -- issue 24746), then addressability, then an ALIAS of the array's own
        // backing (Go's unsafe.Slice(p, n)), never a copy, so a write through the result is visible
        // in the array. This arm used to key on the TYPE `array<byte>`, so `[4]B` missed it, fell to
        // the slice relation and panicked *of non-byte slice* where Go panics *unaddressable* or
        // aliases (TestBytes). Every message is Go's own text; fmt takes its own element-by-element
        // path for the unaddressable case and never calls Bytes().
        System.Type? elem = GoReflect.ElementType(live.GetType());
        if (elem is null || GoReflect.KindOf(elem) != GoReflect.Uint8) {
            throw panic("reflect.Value.Bytes of non-byte array");
        }
        if (!v.CanAddr()) {
            throw panic("reflect.Value.Bytes of unaddressable byte array");
        }
        live = arrayStorage(v, elem)!;
        object window = GoReflect.SliceWindow(live, elem, 0, ((IArray)live).Length);
        if (GoReflect.TryByteSliceView(window, out slice<byte> arrayView)) {
            return arrayView;
        }
        throw panic("reflect.Value.Bytes of non-byte array");
    }
    // Go decides on the element KIND, not the element TYPE — `[]renamedByte` and
    // `type S []Uint8` qualify exactly as `[]byte` does — and it ALIASES. GoReflect.TryByteSliceView
    // is that whole relation in one place (see its banner for why the alias is not negotiable and
    // what makes the defined-element case safe); reaching it is the ONLY way a caller writing
    // through the result stays visible in the original.
    if (GoReflect.TryByteSliceView(v.live, out slice<byte> aliased)) {
        return aliased;
    }
    if (v.live is null) {
        // The nil slice: nothing to alias, and Go's own header re-typing answers the nil []byte.
        return default!;
    }
    throw panic("reflect.Value.Bytes of non-byte slice");
}

// SetBytes sets v's underlying value — the WRITE half of Bytes, and the same element-KIND relation.
//
// The auto form is `*(*[]byte)(v.ptr) = x`, which converts to a store through
// `(ж<slice<byte>>)(uintptr)(v.ptr)`: `v.ptr` is the Go data word, which this bridge never
// populates, so the store went through a box over address 0 and landed nowhere — SILENTLY, for
// EVERY byte slice including a plain []byte. encoding/json's literalStore decodes base64 into a
// fresh buffer and hands it over with exactly this call, so every []byte field decoded as empty
// and TestLargeByteSlice reported a 2000-byte round trip diverging at byte 0. The bridge writes
// where every other setter writes — through the addressable Value's aliased box — and re-spells the
// incoming []byte as the SLOT's own slice type without copying, which is what Go's header
// assignment does.
public static void SetBytes(this Value v, slice<byte> x) {
    v.flag.mustBeAssignable();
    v.flag.mustBe(reflect_package.Slice);
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    if (st is null || !GoReflect.TryByteSliceAs(st, x, out object? stored)) {
        throw panic("reflect.Value.SetBytes of non-byte slice");
    }
    if (v.addrBox is null) {
        // mustBeAssignable already rejected an unaddressable Value, so a missing box is a bridge
        // invariant violation rather than a Go state — fail loud instead of writing into a copy.
        throw panic("reflect.Value.SetBytes of value with no aliased storage");
    }
    GoReflect.WritePointerSlot(v.addrBox, stored);
}

// setRunes is SetBytes's RUNE twin, and it is hand-owned for the identical reason: the auto body is
// `*(*[]rune)(v.ptr) = x`, a store through the Go data word this bridge never populates.
//
// The byte case failed SILENTLY (a write that landed nowhere); this one nil-dereferences instead.
// That difference is an accident of how the null box happens to fail, not a difference in kind — so
// the SHAPE `*(*T)(v.ptr) = x` is what marks the defect, and other survivors of it in value.cs may
// still be storing into nothing without saying so.
//
// Reached only through makeRunes, i.e. from the string↔[]rune conversions Value.Convert routes to.
// Unlike SetBytes there is no element RE-SPELLING step: a rune slice's element already IS the
// destination's element kind, so the one relation left to apply is the named-wrapper construction a
// defined slice type needs, and TryConvertTo is where Value.Set already applies exactly that.
// runes is the READ half of the rune pair — Bytes's counterpart, hand-owned for the third instance
// of the same shape: the auto body is `~(ж<slice<rune>>)(uintptr)(v.ptr)`, a deref of a box over the
// data word this bridge never populates.
//
// Bytes and SetBytes were hand-owned together because a read and a write of the same storage have to
// agree; runes and setRunes are the pair that was left behind, and BOTH halves were broken — which
// is the argument for treating `v.ptr` access as a class rather than fixing instances as they
// surface.
//
// Aliasing: a plain []rune and a NAMED slice type over an unnamed element (reflect's own
// `MyRunes []int32`) both alias, because the wrapper holds the very slice it wraps. A defined-ELEMENT
// rune slice would need the element re-spelling TryByteSliceView does for bytes; no such shape exists
// in reflect's convertTests and none is emitted here, so it is refused rather than silently copied.
// The non-rune message is Go's own text, which says "Bytes" even in the rune reader.
internal static slice<rune> runes(this Value v) {
    v.flag.mustBe(reflect_package.Slice);
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elem = st is null ? null : GoReflect.DescribedElementType(st);
    if (elem is null || GoReflect.KindOf(elem) != GoReflect.Int32) {
        throw panic("reflect.Value.Bytes of non-rune slice");
    }
    if (v.live is slice<rune> direct) {
        return direct;
    }
    if (v.live is null) {
        // The nil rune slice: Go's header re-typing answers a nil []rune, nothing to alias.
        return default!;
    }
    if (GoReflect.TryUnwrapWrapperValue(v.live, out object? inner) && inner is slice<rune> unwrapped) {
        return unwrapped;
    }
    throw panic("reflect.Value.Bytes of non-rune slice");
}

internal static void setRunes(this Value v, slice<rune> x) {
    v.flag.mustBeAssignable();
    v.flag.mustBe(reflect_package.Slice);
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? elem = st is null ? null : GoReflect.DescribedElementType(st);
    if (elem is null || GoReflect.KindOf(elem) != GoReflect.Int32) {
        throw panic("reflect.Value.setRunes of non-rune slice");
    }
    if (!GoReflect.TryConvertTo(x, st!, out object? stored)) {
        throw panic("reflect.Value.setRunes of non-rune slice");
    }
    if (v.addrBox is null) {
        throw panic("reflect.Value.setRunes of value with no aliased storage");
    }
    GoReflect.WritePointerSlot(v.addrBox, stored);
}

// NumField returns the number of fields in the struct v — the PROJECTED Go fields of the
// STATIC struct type (promoted embeds project as the embedded Go field; a defined-type-over-
// struct wrapper exposes its underlying's fields; bridge companions are excluded by attribute).
public static nint NumField(this Value v) {
    v.mustBeKind("reflect.Value.NumField"u8, Struct);
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    return st is null ? 0 : GoReflect.GoFields(st).Length;
}

// Field returns the i'th field of the struct v: typed by the field's STATIC Go type (an
// interface-typed field reports Kind Interface; a nil-valued field is a VALID nil Value),
// ADDRESSABLE when v is (aliasing the parent box through a ValueSlot-routed field accessor —
// the increment-1 ref-accessor contract), and read-only for unexported/blank fields with the
// parent's read-only bits inherited (Go flag stickiness). The same projection indexes
// rtype.Field(i), so value- and type-side field walks can never disagree.
public static Value Field(this Value v, nint i) {
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    if (st is null || GoReflect.KindOf(st) != GoReflect.Struct) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Field", v.kind())));
    }
    GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(st);
    if ((nuint)i >= (nuint)fields.Length) {
        throw panic("reflect: Field index out of range");
    }
    GoReflect.GoFieldInfo f = fields[(int)i];
    // Go's two read-only bits are NOT interchangeable, and this is the one place that decides which
    // of them a field gets — the same clause as reflect's own Value.Field:
    //
    //     fl := v.flag&(flagStickyRO|flagIndir|flagAddr) | flag(typ.Kind())
    //     if !field.Name.IsExported() {
    //         if field.Embedded() { fl |= flagEmbedRO } else { fl |= flagStickyRO }
    //     }
    //
    // Both bits block a write through the field ITSELF, so reading one for the other looks
    // harmless. What differs is INHERITANCE: only flagStickyRO propagates to a child, so an
    // exported field reached THROUGH an unexported embedded struct is writable in Go — which is the
    // whole of `type S struct{ embed }` where `embed` carries exported fields, an ordinary Go idiom
    // every decoder meets. Marking an unexported EMBED sticky made every promoted field read-only,
    // and encoding/json's Unmarshal panicked in mustBeAssignable instead of filling it
    // (TestUnmarshalEmbeddedUnexported, plus TestUnmarshal's DisallowUnknownFields rows).
    // GoFieldInfo.Embedded is what makes the distinction expressible; before it the two cases were
    // indistinguishable through this projection.
    flag ro = (flag)((flag)(v.flag & (flag)(flagStickyRO | flagDeclared)) | (f.Exported ? default : f.Embedded ? flagEmbedRO : flagStickyRO));
    if (v.addrBox is not null) {
        var elem = makeTypedValue(null, valueFieldType(f), f.ArrayDims ?? f.ChanCargo?.ElemDims, ro, f.ChanCargo?.DirChain, f.KeyDims);
        elem.flag |= flagAddr | flagIndir;
        elem.addrBox = GoReflect.FieldAliasBox(v.addrBox, f);
        return elem;
    }
    object? cur = v.live;
    // A struct held in an interface through a structural shell (`Δ<iface>ᴛObj`, IInterfaceAdapter)
    // or a VALUE adapter (`<Type>ᴠ<iface>`, IValueAdapter) is a SHELL around a copy of the struct:
    // the kind and the field table above come from the wrapped type (GoDynamicTypeOf sees through
    // both shells), so the read must reach the copy as well, or FieldInfo.GetValue is handed an
    // object of the shell's class. The unwrap order is IsNil's.
    while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter) {
        cur = interfaceAdapter.Value;
    }
    if (cur is IValueAdapter { Value: not null } valueAdapter) {
        cur = valueAdapter.Value;
    }
    if (cur is null) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Field", v.kind())));
    }
    return makeTypedValue(f.Read(cur), valueFieldType(f), f.ArrayDims ?? f.ChanCargo?.ElemDims, ro, f.ChanCargo?.DirChain, f.KeyDims);
}

// UnsafePointer returns v's value as an unsafe.Pointer (v must be a Chan, Func, Map, Pointer, or
// UnsafePointer). A managed pointer (ж<T>) has no numeric address, so return a STABLE non-zero
// object-identity token for a non-nil pointer (opaque, like the guintptr manual model) and 0 for nil —
// fmt uses it only to test nil-ness (`f.UnsafePointer() != nil`) and to print an address for %p.
public static @unsafe.Pointer UnsafePointer(this Value v) {
    mustHavePointer(v, "reflect.Value.UnsafePointer"u8);
    // A slice or a string answers the element it starts at, which the pointer carries (firstElementPointer).
    if (firstElementPointer(unwrapAdapters(v.live)) is { } element) {
        return element;
    }
    uintptr token = reflectPointerToken(v);
    // An unsafe.Pointer value IS the answer, as in Go. Its number alone drops the storage it retains: rebuilt from the
    // number, a pointer to a pointer variable had only native memory to read (`**(**int)(v.UnsafePointer())`).
    return unsafePointerOf(v.live) ?? ((@unsafe.Pointer)token);
}

// The kinds that have a pointer, in Go's switch of Pointer and UnsafePointer. Any other is refused under the method's name.
private static void mustHavePointer(Value v, @string method) {
    Kind k = v.kind();
    if (k == reflect_package.Pointer || k == Chan || k == Map || k == reflect_package.UnsafePointer || k == Func || k == reflect_package.Slice || k == reflect_package.String) {
        return;
    }
    throw panic(Ꮡ(new ValueError(method, k)));
}

// Pointer returns v's value as a uintptr (the deprecated form of UnsafePointer).
public static uintptr Pointer(this Value v) {
    mustHavePointer(v, "reflect.Value.Pointer"u8);
    return reflectPointerToken(v);
}

// UnsafeAddr returns a pointer to v's data, as a uintptr. It panics if v is not addressable.
//
// Go documents it as uintptr(v.Addr().UnsafePointer()), and that is what this answers. The auto body
// returned uintptr(v.ptr), the Go data word this bridge never populates (see InterfaceData), so the
// number named nothing: go-cmp's unexported-field read, NewAt(f.Type, v.UnsafeAddr()+f.Offset), then
// had no storage to resolve. Through Addr the answer is the aliased box's token, REGISTERED by
// reflectPointerToken, so NewAt resolves it, and token + a Go field offset, back to real storage.
//
// It stays the ORDER TOKEN where Pointer now answers the box's own number (the %p decision, 2026-11-22, option A; 1721a77ac4):
// NewAt resolves EXACT ONLY through the token table (ruled 2026-10-04), so a pinned address plus a field offset would
// miss it and fall to a zero box, which is go-cmp's unexported-field read. The cost is the disclosed residual: for
// reference-free storage, UnsafeAddr differs from uintptr(unsafe.Pointer(&field)).
//
// The address was tried again once NewAt resolved it (2026-12-27, issue 82), and it is not the answer. It is x's own only
// while a pointer pins x, and a program keeps UnsafeAddr as a key for longer: of 6,000 live []struct whose first element was
// asked with collections between, over 2,000 got the number another one had been given. The token gave each its own.
public static uintptr UnsafeAddr(this Value v) {
    if (v.typ() == nil) {
        throw panic(Ꮡ(new ValueError("reflect.Value.UnsafeAddr"u8, Invalid)));
    }
    if ((flag)(v.flag & flagAddr) == 0) {
        throw panic("reflect.Value.UnsafeAddr of unaddressable value");
    }
    return reflectPointerToken(v.Addr(), asNumber: false);
}

// InterfaceData returns a pair of unspecified uintptr values.
//
// THE CONTRACT HERE IS THE ABSENCE OF ONE, AND THAT IS WHAT MAKES THIS ANSWERABLE. Go's own doc
// declares the API deprecated and BOTH words unspecified: "the memory model makes no guarantee",
// and the pair "does not carry a type". So there is no address a caller may portably read out of
// this — reading word 1 AS an address is already outside what Go promises. The bridge could not
// honor such a read in any case: a bridge Value carries a boxed managed object (see the header of
// this file) and its `ptr` word is unused, which is exactly why the converted form — a raw
// `~(ж<array<uintptr>>)(uintptr)(v.ptr)` deref — nil-panicked here.
//
// What the word DOES carry observable meaning about, and what reflect's own tests read it for, is
// DIRECT-IFACE-NESS: whether an interface holding this dynamic type stores the value itself in the
// data word (pointer-shaped — so a zero value reads 0) or a pointer to a copy (so the word is an
// address, and never 0). That is a TYPE-LEVEL classification the bridge computes truthfully, so
// this reimplements the CONTRACT at the boundary rather than the mechanism, the same doctrine
// sync's Mutex follows. The word is a CLASSIFICATION SIGNAL, NOT AN ADDRESS — do not add a
// consumer that dereferences it.
//
// The classification comes from GoReflect.GoIsDirectIface, the SAME authority abi.synthType stamps
// TFlagDirectIface from (Go 1.26 moved the bit from Kind_ to TFlag and made the rule a size test,
// Size_ == PtrBytes == PtrSize), so the descriptor bit and this word cannot disagree about one type.
public static array<uintptr> InterfaceData(this Value v) {
    v.mustBe(reflect_package.Interface);
    var data = new array<uintptr>(2);
    object? cur = v.live;
    // A nil interface has neither a type nor data — Go reads {0, 0} out of the eface directly.
    if (cur is null) {
        return data;
    }
    System.Type dyn = GoReflect.GoDynamicTypeOf(cur);
    nint[]? dims = GoReflect.ArrayDimsOfValue(cur);
    // Word 0 stands for the dynamic TYPE descriptor: present, therefore non-zero.
    data[0] = interfaceWordToken(cur);
    // Word 1 is the data word. Pointer-shaped: the value IS the word, so it is 0 exactly when the
    // single pointer it reduces to is nil. Otherwise the value lives behind a pointer, and an
    // address is never 0 — including for a zero-SIZE type, where Go points every such value at
    // runtime.zerobase, which is precisely the [0]*byte half of TestArrayOfDirectIface.
    data[1] = GoReflect.GoIsDirectIface(dyn, dims)
        ? (GoReflect.GoDirectIfaceWordIsNil(cur, dyn, dims) ? 0 : interfaceWordToken(cur))
        : interfaceWordToken(cur);
    return data;
}

} partial class reflect_package {

// A stable, non-zero stand-in for an interface word: the word's IDENTITY TOKEN, the same fallback
// reflectPointerToken ends on. Never 0 (a present word is the property the caller is entitled to
// observe), unique among live objects, and refused as an address (ManagedPointerTokens.IdentityBand).
internal static uintptr interfaceWordToken(object cur) {
    return ((uintptr)ManagedPointerTokens.IdentityToken(cur));
}

// A slice's Go data address is `&s[low]` — its BACKING STORE plus its window offset — so the token is
// the storage's identity token displaced by `low * elemsize`, as Go's address is: two windows of one
// backing token equal at the same start and differ by the element size per element. The storage is
// the same identity root deepValueEqual's cycle detection keys on. A nil slice has no storage and
// tokens 0, which is what the nil test one level up already answers for every other kind. A
// displacement past 4 GiB wraps inside the 32-bit displacement field (ManagedPointerTokens.IdentityBand).
// RESIDUAL, stated: a NAMED slice type (`type S []T`, converted to its own non-generic struct) is not a
// slice<T>, so the element type is not read and the displacement steps by 1 per element where Go steps
// by the element size. Identity and ordering still hold; only the byte distance between two windows of
// one backing differs.
private static uintptr sliceStorageToken(object boxed) {
    (object? data, nint low) = sliceData(boxed);
    if (data is null) {
        return 0;
    }
    nuint elemSize = 1;
    System.Type? elem = boxed.GetType().IsGenericType ? boxed.GetType().GetGenericArguments()[0] : null;
    if (elem is not null && GoReflect.TryGoSizeOf(elem, null, out nuint size) && size > 0) {
        elemSize = size;
    }
    return ((uintptr)(ManagedPointerTokens.IdentityToken(data) + (nuint)(uint)unchecked((nuint)low * elemSize)));
}

// delegateMethodToken orders a func value by the METHOD it invokes rather than by the delegate
// object holding it, so two method values of one method token equally and two different methods do
// not. The identity is the MethodInfo OBJECT — see the note at the read below for why it is not
// RuntimeMethodHandle, which is the obvious choice and the wrong one here.
//
// A delegate whose target method cannot be read falls back to the instance identity, which is
// today's behaviour: worse than the collapse but never wrong on its own terms.
private static uintptr delegateMethodToken(Delegate d) {
    // golib's one unwrap rule: a defined func type's conversion `Fn(f)` is a delegate over f's Invoke, and the function
    // is f's, as in Go, so the token reads the delegate the value stands for (GoFuncPair.Underlying). Keyed on the
    // conversion's own Method, every such value tokened by the source delegate TYPE's Invoke (client-go rest's
    // TestConfigSprint, %p of a WrapperFunc field).
    d = global::go.golib.PullSeq.Function(d);
    System.Reflection.MethodInfo? method = d.Method;
    if (method is null) {
        return ((uintptr)ManagedPointerTokens.IdentityToken(d));
    }
    // MethodHandle THROWS for a DynamicMethod (InvalidOperationException), and reflect's own
    // Method(i) builds its func values as dynamic methods -- which is the row's actual path, found
    // only by running it. So the identity comes from the MethodInfo OBJECT, which is defined for
    // every method kind, and is one object per method on the JIT runtime. Native AOT builds a new one
    // on every read, so there the first one read stands for the method (ManagedPointerTokens.MethodKey).
    //
    // A METHOD VALUE (receiver bound) tokens by a per-method key instead: Go runs every method value
    // of T.M through one `-fm` wrapper whose pc is not T.M's (ManagedPointerTokens.IsMethodValue).
    if (ManagedPointerTokens.IsMethodValue(d)) {
        return ((uintptr)ManagedPointerTokens.IdentityToken(ManagedPointerTokens.MethodValueKey(method)));
    }
    // A value-receiver method value is a lambda, one at each place it is written, and so is a method expression with no C#
    // method to name: they token by Go's one wrapper.
    if (ManagedPointerTokens.WrapperKey(method) is { } wrapperKey) {
        return ((uintptr)ManagedPointerTokens.IdentityToken(wrapperKey));
    }
    return ((uintptr)ManagedPointerTokens.IdentityToken(ManagedPointerTokens.MethodKey(method)));
}

// The value in the interface adapters it is held in.
internal static object? unwrapAdapters(object? cur) {
    while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter) {
        cur = interfaceAdapter.Value;
    }
    if (cur is IжAdapter { Box: not null } pointerAdapter) {
        cur = pointerAdapter.Box;
    }
    // A value-sourced adapter wrapping a NIL delegate (a named func type crossing a foreign
    // interface boundary) has a non-null SHELL around a null wrapped value — unwrap before a
    // nilness test, or the shell's own identity hash stands in for a nil func's address.
    if (cur is IValueAdapter valueAdapter) {
        cur = valueAdapter.Value;
    }
    return cur;
}

// The pointer to the storage of a slice or a string: `&s[0]`, or for a slice of length 0 the first element of the storage behind
// it, as in Go. The pointer carries the element's box, so NewAt, unsafe.Add and `(*T)(p)` read and write the element, and the
// box keeps the storage alive, as it does for `unsafe.Pointer(&s[0])`. Null for every other value, for a slice of capacity 0 and
// for an empty string, which have no element.
internal static @unsafe.Pointer? firstElementPointer(object? cur) {
    if (cur is ISlice slice) {
        return slice.Capacity > 0 && GoReflect.ElementType(cur.GetType()) is { } elem
            ? @unsafe.Pointer.FromFirstElement(GoReflect.ElementAliasBoxOfValue(GoReflect.SliceWindow(cur, elem, 0, 1), elem, 0))
            : null;
    }
    if (cur is null || cur is not @string && GoReflect.KindOf(cur.GetType()) != GoReflect.String) {
        return null;
    }
    object? text = cur is @string || !GoReflect.TryUnwrapWrapperValue(cur, out object? unwrapped) ? cur : unwrapped;
    return text is @string { Length: > 0 } s ? @unsafe.Pointer.FromFirstElement(@unsafe.StringData(s)) : null;
}

// asNumber: whether a pointer answers its own number (ManagedPointerTokens.PointerNumber: what unsafe.Pointer(p) carries,
// so `%p` agrees with it) or its order token (UnsafeAddr, for NewAt's exact resolve). Every other kind answers the same
// either way.
internal static uintptr reflectPointerToken(Value v, bool asNumber = true) {
    object? cur = unwrapAdapters(v.live);
    // A defined unsafe.Pointer (`type P unsafe.Pointer`) is a wrapper struct over the pointer whose address is asked for.
    cur = unsafePointerOf(cur) ?? cur;
    // A nil CHANNEL (or any other golib container struct whose zero value is Go's nil — a boxed
    // struct is never a null REFERENCE, only its backing core is) needs the same zero-address
    // answer a nil pointer gets, or two independently-boxed copies of "the same" nil channel
    // read as two different addresses (RuntimeHelpers.GetHashCode on two separate boxings) —
    // wrong for any direct reflect.Value.Pointer()/UnsafePointer() call on a nil channel, even
    // though it turned out NOT to be net/http's TestReadRequest divergence (that one's
    // deepValueEqualBoxed default-case path never reaches this function; see the readrequest
    // chip's mailbox report). GoReflect.IsNilGoValue already answers the nil question correctly
    // and generally — INilPointer for pointers, IMap.IsNil for maps, and (the channel case) the
    // type's own `== nil` operator — so it strictly widens the narrower pointer-only check it
    // replaces without narrowing any existing answer.
    if (cur is null || GoReflect.IsNilGoValue(cur)) {
        return 0;
    }
    if (firstElementPointer(cur) is { } element) {
        return ((uintptr)element);
    }
    // A TYPE DESCRIPTOR pointer has a number of its own that follows the type's name — see typeDescriptorNumber.
    if (typeDescriptorNumber(cur) is {} descriptorNumber) {
        return descriptorNumber;
    }
    // Pointer-bearing golib values answer their own stable, order-consistent address token
    // (equal pointers token equally; same-storage element pointers order by index; channel
    // copies share their core's token — internal/fmtsort orders map keys by this).
    //
    // A MAP or a SLICE is the case that cannot use the boxed value's own identity: Go's
    // UnsafePointer answers the STORAGE address — the hmap for a map, `&s[0]` for a slice — while
    // the managed value is a HEADER STRUCT, freshly boxed on every read out of a slot. So two
    // reads of ONE Go map tokened differently, which is not a wrong ORDER (nothing orders maps) but
    // a broken IDENTITY, and identity is exactly what encoding/json's cycle detector asks for:
    // `e.ptrSeen[v.UnsafePointer()]` never matched an entry it had itself stored, so a
    // self-referential map or slice was never detected, `interfaceEncoder`→`mapEncoder` recursed
    // without bound, and the process died of stack exhaustion (0xc00000fd) — taking every verdict
    // the run had not yet produced with it. The storage identity is the SAME root deepValueEqual
    // keys its cycle detection on (mapBacking / sliceData; ManagedPointerTokens.MapOrChanNumber answers the same store), so the two walks cannot disagree about
    // what "the same map" means. A slice folds its window offset in, as Go's `&s[0]` does.
    // Anything else (a func delegate) falls back to reference identity.
    uintptr token = cur switch {
        INilPointer p => ((uintptr)(asNumber ? ManagedPointerTokens.PointerNumber(p) : p.PointerOrderToken)),
        // A channel's core or a map's store: the number its word and an interface's Data word have too.
        IChannel or IMap => ((uintptr)ManagedPointerTokens.MapOrChanNumber(cur)!.Value),
        ISlice => sliceStorageToken(cur),
        // A FUNC value is a delegate, and a delegate is minted FRESH on every read of a method value
        // — `ValueOf(p).Method(1)` hands back a new closure each time — so the default arm below,
        // which tokens the instance, answers a different address for the same function twice.
        // Measured: 0x1d11510 then 0x39e11db for one method value read twice, where Go is stable.
        //
        // Go's answer is the address of `methodValueCall`, the shared trampoline EVERY method value
        // runs through, identical whatever the receiver — which is why reflect's own TestMethodValue
        // asserts two different receivers share a pointer. Go documents Pointer() as "the underlying
        // code pointer", explicitly not unique per value. So keying on the TARGET METHOD is not an
        // approximation of Go here; it is the same collapse Go performs, and it is the same move the
        // arms above make: a map tokens its backing, a channel its core, a pointer its order token —
        // each replaces the box in hand with the thing the box is a view of.
        Delegate d => delegateMethodToken(d),
        // Every arm but a pointer's mints an IDENTITY TOKEN (ManagedPointerTokens.IdentityBand):
        // unique among live objects, which gojq's allocator relies on (it keys a Go map on Pointer()),
        // and refused as an address if converted back and dereferenced. Before, these were identity
        // HASHES below 2^32, which collide and read as low user addresses.
        _ => ((uintptr)ManagedPointerTokens.IdentityToken(cur))
    };
    // Go also permits the OTHER direction — converting the scalar back to a pointer and
    // dereferencing it (`(*bool)(v.FieldByName(name).Addr().UnsafePointer())`, go/types'
    // check_test.go) — which an order token alone cannot serve, because the box it named is
    // exactly what the projection to a scalar drops. Remember the association so the uintptr →
    // pointer conversion can put it back; the token VALUE is unchanged, so every consumer that
    // only orders or nil-tests the result sees precisely what it saw before.
    // The type-descriptor path above is deliberately excluded: its tokens are packed type NAMES,
    // shared by every descriptor with the same name, and so are not identities to recover.
    //
    // An unsafe.Pointer VALUE names what it points at, not itself: the token is its number, and the
    // association is to its referent. Registering the Pointer object made the round trip resolve to
    // that object rather than to the box it retains, so `ValueOf(u).UnsafePointer() == u` compared
    // the Pointer's identity against the box's and answered false for the very pointer the Value
    // holds (reflect's TestValuePointerAndUnsafePointer/unsafe.Pointer).
    object registered = cur is @unsafe.Pointer { Referent: { } referent } ? referent : cur;
    ManagedPointerTokens.Register((nuint)token.Value, registered);
    return token;
}

// unsafePointerOf answers the pointer a value of Kind UnsafePointer holds, itself or through a defined type's wrapper;
// null for any other value, and for a wrapper over nil.
internal static @unsafe.Pointer? unsafePointerOf(object? value) {
    if (value is @unsafe.Pointer pointer) {
        return pointer;
    }
    return value is not null and not INilPointer && GoReflect.KindOf(value.GetType()) == GoReflect.UnsafePointer &&
        GoReflect.TryUnwrapWrapperValue(value, out object? held) ? held as @unsafe.Pointer : null;
}

// typeDescriptorNumber answers the number of a pointer to a TYPE DESCRIPTOR (*rtype or *abi.Type): Pointer, UnsafePointer
// and `%p` of a reflect.Type. Two things are read from it.
//
// IDENTITY. In Go it is the descriptor's address, so two types never share one: ugorji/go/codec keys its table of functions
// on `reflect.ValueOf(t).Pointer()`. It was the first eight bytes of the type's name, and `main.User` and `main.UserID`
// were one number.
//
// ORDER. internal/fmtsort compares interface-kinded map keys by their dynamic types, by comparing the two descriptor
// pointers arithmetically (`compare(reflect.ValueOf(a.Elem().Type()), ...)` lands in the ΔPointer branch), so this number IS
// the printed order of `fmt.Println(map[I]int{...})`. Go's order is the linker's type-section layout, deliberately
// unspecified (fmtsort's own TestInterface asks only that the keys of one type stand together) and not a function of
// anything the managed side can see (measured: Go orders `main.Apple` before `main.Mango` in one program and after it in
// another). A box's identity would be worse than unspecified: it follows the order the program first asked in, and the
// keys of a map arrive in a random order. So a descriptor is ordered by its Go type NAME, the one `Type.String()` prints.
//
// The number is the name's first eight characters read as the digits of a number in base 97, one digit for each printable
// ASCII character in ASCII order, one below them for the name's end and one above them for anything else, with room for
// 1,176 types between two such numbers. A hash of the whole name picks the place there, so that two types with one
// beginning print in one order in every run. A type whose place is taken goes to the next free number: a number is one
// type's alone for the life of the process, whatever the names. Every number is below 2^63 and above 2^56: no address, and
// none of the numbers that golib tags.
//
// Returns null for anything that is not a descriptor, and for a descriptor with no managed type or no name.
internal static uintptr? typeDescriptorNumber(object box) {
    ref readonly abi.Type descriptor = ref System.Runtime.CompilerServices.Unsafe.NullRef<abi.Type>();
    switch (box) {
    case ж<rtype> Ꮡrt:
        descriptor = ref Ꮡrt.Value.t;
        break;
    case ж<abi.Type> Ꮡt:
        descriptor = ref Ꮡt.Value;
        break;
    default:
        return null;
    }
    if (descriptor.sysType is not {} st) {
        return null;
    }
    // One type, one key: the pair reflect's own canonical Type is kept under (canonType). Types that == can call equal have one number, that of
    // the plain one (golib's GoReflect.SharedTypes.cs).
    if (!descriptor.exact) {
        st = GoReflect.StoredTypeOf(st);
    }
    string dimsKey = abi.descriptorDimsKey(descriptor.arrayDims, descriptor.funcParamDims, descriptor.chanDirChain, descriptor.keyDims,
        descriptor.exact ? descriptor.funcInChanDirs : null, descriptor.exact ? descriptor.funcOutChanDirs : null, descriptor.funcSig);
    if (s_typeNumbers.TryGetValue((st, dimsKey), out nuint known)) {
        return ((uintptr)known);
    }
    nuint number = nameNumber(GoReflect.GoTypeName(st, descriptor.arrayDims));
    if (number == 0) {
        return null;
    }
    lock (s_typeNumbersTaken) {
        if (!s_typeNumbers.TryGetValue((st, dimsKey), out known)) {
            known = number;
            while (!s_typeNumbersTaken.Add(known)) {
                known++;
            }
            s_typeNumbers[(st, dimsKey)] = known;
        }
    }
    return ((uintptr)known);
}

private static readonly System.Collections.Concurrent.ConcurrentDictionary<(System.Type, string), nuint> s_typeNumbers = new();
private static readonly System.Collections.Generic.HashSet<nuint> s_typeNumbersTaken = new();

private static nuint nameNumber(string name) {
    if (name.Length == 0) {
        return 0;
    }
    const int Digits = 8, Room = 1176;
    ulong number = 0;
    uint hash = 2166136261; // FNV-1a: string.GetHashCode differs from run to run
    for (int i = 0; i < Digits; i++) {
        number = number * 97 + (i >= name.Length ? 0UL : name[i] is >= ' ' and <= '~' ? (ulong)(name[i] - ' ' + 1) : 96UL);
    }
    foreach (char c in name) {
        hash = unchecked((hash ^ c) * 16777619);
    }
    return (nuint)(number * Room + hash % Room);
}

// The managed backing for a MapIter: the map's enumerator (a golib map<K,V> enumerates as
// IEnumerable of KeyValuePair<K,V>). The Go hiter-based iteration has no managed form.
partial struct MapIter {
    [GoReflectCompanion] internal IEnumerator? mapEnum;

    // The map's DECLARED key and value types, plus the map Value's read-only bits. Go types every
    // entry Value by the map's declared types — the same slot rule Index/Field follow — so an
    // interface-keyed map yields Kind Interface keys whatever the dynamic value is, and a NIL key or
    // value is a VALID nil Value of that type rather than the invalid zero Value.
    [GoReflectCompanion] internal System.Type? mapKeyType;
    [GoReflectCompanion] internal System.Type? mapValueType;
    [GoReflectCompanion] internal flag mapRO;

    // The declared types' ARRAY LENGTHS, which the managed key and value types do not carry (array<T> has no length
    // in its type): the map descriptor's keyDims and arrayDims, read as Type().Key() and Type().Elem() read them.
    // Without them a `map[[3]int]V` key or a `map[K][2]T` value reads `[]int` / `[]T` (see mapEntryDims).
    [GoReflectCompanion] internal nint[]? mapKeyDims;
    [GoReflectCompanion] internal nint[]? mapValueDims;

    // Go's three iterator states, which `mapEnum` alone cannot express. Go reads them off the hiter:
    // `iter.m.IsValid()` (is a map associated at all), `iter.hiter.initialized()` (has Next run yet),
    // and `mapiterkey(&iter.hiter) == nil` (has iteration passed the end). Each gates a DIFFERENT
    // panic, so collapsing them loses Go's distinctions — and a null `mapEnum` cannot stand in for
    // any of them, because a NIL map is a perfectly valid associated map whose enumerator is null
    // while Next must still answer false rather than panic.
    [GoReflectCompanion] internal bool mapAssociated;
    [GoReflectCompanion] internal bool mapStarted;
    [GoReflectCompanion] internal bool mapExhausted;
}

} partial class reflectᴛValue {

// MapRange returns a range iterator for a map.
public static ж<MapIter> MapRange(this Value v) {
    v.mustBeKind("reflect.Value.MapRange"u8, Map);
    ref var it = ref heap<MapIter>(out var Ꮡit);
    bindMapIter(ref it, v);
    return Ꮡit;
}

} partial class reflect_package {

// The one place an iterator is bound to a map Value — shared by MapRange and Reset so the two can
// never disagree about what "associated" means.
internal static void bindMapIter(ref MapIter it, Value v) {
    it.mapEnum = v.live is IEnumerable e ? e.GetEnumerator() : null;
    System.Type? mapType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    it.mapKeyType = GoReflect.DescribedKeyType(mapType);
    it.mapValueType = GoReflect.DescribedElementType(mapType);
    (it.mapKeyDims, it.mapValueDims) = mapEntryDims(v);
    it.mapRO = (flag)(v.flag & (flag)(flagRO | flagDeclared));
    // A NIL map is valid and associated; its enumerator is simply null (Next answers false).
    it.mapAssociated = v.IsValid();
    it.mapStarted = false;
    it.mapExhausted = false;
}

// mapEntryDims is a map Value's declared KEY and ELEMENT array lengths, the cargo its descriptor carries: keyDims for
// the key, and arrayDims, which a map passes to its element unshifted, exactly as Type().Key() and Type().Elem() read
// them. A Value read out of the map (MapIndex, MapIter.Key, MapIter.Value, MapKeys) is typed with them, so a
// `map[string][2]int` entry is a `[2]int` and Len reads 2, as in Go; typed by the managed type alone it read `[]int`.
internal static (nint[]? keyDims, nint[]? elemDims) mapEntryDims(Value v) {
    return v.typ_ == nil ? (null, null) : (v.typ_.Value.keyDims, v.typ_.Value.arrayDims);
}

} partial class reflectᴛValue {

// MapKeys returns a slice containing all the keys present in the map, in unspecified order.
//
// The converted body reinterprets the descriptor as a *mapType (`v.typ().Reinterpret<abi.Type,
// mapType>()`) to read the map's key type off the embedded abi.MapType. That reinterpret is NOT the
// managed-box aliasing case toRType relies on: a synthesized descriptor is a bare abi.Type with no
// abi.MapType allocated behind it, and the emitted mapType holds its embed as a REFERENCE (the
// promoted ᏑʗMapType box), so the reinterpreted field reads whatever the descriptor's first word
// happens to be — go/ast's TestPrint died on exactly that. Iteration is the same hiter/mapiterinit
// machinery MapRange already replaced, so MapKeys is MapRange collected: the key-typing rule
// (declared key type, nil key included, flagRO inherited) stays in ONE place.
public static slice<Value> MapKeys(this Value v) {
    v.flag.mustBe(Map);
    // Presized from Len and TRIMMED to what iteration actually yielded, exactly as Go's own body
    // does: the length is read before the walk, so a concurrent writer can only make the walk
    // shorter (Go tolerates the race and documents it as the caller's problem).
    var keys = new Value[(nint)v.Len()];
    nint i = 0;
    var iter = v.MapRange();
    while (i < keys.Length && iter.Next()) {
        keys[i] = iter.Key();
        i++;
    }
    return new slice<Value>(keys)[..((int)i)];
}

// MapIndex returns the value associated with key in the map v, or the INVALID zero Value when the
// key is absent or v is a nil map. Same root as MapKeys above — the converted body reinterprets the
// descriptor as a *mapType and then reads the entry through Go's mapaccess/mapaccess_faststr
// runtime intrinsics. The key marshals into the map's STATIC key type under Go assignability, the
// same relation (and the same failure-text shape) SetMapIndex applies on the write side.
public static Value MapIndex(this Value v, Value key) {
    v.flag.mustBe(Map);
    System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
    System.Type? keyType = GoReflect.DescribedKeyType(st);
    System.Type? elemType = GoReflect.DescribedElementType(st);
    if (keyType is null || elemType is null) {
        return new Value(nil);
    }
    // ORDER IS THE CONTRACT HERE, not a detail. Go checks the KEY's assignability before it touches
    // the map at all — `key.assignTo("reflect.Value.MapIndex", tt.Key, nil)` runs ahead of
    // mapaccess, and the nil-map answer is decided INSIDE mapaccess, after that check. Doing the
    // nil-map early return first made a wrong-typed key on a NIL map answer "miss" where Go panics,
    // which is exactly what TestMap asserts: it sets mv to its zero value (nil) on the line before
    // and then indexes it with a key of the wrong defined type.
    // Go applies ASSIGNABILITY here, which is stricter than what TryMarshalAssignable accepts: that
    // helper is ALSO the conversion path, and Go's Convert admits two DIFFERENT named types with
    // identical underlying (`type A int` → `type B int`) while assignment does not — a 70,071-admit
    // census over this suite found the helper's arms 99.99% correct-Go conversions with exactly ONE
    // assignment-wrong admit, and it is THIS site (`type S string` key into a `string`-keyed map).
    // So the fix is the caller-side assignment gate below, not a change to the shared helper (which
    // would refuse 70k legal conversions) and NOT the bridge's Type.AssignableTo (measured wrong at
    // this site: 48 → 49, 0 fixed / 1 broken — it carries interface/conversion logic this does not
    // want). See the board's unwrap-arm disposition (2026-09-02).
    //
    // The rule, narrowly: two DIFFERENT Go-NAMED types are never assignable (identity passes; a
    // named↔unnamed pair passes and is left to the helper's named/unnamed arms; an INTERFACE
    // destination passes and is left to the helper's interface arm, since a concrete type IS
    // assignable to an interface it satisfies). A predeclared type like `string` is NAMED (spec).
    // The both-named refusal used to be re-derived HERE, ahead of the helper. It is RETIRED:
    // TryMarshalAssignable now enforces Go's assignability at its own arms when the caller asks
    // for it (GoTypeRelation.Assignable, below), and the branch immediately following throws the
    // identical text -- so the rule lives in one place and this caller keeps its own message.
    // The key is marshalled as SetMapIndex stores it (storedDatum): a typed-nil *T key into an
    // interface-keyed map is (type=*T, value=nil), and its raw datum looked up the NIL interface key.
    if (refusesInterfaceSource(key, keyType, v.typ_) ||
        !GoReflect.TryMarshalAssignable(storedDatum(key, v.Type().Key().Kind(), keyType), keyType, out object? k, GoReflect.GoTypeRelation.Assignable)) {
        // Go's own text, from assignTo: "value of type", not "key of type".
        throw panic("reflect.Value.MapIndex: value of type " + sourceTypeName(key) +
                    " is not assignable to type " + GoReflect.GoTypeName(keyType));
    }
    object? liveMap = v.live;
    // Indexing a nil map is legal and yields the zero Value — unlike ASSIGNING to one, which
    // panics — so this is a miss, not an error. The key is still HASHED first (Go's mapaccess
    // runs mapKeyError on a nil map too), so an unhashable interface key panics even here.
    if (liveMap is null || (liveMap is IMap nilProbe && nilProbe.IsNil)) {
        GoReflect.CheckMapKeyHashable(k);
        return new Value(nil);
    }
    if (!GoReflect.TryGetMapEntry(liveMap, keyType, elemType, k, out object? e)) {
        return new Value(nil);
    }
    // Typed by the map's DECLARED element type, inheriting BOTH operands' read-only bits (Go's
    // `fl := (v.flag | key.flag).ro()`) — the same slot rule MapIter.Value follows, so a lookup and
    // a range over one map agree. The element's array lengths ride along (mapEntryDims).
    return withoutChanDir(makeTypedValue(e, elemType, mapEntryDims(v).elemDims, (flag)((flag)(v.flag | key.flag) & (flag)(flagRO | (flag)(v.flag & flagDeclared)))));
}

// ==== Phase-3 write-back: Set, Zero, methodName ====

// Set assigns x to the value v (v must be addressable and x assignable to v's type — Go's
// assignTo). Marshalling and the assignability decision share the golib machinery emitted
// asserts use (GoReflect.TryMarshalAssignable): identity — with adapter/box unwrap, so an
// interface-held *T stores its receiver box — or interface-implements, where a typed-nil
// pointer source stores its canonical nil box wrapped for the destination (a NON-nil interface
// holding (*T)(nil), Go's packEface result). The store writes through the aliased ж box's slot
// ref; a structurally nil box panics Go-style before any write (blessing condition Q1a).
public static void Set(this Value v, Value x) {
    v.flag.mustBeAssignable();
    x.flag.mustBeExported();
    System.Type? dstType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    if (dstType is null || v.addrBox is null) {
        throw panic("reflect: Set using unaddressable value");
    }
    // The slot's channel DIRECTION rides on its descriptor, not its managed type (channel<T> erases it):
    // a directional source is assignable to a slot of the same direction and refused by a bidirectional
    // one (7f -- TestConvert's channel rows Set a converted `chan<- int` into New(chan<- int).Elem()). The
    // panic names both DESCRIPTORS, as Go's v.typ().String() does; the live managed type spells neither
    // a direction nor a defined type's name.
    Type dstReflectType = v.Type();
    // An element of a slice or an array is a slot whose direction its container's type does not say (openChanDir), and so is
    // the variable that New makes for a type without one, such as a container's Elem().
    GoChanDir dstDir = chanDirOfReflectType(dstReflectType);
    object? datum = storedDatum(x, v.kind(), dstType);
    GoChanDir slotDir = datum is IChannel && (v.addrBox.GetType() is { IsGenericType: true } box && box.GetGenericTypeDefinition() == typeof(ElemRefBox<>) || s_openChanSlots.TryGetValue(v.addrBox, out _))
        ? openChanDir(datum, dstType, dstDir)
        : dstDir;
    if (refusesInterfaceSource(x, dstType, v.typ_) ||
        !GoReflect.TryMarshalAssignable(datum, dstType, out object? marshalled, GoReflect.GoTypeRelation.Assignable, slotDir)) {
        throw panic("reflect.Set: value of type " + x.Type().String() +
                    " is not assignable to type " + dstReflectType.String());
    }
    // A bidirectional source NARROWING into a directional slot takes the slot's cargo: in Go the stored
    // value has the slot's static type, and Interface() here re-describes the VALUE.
    if (dstDir is GoChanDir.Send or GoChanDir.Recv && marshalled is IChannel { Direction: GoChanDir.Unstamped } narrowed) {
        marshalled = GoReflect.WithChanCargo(marshalled, ChanCargo.Of(chanDirChainOfReflectType(dstReflectType),
                                                                       arrayDimsOfReflectType(dstReflectType) ?? narrowed.Cargo?.ElemDims));
    }
    GoReflect.WritePointerSlot(v.addrBox, marshalled);
}

} partial class reflect_package {

// Zero returns a Value representing the zero value for the specified type, total over every
// kind through the shared golib rule (GoReflect.ZeroValueOf): pointer kinds the canonical
// typed-nil box (one nil encoding system-wide); interface/func kinds a valid nil Value;
// slice/map/chan kinds their nil container struct default; array kinds a dims-sized backing
// when the descriptor carries dims. quick's sizedValue probes Zero(t).Interface().(Generator)
// for EVERY generated type, so Zero must never throw for a representable kind. An unnamed array
// type whose length nothing carries is not representable: it refuses by name, as Len does.
public static Value Zero(Type typ) {
    if (typ == default!) {
        throw panic("reflect: Zero(nil)");
    }
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null) {
        throw panic("reflect: Zero of non-synthesized type");
    }
    // An unnamed array type whose length nothing carries refuses by name, exactly as Len does: a
    // 0-length backing is a wrong answer, not a zero value. typ.Len() reads the carried dims, then a
    // named array's declared length, and otherwise throws UnknownGoSize naming the type ([?]T).
    if (typ.Kind() == Array) {
        typ.Len();
    }
    nint[]? dims = arrayDimsOfReflectType(typ);
    // The fabricated zero carries the descriptor's CHANNEL DIRECTION for the same reason it is
    // sized from its array dims: the value must describe itself the way the type does, or the
    // cargo dies the moment it is boxed and re-described.
    GoChanDir chanDir = chanDirOfReflectType(typ);
    // And its map-key dims: a map's own, or those of the map a slice, array, channel or pointer's element chain reaches.
    return exactlyLike(typ, makeTypedValue(GoReflect.ZeroValueOf(st, dims, chanDir), elementSysTypeOf(typ)!, dims, default, GoChanDir.Unstamped, keyDimsOfReflectType(typ)));
}

// New returns a Value representing a pointer to a new zero value for the specified type —
// a fresh ж<T> heap box (never nil; the canonical-nil singleton is a DIFFERENT instance), its
// pointee sized from the descriptor's array dims when present (reflect.New([100]T) must
// allocate a real 100-element backing — TestSliceRoundTrip's dst side).
public static Value New(Type typ) {
    if (typ == default!) {
        throw panic("reflect: New(nil)");
    }
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null) {
        throw panic("reflect: New of non-synthesized type");
    }
    // An unnamed array type whose length nothing carries refuses by name, exactly as Len does: a
    // 0-length backing is a wrong answer, not a zero value. typ.Len() reads the carried dims, then a
    // named array's declared length, and otherwise throws UnknownGoSize naming the type ([?]T).
    if (typ.Kind() == Array) {
        typ.Len();
    }
    nint[]? dims = arrayDimsOfReflectType(typ);
    GoChanDir chanDir = chanDirOfReflectType(typ);
    // The box carries the type's array lengths whenever its zero value cannot: a nil slice, map, pointer or channel
    // has no element to measure, so Interface() would hand out a box whose CLR type names no length (*[][]uint8 for
    // New([][2]byte)). An array pointee says its own length, so it keeps the plain box.
    nint[]? keyDims = keyDimsOfReflectType(typ);
    object? zero = GoReflect.ZeroValueOf(st, dims, chanDir);
    object box = typ.Kind() == Array
        ? GoReflect.NewPointerBox(st, zero)
        : GoReflect.NewPointerBox(st, zero, dims, keyDims);
    if (zero is IChannel && chanDir == GoChanDir.Unstamped) {
        s_openChanSlots.AddOrUpdate(box, box);
    }
    // The POINTER descriptor carries its pointee's direction AND dims unshifted, so Elem() hands
    // them back: New(t).Elem().Type() is t for a pointer-to-array t (TestConvert's Set rows read
    // `New(t2).Elem().Type() != tt.out.Type()` -- true with a dims-less pointer, the descriptor
    // spelled *[]uint8 beside the box's own *[0]uint8).
    return exactlyLike(typ, makeTypedValue(box, typeof(ж<>).MakeGenericType(elementSysTypeOf(typ)!), dims, default, GoChanDir.Unstamped, keyDims));
}

// NewAt returns a Value representing a pointer to a value of the specified type, using p as that
// pointer -- Go's reflect.NewAt.
//
// The auto body built its result type with the INTERNAL blob-based ptrTo (type.cs:1180): it reads
// PtrToThis/typeOff, a name-blob String(), and typesByString -- the same typelinks() stub the ArrayOf
// hand-own documents -- off a linker blob a SYNTHESIZED descriptor never has. So verifyGCBitsSlice ->
// NewAt -> ptrTo nil-dereferenced (type.cs:1186) the moment C2's gcbits carried TestGCBits into this
// body. The bridge already builds *T with ZERO blob machinery: New and PointerTo both take
// `abi.synthType(ж<st>)`, and that is `typeof(ж<>).MakeGenericType(st)` here -- the same call New
// makes one function up. The box aliases p (a native box where p is a raw address, the reflect
// projection's own box where p resolves to one); gcbits reads the POINTEE type and dims off the
// result's descriptor, which is what TestGCBits' slice path needs, so the pointer identity is not
// asked here (a NewAt consumer that DID ask it would reopen the disclosed SliceAt pointer-identity
// ruling, not this row).
public static Value NewAt(Type typ, @unsafe.Pointer p) {
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null) {
        throw panic("reflect: NewAt of non-synthesized type");
    }
    // A nil p is a nil *T, as in Go: protobuf's nil message is NewAt(t, nil).Interface(), and a zero box in its place made
    // proto.Clone of a nil *FileOptions an empty message.
    if (p is null || ((uintptr)p == 0 && p.RetainedSource is null or INilPointer { IsNilPointer: true })) {
        return Zero(PointerTo(typ));
    }
    nint[]? dims = arrayDimsOfReflectType(typ);
    GoChanDir chanDir = chanDirOfReflectType(typ);
    // On a MISS the box carries the POINTEE type over a zero, exactly as New does. gcbits --
    // verifyGCBits' only caller here -- reads that pointee type and dims off the result's
    // descriptor, never p's memory. A raw-address box `(ж<st>)(uintptr)p` would fault (0xc0000005):
    // a slice's UnsafePointer is a storage HASH, not an address, and a native box over it
    // dereferences to nowhere on the first read. The SliceAt-disclosed identity class is untouched:
    // the resolution below reads the token table and changes no token value.
    //
    // A pointer that NAMES real storage resolves to it, so the result aliases that storage the way
    // Go's does: go-cmp reads an unexported field as `NewAt(f.Type, v.UnsafeAddr() + f.Offset)`, and
    // with the zero box every such field read as zero (cmpopts IgnoreUnexported and IgnoreFields
    // compared differing structs equal). EXACT ONLY (ruled 2026-10-04): a live token, or a live
    // token plus an offset landing exactly on a node of this type -- see
    // GoReflect.ResolveNewAtPointee. A pointer to a POINTER array over memory the Go runtime did not
    // allocate reads the foreign words it holds, through E's registered opener, and refuses by name an
    // E no compilation spells (G's ruling, 2026-10-19; GoReflect.OpenNewAtPointerArray). Every other
    // miss keeps the zero box, so gcbits' path is unchanged: its p is a tagged storage token.
    // A pointer that carries its source (an interface header's Data word, a FromBox mint) names that source first: its
    // number is a transient slot address no table resolves (GoReflect.ResolveNewAtSource). A carried source of ANOTHER
    // pointee type is read as this type through Go's own pointer conversion, after the number's registrants have been
    // asked, and refused by name where the two have no one representation (GoReflect.ReinterpretNewAtSource). A pointer
    // stepped to another element of a slice resolves through what it carries (steppedPointerAt).
    // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed NewAt over a value-type struct nothing else instantiates
    System.Type pt = typeof(ж<>).MakeGenericType(st);
    object box = GoReflect.ResolveNewAtSource(p?.RetainedSource, (nuint)(uintptr)p, st) ??
                 GoReflect.ResolveNewAtPointee((nuint)(uintptr)p, st) ?? GoReflect.ResolveNewAtCarried(p?.RetainedSource, (nuint)(uintptr)p, st) ??
                 GoReflect.BoxOfWordSlot(p?.RetainedSource, st) ??
                 arrayOnElementAt(typ, p, dims, pt) ??
                 GoReflect.ReinterpretNewAtSource(p?.RetainedSource, (nuint)(uintptr)p, st, pt) ??
                 GoReflect.OpenNewAtPointerArray((nuint)(uintptr)p, st, dims) ??
                 steppedPointerAt(typ, p, dims, pt) ??
                 GoReflect.NewPointerBox(st, GoReflect.ZeroValueOf(st, dims, chanDir));
    return makeTypedValue(arrayOfLength(typ, box, dims), pt, null, default, chanDir);
}

// GoLinknameTypedmemmove is the body a //go:linkname pull of reflect.typedmemmove forwards to (the converter's
// linknameForwardBridges, C45 TYPEDMEMMOVE-FORWARD). github.com/modern-go/reflect2 declares
// `func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)` (unsafe_link.go) and calls it from
// UnsafeStructField.Set and UnsafeSet, which json-iterator reaches; reflect's own typedmemmove is bodyless (the runtime
// pushes it) and stays a throwing stub, so before this the call was a NotImplementedException recover cannot catch.
//
// Go copies one value of the type the descriptor names from src to dst. Here the descriptor word is reflect2's: the
// Data word of a reflect.Type interface, read through the interface header view, which carries the *rtype box. The
// copy is reflect's own, NewAt(t, dst).Elem().Set(NewAt(t, src).Elem()), through the resolution NewAt performs. Where
// a pointer names no storage that resolution can reach, it refuses BY NAME: NewAt's miss answers a zero box, and a copy
// into or out of one would be a silent no-op.
public static void GoLinknameTypedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    Type t = linknameType(rtype, "reflect.typedmemmove");
    Value to = typedmemmoveTarget(t, dst, "destination", "reflect.typedmemmove");
    Value from = typedmemmoveTarget(t, src, "source", "reflect.typedmemmove");
    to.Elem().Set(from.Elem());
}

// linknameType is the reflect.Type a linkname pull's type word names: reflect2 passes the Data word of a reflect.Type
// interface, which the interface header view reads as the *rtype box. Refused by name otherwise.
private static Type linknameType(@unsafe.Pointer rtype, string fn) {
    if (rtype?.RetainedSource is not ж<rtype> descriptor || descriptor == nil) {
        throw panic(fn + ": the type word names no reflect type descriptor (go2cs reads the Data word of a reflect.Type interface)");
    }
    return new rtypeжType(descriptor);
}

// typedmemmoveTarget is NewAt(t, p) for a linkname bridge, refusing by name where NewAt would answer its zero box.
//
// One read-through, for a SOURCE of map type only: a slot HOLDING a map's word. reflect2's UnsafeMakeMap returns `&m`
// for the word makemap made, and json-iterator then copies the map out of that slot into the decoded variable
// (UnsafeSet -> typedmemmove). In Go the slot's word IS the map; here it is the word Pointer.OfWordValue minted, which
// carries the map, so the copy reads the map it carries. A destination is never read through: a copy into a fresh box
// over the carried map would drop the store.
private static Value typedmemmoveTarget(Type t, @unsafe.Pointer p, string which, string fn) {
    System.Type? st = sysTypeOfReflectType(t);
    if (st is null) {
        throw panic(fn + " of non-synthesized type");
    }
    // AOT-CONSTRUCT: type-only -- the same construction as NewAt above: typedmemmoveTarget is NewAt for the linkname pulls
    System.Type pt = typeof(ж<>).MakeGenericType(st);
    nint[]? dims = arrayDimsOfReflectType(t);
    object? box = which == "source" ? GoReflect.MapBoxOfWordSlot(p?.RetainedSource, st) : null;
    box ??= GoReflect.ResolveNewAtSource(p?.RetainedSource, (nuint)(uintptr)p, st) ??
            GoReflect.ResolveNewAtPointee((nuint)(uintptr)p, st) ?? GoReflect.ResolveNewAtCarried(p?.RetainedSource, (nuint)(uintptr)p, st) ??
            arrayOnElementAt(t, p, dims, pt) ?? GoReflect.OpenNewAtPointerArray((nuint)(uintptr)p, st, dims) ??
            steppedPointerAt(t, p, dims, pt);
    if (box is null) {
        throw panic($"{fn}: the {which} pointer names no {t.String()} storage this runtime can resolve (go2cs)");
    }
    return makeTypedValue(box, pt, null, default, chanDirOfReflectType(t));
}

// ---- reflect2's map and allocation pulls (T36 MAP-FORWARDS) ----
//
// github.com/modern-go/reflect2 declares, through //go:linkname, reflect.mapiterinit, reflect.mapiternext,
// reflect.makemap, reflect.mapassign, reflect.mapaccess and reflect.unsafe_New, and json-iterator reaches all six for a
// map it encodes or decodes. Go's runtime pushes each body (runtime/linkname_shim.go, map.go, malloc.go); the converter
// forwards each pull here (linknameForwardBridges). Each answers through reflect's own operation and refuses by name
// where a word names nothing it can resolve.
//
// A map's WORD is read two ways, and both are the map: the Data word of an interface holding a map reads as a pointer
// to the map's box, and the word read from a map variable (`*(*unsafe.Pointer)(ptr)`, G1) carries the map itself.
//
// Element words. Go's key, elem and access words point INTO the map's storage. A managed map has no address for an
// entry, so each is a fresh box holding a COPY of the entry: reads through it are Go's, and a write through it does not
// reach the map (reflect2 and json-iterator only read them; Go documents a write through one as undefined anyway).

// linknameMap is the map Value a linkname pull's map word names. A nil word is a nil map of type t.
private static Value linknameMap(Type t, @unsafe.Pointer m, string fn) {
    System.Type? st = sysTypeOfReflectType(t);
    if (st is null || GoReflect.KindOf(st) != GoReflect.Map) {
        throw panic(fn + ": the type word names no map type (go2cs)");
    }
    if (m is null || m == nil) {
        return Zero(t);
    }
    if (m.RetainedSource is { } held && st.IsInstanceOfType(held)) {
        // AOT-CONSTRUCT: type-only -- the same construction as NewAt: the box over a map the word carries
        return makeTypedValue(GoReflect.NewPointerBox(st, held), typeof(ж<>).MakeGenericType(st), null, default, chanDirOfReflectType(t)).Elem();
    }
    return typedmemmoveTarget(t, m, "map", fn).Elem();
}

// linknameEntryWord is the word for one entry Value: a fresh box of the entry's type, holding a copy of it.
private static @unsafe.Pointer linknameEntryWord(Value entry) {
    Value box = New(entry.Type());
    box.Elem().Set(entry);
    return @unsafe.Pointer.FromBoxObject(box.live);
}

// The iterators a mapiterinit started, keyed by the puller's iterator box (Go keeps its real iterator inside the same
// struct, behind the two words; the puller's struct has no field this runtime could hold it in).
private sealed class linknameIterState {
    internal ж<MapIter> iter = default!;
    internal bool done;
}

private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, linknameIterState> s_linknameIters = new();

// GoLinknameMapiterinit is the body a //go:linkname pull of reflect.mapiterinit forwards to: reflect2's
// `func mapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)`. It starts a range over the map and writes the
// first entry's key and elem words into the iterator's first two words, or nil for both when the map is empty or nil
// (reflect2's HasNext reads `key != nil`). The forwarder passes the iterator box and a ref to each of its two words.
public static void GoLinknameMapiterinit(@unsafe.Pointer rtype, @unsafe.Pointer m, object it, ref @unsafe.Pointer key, ref @unsafe.Pointer elem) {
    if (it is null) {
        throw panic("reflect.mapiterinit: nil iterator");
    }
    Value mv = linknameMap(linknameType(rtype, "reflect.mapiterinit"), m, "reflect.mapiterinit");
    linknameIterState state = new() { iter = mv.MapRange() };
    s_linknameIters.AddOrUpdate(it, state);
    linknameIterStep(state, ref key, ref elem);
}

// GoLinknameMapiternext is the body a //go:linkname pull of reflect.mapiternext forwards to: reflect2's
// `func mapiternext(it *hiter)`. It advances the range mapiterinit started and writes the next entry's words, or nil
// for both past the end. An iterator mapiterinit never started is refused by name.
public static void GoLinknameMapiternext(object it, ref @unsafe.Pointer key, ref @unsafe.Pointer elem) {
    if (it is null || !s_linknameIters.TryGetValue(it, out linknameIterState? state)) {
        throw panic("reflect.mapiternext: the iterator was not started by reflect.mapiterinit (go2cs keeps the range beside the iterator)");
    }
    linknameIterStep(state, ref key, ref elem);
}

private static void linknameIterStep(linknameIterState state, ref @unsafe.Pointer key, ref @unsafe.Pointer elem) {
    ref MapIter iter = ref state.iter.Value;
    if (state.done || !iter.Next()) {
        state.done = true;
        key = nil;
        elem = nil;
        return;
    }
    key = linknameEntryWord(iter.Key());
    elem = linknameEntryWord(iter.Value());
}

// GoLinknameMakemap is the body a //go:linkname pull of reflect.makemap forwards to: reflect2's
// `func makemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)`. It makes the map (MakeMapWithSize) and answers
// its word, the one a load from a map variable answers (Pointer.OfWordValue), so a store of the word into a map
// variable and a read of it back are Go's.
public static @unsafe.Pointer GoLinknameMakemap(@unsafe.Pointer rtype, nint cap) {
    Value made = MakeMapWithSize(linknameType(rtype, "reflect.makemap"), cap);
    return @unsafe.Pointer.OfWordValue(made.live);
}

// GoLinknameMapassign is the body a //go:linkname pull of reflect.mapassign forwards to: reflect2's
// `func mapassign(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer, val unsafe.Pointer)`. It stores a copy
// of *val under a copy of *key (SetMapIndex), so a nil map panics as Go does.
public static void GoLinknameMapassign(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key, @unsafe.Pointer val) {
    Type t = linknameType(rtype, "reflect.mapassign");
    Value mv = linknameMap(t, m, "reflect.mapassign");
    Value k = typedmemmoveTarget(t.Key(), key, "key", "reflect.mapassign").Elem();
    Value v = typedmemmoveTarget(t.Elem(), val, "elem", "reflect.mapassign").Elem();
    mv.SetMapIndex(k, v);
}

// GoLinknameMapaccess is the body a //go:linkname pull of reflect.mapaccess forwards to: reflect2's
// `func mapaccess(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer) (val unsafe.Pointer)`. It answers the
// word of a copy of the element under *key, or nil when the key is absent ("reflect wants nil for a missing element",
// runtime.reflect_mapaccess), and nil for a nil map.
public static @unsafe.Pointer GoLinknameMapaccess(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key) {
    Type t = linknameType(rtype, "reflect.mapaccess");
    Value mv = linknameMap(t, m, "reflect.mapaccess");
    Value k = typedmemmoveTarget(t.Key(), key, "key", "reflect.mapaccess").Elem();
    Value found = mv.MapIndex(k);
    return found.IsValid() ? linknameEntryWord(found) : nil;
}

// GoLinknameUnsafeNew is the body a //go:linkname pull of reflect.unsafe_New forwards to: reflect2's
// `func unsafe_New(rtype unsafe.Pointer) unsafe.Pointer`. A pointer to a new zero value of the type (New).
public static @unsafe.Pointer GoLinknameUnsafeNew(@unsafe.Pointer rtype) {
    return @unsafe.Pointer.FromBoxObject(New(linknameType(rtype, "reflect.unsafe_New")).live);
}

// GoLinknameUnsafeNewArray is the body a //go:linkname pull of reflect.unsafe_NewArray forwards to: reflect2's
// `func unsafe_NewArray(rtype unsafe.Pointer, length int) unsafe.Pointer`, the backing of every slice UnsafeMakeSlice
// builds. A pointer to element 0 of length new zero values of the type, or to the zerobase for none, which is the
// pointer the Data word of a slice of them reads. A header store that carries it (golib's SliceHeaderBox) and arithmetic
// from it to a later element (golib's element storage) both reach this one backing.
public static @unsafe.Pointer GoLinknameUnsafeNewArray(@unsafe.Pointer rtype, nint length) {
    Type t = linknameType(rtype, "reflect.unsafe_NewArray");
    if (length < 0) {
        // Go's own text (runtime.newarray).
        throw global::go.golib.RuntimeErrorPanic.PlainError("runtime: allocation size out of range");
    }
    return @unsafe.Pointer.FromBoxObject(((IGoReflectSlice)MakeSlice(SliceOf(t), length, length).live!).ReflectElementZero());
}

// GoLinknameTypedslicecopy is the body a //go:linkname pull of reflect.typedslicecopy forwards to: reflect2's
// `func typedslicecopy(elemType unsafe.Pointer, dst, src sliceHeader) int`, which UnsafeGrow moves the elements to a
// grown backing with. The converter passes each header's Data and Len. The elements each Data names are the slice
// SliceAt builds over it, sharing its storage, and the copy is Copy's: the shorter length, and overlap safe.
public static nint GoLinknameTypedslicecopy(@unsafe.Pointer elemType, @unsafe.Pointer dst, nint dstLen, @unsafe.Pointer src, nint srcLen) {
    Type t = linknameType(elemType, "reflect.typedslicecopy");
    nint n = dstLen < srcLen ? dstLen : srcLen;
    return n <= 0 ? 0 : Copy(SliceAt(t, dst, n), SliceAt(t, src, n));
}

// GoLinknameTypelinks is the body a //go:linkname pull of reflect.typelinks forwards to: reflect2's
// `func typelinks2() (sections []unsafe.Pointer, offset [][]int32)`, the type table its TypeByName walks. It answers
// reflect's own typelinks, which has no linker table in a managed process and returns no sections, so reflect2's
// TypeByName finds nothing there. That empty answer is the contract the go2cs fork of reflect2 states for the pull
// (src/forks/github.com/modern-go/reflect2@v1.0.2/FORK.md, row 5), not a stub's: before this bridge the pull was a
// throwing stub, a NotImplementedException that recover cannot catch.
public static (slice<@unsafe.Pointer> sections, slice<slice<int32>> offset) GoLinknameTypelinks() {
    return typelinks();
}

// MakeSlice creates a new zero-initialized slice value for the specified slice type, length,
// and capacity — through the same ISupportMake construction `make()` emissions use, so a NAMED
// slice type yields the wrapper (Go's named result). The result is not addressable; its
// ELEMENTS are (through the shared backing).
public static Value MakeSlice(Type typ, nint len, nint cap) {
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null || GoReflect.KindOf(st) != GoReflect.Slice) {
        throw panic("reflect.MakeSlice of non-slice type");
    }
    if (len < 0) {
        throw panic("reflect.MakeSlice: negative len");
    }
    if (cap < 0) {
        throw panic("reflect.MakeSlice: negative cap");
    }
    if (len > cap) {
        throw panic("reflect.MakeSlice: len > cap");
    }
    // The converter hands `make([]T, n)` an element factory when T's zero must be built (an unnamed
    // array, or a struct holding one); ISupportMake's construction fills default(T), so the same
    // factory runs here over the whole capacity, from the descriptor's carried element dims. The
    // result carries the descriptor's dims as Zero's does, so an element reads `[4]bool`, not `[]bool`.
    object made = GoReflect.MakeContainer(st, len, cap);
    GoReflect.FillElementZeros(made, arrayDimsOfReflectType(typ.Elem()));
    GoReflect.RefuseUnsizedElements(made, 0, len);
    // The slice also RECORDS its element dims on the new backing, for a TypeOf with no element in hand -- what the
    // converter's `make([][4]int32, n)` emission does with GoReflect.WithElemDims (slice-array-addr-dims M3, 2026-12-07;
    // train 32 union: G4's fill above is kept, M3's own fill is dropped as its duplicate).
    nint[]? dims = arrayDimsOfReflectType(typ);
    if (dims is { Length: > 0 } && made is IGoReflectSlice recordable) {
        made = recordable.ReflectWithElemDims(dims);
    }
    // And the key dims of the map its element chain reaches, the record the converter's slice creations make.
    nint[]? keyDims = keyDimsOfReflectType(typ);
    if (keyDims is { Length: > 0 } && made is IGoReflectSlice keyRecordable) {
        made = keyRecordable.ReflectWithElemKeyDims(keyDims);
    }
    return exactlyLike(typ, makeTypedValue(made, st, dims, default, GoChanDir.Unstamped, keyDims));
}

// SliceAt returns a Value representing a slice whose underlying array starts at p and whose length
// and capacity are n -- Go's reflect analog of unsafe.Slice.
//
// The auto body called `unsafeslice` -- a //go:linkname runtime helper the converter mints as a
// THROWING PartialStub -- then built a RAW unsafeheader.Slice{Data,Len,Cap} and reinterpreted it as
// a slice Value, which the managed model cannot represent (a slice<T> is backed by managed storage,
// not a {ptr,len,cap} header). This hand-own does Go runtime.unsafeslice's VALIDATION -- len < 0, a
// nil pointer with positive length, and elemSize*len (plus the base pointer) overflowing the address
// space all panic -- then builds the ALIASING slice<T> over the pointer's storage through the same
// machinery Go's own unsafe.Slice rides: `unsafe.Pointer.To<T>(p)` recovers the box p carries (or a
// native box), and `@unsafe.Slice<T>` windows it (see sliceAtOverPointer). `SliceAt(t, nil, 0)` is
// the nil slice. TestSliceAt guards it with shouldPanic(""), which accepts any message, so the panics
// read as reflect.SliceAt.
public static Value SliceAt(Type typ, @unsafe.Pointer p, nint n) {
    System.Type? elem = sysTypeOfReflectType(typ);
    if (elem is null) {
        throw panic("reflect.SliceAt: invalid element type");
    }
    Type sliceOf = SliceOf(typ);
    System.Type sliceType = sysTypeOfReflectType(sliceOf)!;
    nint[]? sliceDims = arrayDimsOfReflectType(sliceOf);
    nuint elemSize = (nuint)GoReflect.GoSizeOf(elem, arrayDimsOfReflectType(typ)); // an array type's length is on the reflect.Type
    nuint addr = (nuint)(uintptr)p;
    if (n < 0) {
        throw panic("reflect.SliceAt: len out of range");
    }
    if (elemSize != 0) {
        nuint un = (nuint)n;
        nuint mem = unchecked(elemSize * un);
        bool overflow = un != 0 && mem / un != elemSize;
        // mem > -addr is Go's `mem > -uintptr(ptr)`: base pointer plus mem wraps past the top of the
        // address space. For addr 0 it reduces to mem > 0, i.e. the nil-pointer-with-length panic.
        if (overflow || mem > unchecked((nuint)0 - addr)) {
            throw panic(addr == 0
                ? "reflect.SliceAt: ptr is nil and len is not zero"
                : "reflect.SliceAt: len out of range");
        }
    }
    else if (addr == 0 && n > 0) {
        throw panic("reflect.SliceAt: ptr is nil and len is not zero");
    }
    if (addr == 0 && n == 0) {
        // Go builds a {nil,0,0} header here; the managed twin is the type's own nil slice.
        return makeTypedValue(GoReflect.ZeroValueOf(sliceType, null), sliceType, sliceDims, default);
    }
    return makeTypedValue(sliceAtOverPointer(sliceType, p, n), sliceType, sliceDims, default);
}

// Builds `unsafe.Slice((*T)(p), n)` for the element type T of sliceType, a type known only at run time. The slice type
// answers through its own face, golib's IGoReflectSliceAt, which every slice type the program has carries (as MakeSlice's
// IGoReflectMake), and it hands its T to SliceAtBuilder's generic method. Nothing generic is made at run time, so a
// Native AOT image has the code; the MakeGenericMethod this replaced exited 2 there for every element type.
// `(*T)(p)` is unsafe.Pointer.To<T>, Go's conversion of the pointer VALUE: it keeps the storage p names. The cast
// through uintptr it replaces lost that storage for a pointer element type, whose array cannot be pinned, so the number
// read as foreign memory and unsafe.Slice refused it by name ("native pointer array"), under the JIT too.
private static object sliceAtOverPointer(System.Type sliceType, @unsafe.Pointer p, nint n) {
    go.golib.IGoReflectSliceAt face = (go.golib.IGoReflectSliceAt)GoReflect.ZeroValueOf(sliceType, null)!;
    return face.ReflectSliceAt(new SliceAtBuilder(p), n);
}

private sealed class SliceAtBuilder : go.golib.IGoSliceAtBuilder {
    private readonly @unsafe.Pointer m_pointer;

    public SliceAtBuilder(@unsafe.Pointer pointer) {
        m_pointer = pointer;
    }

    public object SliceAt<T>(nint length) {
        return @unsafe.Slice<T>(@unsafe.Pointer.To<T>(m_pointer), (uintptr)length);
    }
}

// pointerAt builds Go's `(*T)(p)` for a T known only at run time, a ж<T>: unsafe.Pointer.To<T>, reached through the face
// every slice type carries, as sliceAtOverPointer reaches unsafe.Slice.
private static object pointerAt(Type t, @unsafe.Pointer p) {
    go.golib.IGoReflectSliceAt face = (go.golib.IGoReflectSliceAt)GoReflect.ZeroValueOf(sysTypeOfReflectType(SliceOf(t))!, null)!;
    return face.ReflectSliceAt(new PointerAtBuilder(p), 1);
}

// steppedPointerAt is pointerAt for a pointer computed from another, null for any other pointer. NewAt resolves the
// numbers golib registered, so it misses one computed from them: element i of a slice, reflect2's UnsafeGetIndex
// (Data + i*size). Such a pointer still carries what it was computed from (unsafe.Pointer.Moved): a byte view at the
// address where the element holds no reference, or the slice's own element beside an order token where it does. Go's
// (*T)(p) reaches the element from either, or refuses by name. A pointer still at its source's own token was not moved.
private static object? steppedPointerAt(Type t, @unsafe.Pointer p, nint[]? dims, System.Type pointer) {
    return p is { RetainedSource: { } carried } &&
           (carried is ж<byte> { IsNative: true } ||
            (nuint)(uintptr)p is var number && ManagedPointerTokens.IsTaggedToken(number) && (carried as INilPointer)?.PointerOrderToken != number)
        ? arrayPointerAt(t, p, dims, pointer, stepped: true) ?? pointerAt(t, p)
        : null;
}

// arrayOnElementAt is Go's `(*[N]E)(p)` where p points to an element of a slice or an array of E: NewAt(TypeOf([2]E{}),
// ValueOf(s).UnsafePointer()) reads and writes s[0] and s[1]. A pointer made from a number, `unsafe.Pointer(v.Pointer())`,
// names the element too. Null for every other type or pointer.
private static object? arrayOnElementAt(Type t, @unsafe.Pointer? p, nint[]? dims, System.Type pointer) {
    return p?.RetainedSource is null ? null : arrayPointerAt(t, p, dims, pointer, stepped: false);
}

// arrayPointerAt is Go's `(*[N]E)(p)` for an array type known only at run time, N and the lengths of the arrays inside in dims.
// Null for another type, for an array type whose length is not known, and, but for a pointer stepped from another, where p
// names no element.
private static object? arrayPointerAt(Type t, @unsafe.Pointer p, nint[]? dims, System.Type pointer, bool stepped) {
    if (dims is not { Length: > 0 } || t.Kind() != Array) {
        return null;
    }
    object array = arrayElementFace(t).ReflectSliceAt(new ArrayPointerBuilder(p, dims, stepped), 1);
    // A defined array type, `type pair [2]E`, is the same array under its name.
    return array != (object)p && GoReflect.TryConvertPointer(array, pointer, out object? named) ? named : null;
}

// arrayOfLength is the pointer NewAt found, over t's own lengths: a pointer to a [4]int read as a *[2]int has two elements, and
// a store of a [2]int through it leaves the other two alone.
private static object arrayOfLength(Type t, object box, nint[]? dims) {
    return dims is { Length: > 0 } && t.Kind() == Array ? arrayElementFace(t).ReflectSliceAt(new ArrayPointerBuilder(box, dims), 1) : box;
}

private static go.golib.IGoReflectSliceAt arrayElementFace(Type t) {
    return (go.golib.IGoReflectSliceAt)GoReflect.ZeroValueOf(sysTypeOfReflectType(SliceOf(t.Elem()))!, null)!;
}

// The array pointer over an unsafe.Pointer, or over a pointer already found. The pointer it was given where there is none.
private sealed class ArrayPointerBuilder(object pointer, nint[] dims, bool stepped = false) : go.golib.IGoSliceAtBuilder {
    public object SliceAt<T>(nint length) {
        long[] lengths = System.Array.ConvertAll(dims, dim => (long)dim);
        return pointer is @unsafe.Pointer p
            ? (object?)@unsafe.Pointer.ReflectArrayOnElement<T>(p, stepped, lengths) ?? p
            : @unsafe.Pointer.ReflectArrayOfLength<T>(pointer, lengths);
    }
}

private sealed class PointerAtBuilder : go.golib.IGoSliceAtBuilder {
    private readonly @unsafe.Pointer m_pointer;

    public PointerAtBuilder(@unsafe.Pointer pointer) {
        m_pointer = pointer;
    }

    public object SliceAt<T>(nint length) {
        return @unsafe.Pointer.To<T>(m_pointer);
    }
}

// MakeMap creates a new empty map value of the specified map type.
public static Value MakeMap(Type typ) {
    return MakeMapWithSize(typ, 0);
}

} partial class reflectᴛValue {

// MakeMapWithSize creates a new empty map value of the specified map type with a size hint.
// Close closes the channel v. It panics if v's Kind is not Chan or v is receive-only.
//
// Two defects in the auto body, and the first is a fifth member of a family already retired once.
// It reads the direction by REINTERPRETING the descriptor onto the linker's chanType record and
// taking `.Dir` out of the memory after the value slot — the read abi.ChanDir was hand-owned to
// replace, and whose own comment calls it "the worst kind of wrong: NON-DETERMINISTIC". A
// synthesized descriptor has no trailing chanType record at all, so this site answered
// receive-only for bidirectional channels and TestChan/TestSelect both died on an ordinary
// cv.Close(). The direction is CARGO on the descriptor and abi.ChanDir is its reader. (Three more
// of these live inside Select; the rselect runtime stub blocks that one for now.)
//
// Second: chanclose is a runtime stub that closes a runtime hchan. A golib channel closes itself.
public static void Close(this Value v) {
    v.mustBe(Chan);
    v.mustBeExported();
    if ((ChanDir)(((ChanDir)(nint)v.typ().ChanDir()) & SendDir) == 0) {
        throw panic("reflect: close of receive-only channel");
    }
    if (v.live is IChannel ch) {
        ch.Close();
        return;
    }
    // Go's own text for the nil case, which its runtime raises one frame down.
    throw global::go.golib.RuntimeErrorPanic.PlainError("close of nil channel");
}

} partial class reflect_package {

// MakeChan creates a new channel with the specified type and buffer size — MakeMapWithSize's
// sibling, and the same shape of fix: the auto body calls the `makechan` runtime stub, which
// allocates a runtime hchan and has no managed form. A golib channel<T> is an ordinary container
// with a make, so it is made the way a map is.
public static Value MakeChan(Type typ, nint buffer) {
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null || GoReflect.KindOf(st) != GoReflect.Chan) {
        throw panic("reflect.MakeChan of non-chan type");
    }
    // Go's two gates, with its own text: a directional type cannot be made, and a buffer cannot be
    // negative.
    if (typ.ChanDir() != BothDir) {
        throw panic("reflect.MakeChan: unidirectional channel type");
    }
    if (buffer < 0) {
        throw panic("reflect.MakeChan: negative buffer size");
    }
    // A MADE channel is bidirectional whatever the descriptor it came from carried.
    // It carries its element's array dims, which the zero a closed channel yields is built from, and the key dims of
    // the map its element chain reaches, as a converted `make` does in its cargo.
    object made = GoReflect.MakeContainer(st, buffer);
    nint[]? elemDims = arrayDimsOfReflectType(typ);
    nint[]? keyDims = keyDimsOfReflectType(typ);
    if (elemDims is { Length: > 0 } || keyDims is { Length: > 0 }) {
        made = GoReflect.WithChanCargo(made, ChanCargo.Of(null, elemDims, keyDims));
    }
    return makeTypedValue(made, st, elemDims, default, GoChanDir.Both, keyDims);
}

public static Value MakeMapWithSize(Type typ, nint n) {
    System.Type? st = sysTypeOfReflectType(typ);
    if (st is null || GoReflect.KindOf(st) != GoReflect.Map) {
        throw panic("reflect.MakeMapWithSize of non-map type");
    }
    // The made map records its key and element dims as the converter's map creations do, so the value names its type's
    // descriptor.
    object made = GoReflect.MakeContainer(st, n);
    nint[]? keyDims = keyDimsOfReflectType(typ);
    nint[]? elemDims = arrayDimsOfReflectType(typ);
    GoReflect.RecordMapKeyDims(made, keyDims);
    GoReflect.RecordMapElemDims(made, elemDims);
    return exactlyLike(typ, makeTypedValue(made, st, elemDims, default, GoChanDir.Unstamped, keyDims));
}

} partial class reflectᴛValue {

// SetMapIndex sets the element associated with key in the map v (v must be a Map; the key and
// elem marshal under Go assignability into the map's STATIC key/element types, through the
// golib IDictionary surface both raw maps and named wrappers implement).
public static void SetMapIndex(this Value v, Value key, Value elem) {
    v.flag.mustBe(Map);
    v.flag.mustBeExported();
    key.flag.mustBeExported();
    System.Type st = v.typ_.Value.sysType!;
    object? liveMap = v.live;
    System.Type keyType = GoReflect.DescribedKeyType(st)!;
    System.Type elemType = GoReflect.DescribedElementType(st)!;
    bool nilMap = liveMap is null || (liveMap is IMap m && m.IsNil);

    // Go checks the KEY's assignability FIRST — `key.assignTo(...)` runs ahead of both the
    // delete/assign split and the nil-map panic — so a wrong-typed key on a nil map answers "not
    // assignable", never "assignment to entry in nil map". The sibling of MapIndex's gate, and the
    // same census-derived predicate: two different Go-named types (TestMap's second shouldPanic
    // row). A VALID key type is untouched, so a legal delete on a nil map stays legal (TestNilMap).
    // NOT retired, unlike MapIndex's copy: this gate is load-bearing for ORDER, not only for the
    // rule. Go checks the key BEFORE it touches the map, and the assign path's own key check sits
    // AFTER the nil-map panic below -- so without this, a wrong-typed key on a NIL map would report
    // "assignment to entry in nil map" where Go reports the assignability failure. The arm answers
    // the question; it cannot express when the caller must ask it. Same trap MapIndex documents.
    //
    // The key's type is read off its datum when it has one, and off the Value's own type when it
    // does not: a NIL interface key (`reflect.Zero(keyType)`, yaml.v3's gocheck) and a typed-nil
    // pointer key both carry a null datum, and GoDynamicTypeOf(null) dereferenced it.
    System.Type? keyDynamicType = key.live is not null ? GoReflect.GoDynamicTypeOf(key.live) : key.typ_ == nil ? null : key.typ_.Value.sysType;
    if (refusesInterfaceSource(key, keyType, v.typ_) || (keyDynamicType is not null && isBothNamedMismatch(keyDynamicType, keyType))) {
        throw panic("reflect.Value.SetMapIndex: value of type " + sourceTypeName(key) +
                    " is not assignable to type " + GoReflect.GoTypeName(keyType));
    }

    // The key is stored as storedDatum stores an element: into an INTERFACE key slot it takes the
    // interface packing, so a typed-nil *T key keeps (type=*T, value=nil) as Go does, where the raw
    // datum landed as the nil interface key.
    Kind keyKind = v.Type().Key().Kind();

    // Go puts TWO operations behind this one signature: a ZERO elem Value DELETES the key, anything
    // else assigns it. reflect has no Value.DeleteMapIndex, so this is the only way it can delete.
    //
    // The distinction is also what decides the NIL-MAP answer, which is why the check cannot be one
    // guard at the top. Go raises "assignment to entry in nil map" from mapassign; mapdelete is a
    // no-op on a nil map and never panics — `delete(m, k)` on a nil map is ordinary, legal Go.
    // Guarding both arms together made the DELETE inherit the ASSIGN path's panic (reflect's own
    // TestNilMap), while the assignment beside it was already right, down to Go's exact text.
    if (elem.flag == 0) {
        if (!GoReflect.TryMarshalAssignable(storedDatum(key, keyKind, keyType), keyType, out object? dk, GoReflect.GoTypeRelation.Assignable)) {
            throw panic("reflect.Value.SetMapIndex: value of type " + sourceTypeName(key) +
                        " is not assignable to type " + GoReflect.GoTypeName(keyType));
        }
        // A delete on a nil map is a no-op, after the key is hashed: Go's mapdelete runs
        // mapKeyError on a nil map, so an unhashable interface key panics even here.
        if (nilMap) {
            GoReflect.CheckMapKeyHashable(dk);
            return;
        }
        GoReflect.DeleteMapEntry(liveMap!, keyType, elemType, dk);
        return;
    }
    elem.flag.mustBeExported();
    if (nilMap) {
        throw global::go.golib.RuntimeErrorPanic.PlainError("assignment to entry in nil map");
    }
    if (!GoReflect.TryMarshalAssignable(storedDatum(key, keyKind, keyType), keyType, out object? k, GoReflect.GoTypeRelation.Assignable)) {
        throw panic("reflect.Value.SetMapIndex: value of type " + sourceTypeName(key) +
                    " is not assignable to type " + GoReflect.GoTypeName(keyType));
    }
    object? stored = storedDatum(elem, v.Type().Elem().Kind(), elemType);
    if (refusesInterfaceSource(elem, elemType, v.typ_) ||
        !GoReflect.TryMarshalAssignable(stored, elemType, out object? e, GoReflect.GoTypeRelation.Assignable, openChanDir(stored, elemType, GoChanDir.Unstamped))) {
        throw panic("reflect.Value.SetMapIndex: value of type " + sourceTypeName(elem) +
                    " is not assignable to type " + GoReflect.GoTypeName(elemType));
    }
    GoReflect.SetMapEntry(liveMap, keyType, elemType, k, e);
}

} partial class reflect_package {

// ==== the Set{Bool,Int,Uint,Float,Complex,String,Zero} family — one kinded-store rule ====
// Go semantics verified against Go 1.23 reflect: integer stores TRUNCATE to the slot's width
// (no overflow panic), floats/complex narrow; a NAMED slot constructs its wrapper from the
// coerced underlying (GoReflect.TryConvertTo — the single convertibility relation). The store
// writes through the aliased box's slot ref; a structurally nil box panics Go-style (Q1a).

//
// WHY op IS A SPAN (mustBeKind's reason, above): every setter passes a "…"u8 literal, and as a @string
// each SUCCESSFUL call copied it into a counted @string and converted that to a System.String for
// mustBeAssignable -- 2 counted objects per call where Go's setter allocates nothing. That was 1,000 of
// reflect TestMapAlloc block 2's 1,002 per run (500 SetInt calls). The name is materialized only on
// the panic paths below.
internal static void setKinded(Value v, object wide, ReadOnlySpan<byte> op) {
    if ((flag)(v.flag & flagRO) != 0 || (flag)(v.flag & flagAddr) == 0) {
        @string name = op;
        v.flag.mustBeAssignableSlow(name);
    }
    System.Type? slotType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    if (slotType is null || v.addrBox is null) {
        @string name = op;
        throw panic("reflect: " + name + " using unaddressable value");
    }
    if (!GoReflect.TryConvertTo(wide, slotType, out object? converted)) {
        @string name = op;
        throw panic("reflect: call of reflect.Value." + name + " on " + v.kind().String() + " Value");
    }
    GoReflect.WritePointerSlot(v.addrBox, converted);
}

} partial class reflectᴛValue {

public static void SetBool(this Value v, bool x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetBool"u8, reflect_package.Bool);
    setKinded(v, x, "SetBool"u8);
}

public static void SetInt(this Value v, int64 x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetInt"u8, reflect_package.Int, Int8, Int16, Int32, Int64);
    setKinded(v, x, "SetInt"u8);
}

public static void SetUint(this Value v, uint64 x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetUint"u8, reflect_package.Uint, Uint8, Uint16, Uint32, Uint64, Uintptr);
    setKinded(v, x, "SetUint"u8);
}

public static void SetFloat(this Value v, float64 x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetFloat"u8, Float32, Float64);
    setKinded(v, x, "SetFloat"u8);
}

public static void SetComplex(this Value v, complex128 x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetComplex"u8, Complex64, Complex128);
    setKinded(v, x, "SetComplex"u8);
}

public static void SetString(this Value v, @string x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetString"u8, reflect_package.String);
    setKinded(v, x, "SetString"u8);
}

// SetPointer sets the unsafe.Pointer value v to x. Go's body stores the word through v.ptr, which names no storage here:
// the slot is v's box, and a defined type's slot takes its wrapper over x.
public static void SetPointer(this Value v, @unsafe.Pointer x) {
    v.mustBeAssignable(); v.mustBeKind("reflect.Value.SetPointer"u8, reflect_package.UnsafePointer);
    if (GoReflect.IsNilGoValue(x)) {
        v.SetZero();
        return;
    }
    setKinded(v, x, "SetPointer"u8);
}

// SetZero sets v to be the zero value of v's type — the same zero rule Zero/New use.
public static void SetZero(this Value v) {
    v.flag.mustBeAssignable();
    System.Type? slotType = v.typ_ == nil ? null : v.typ_.Value.sysType;
    if (slotType is null || v.addrBox is null) {
        throw panic("reflect: SetZero using unaddressable value");
    }
    GoReflect.WritePointerSlot(v.addrBox, GoReflect.ZeroValueOf(slotType, arrayDimsOfDescriptor(v.typ_)));
}

// ==== Value.Call — delegate DynamicInvoke over the converted func value ====

// Call calls the function v with the input arguments in, marshalled under the SAME
// assignability rule emitted asserts use, and returns the outputs as Values typed by the
// func's STATIC out types (a nil result is a VALID nil Value of the out type). A converted Go
// multi-return is a ValueTuple, destructured positionally. A panic inside the callee is
// unwrapped from TargetInvocationException and rethrown untouched.
//
// A VARIADIC func takes the other path. Go's contract is that Call itself builds the tail slice
// from the trailing arguments (CallSlice is the form that takes it pre-built), so the arity rule
// changes shape — the last In() is the tail SLICE, every argument from that position on is
// assignable to its ELEMENT, and there is no upper bound. The invocation changes too: the tail
// lowers to `params Span<T>`, which no reflective invoke can carry, so it goes through
// GoReflect.InvokeVariadic's typed dispatch (see that method for why). Everything else — the
// marshalling rule, the zero-Value guard, the result unpacking — is shared with the fixed path.
//
// Go has two frames for a call through reflect, Value.Call and the Value.call that CallSlice shares, and a function that counts
// frames finds its caller past both. NoInlining keeps .NET from merging either or making a tail call of it.
[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
public static slice<Value> Call(this Value v, slice<Value> @in) {
    v.flag.mustBe(Func);
    v.flag.mustBeExported();
    return v.call(@in);
}

[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
internal static slice<Value> call(this Value v, slice<Value> @in) {
    object? fn = v.live;
    if (fn is null or NilFuncValue) {
        throw panic("reflect.Value.Call: call of nil function");
    }
    var del = (Delegate)fn;
    if (!GoReflect.TryFuncShape(funcTypeOf(v, del), out System.Type[]? ins, out System.Type[]? outs, out bool isVariadic)) {
        throw panic("reflect.Value.Call: not a func value");
    }
    GoChanDir[]? dirs = callChanDirs(v, del, ins);
    if (isVariadic) {
        return callVariadic(del, @in, ins, outs, dirs, v.typ_.Value.funcOutChanDirs);
    }
    if (len(@in) < ins.Length) {
        throw panic("reflect: Call with too few input arguments");
    }
    if (len(@in) > ins.Length) {
        throw panic("reflect: Call with too many input arguments");
    }
    object?[] args = new object?[ins.Length];
    for (nint i = 0; i < ins.Length; i++) {
        args[i] = marshalCallArg(@in[i], ins[i], abi.funcChanDirAt(dirs, (int)i));
    }
    object? result;
    try {
        result = del.DynamicInvoke(args);
    } catch (TargetInvocationException tie) when (tie.InnerException is not null) {
        System.Runtime.ExceptionServices.ExceptionDispatchInfo.Capture(tie.InnerException).Throw();
        throw;
    }
    return callResults(result, outs, v.typ_.Value.funcOutChanDirs);
}

} partial class reflect_package {

// The variadic arm of Call. `ins` counts the tail as ONE parameter (TryFuncShape reports it as
// Go does, `[]T` rather than the emitted Span<T>), so `ins.Length - 1` fixed arguments are
// marshalled positionally and everything after them packs into a fresh T[] the typed dispatch
// hands over as the Span. A panic inside the callee needs no unwrapping here: the trampoline
// calls the delegate directly, so nothing wraps it in a TargetInvocationException.
[System.Diagnostics.StackTraceHidden]
internal static slice<Value> callVariadic(Delegate del, slice<Value> @in, System.Type[] ins, System.Type[] outs, GoChanDir[]? dirs, GoChanDir[]? outDirs) {
    nint fixedCount = ins.Length - 1;
    if (len(@in) < fixedCount) {
        throw panic("reflect: Call with too few input arguments");
    }
    object?[] args = new object?[fixedCount];
    for (nint i = 0; i < fixedCount; i++) {
        args[i] = marshalCallArg(@in[i], ins[i], abi.funcChanDirAt(dirs, (int)i));
    }
    // ins[^1] is the Go tail type `[]T`; its element is what each trailing argument marshals to.
    System.Type tailElem = ins[^1].GetGenericArguments()[0];
    // `Array` alone is reflect.Array (a Kind constant is in scope here), so this one is qualified.
    // AOT-CONSTRUCT: closed-set -- tailElem is the T of the callee's own emitted `params variadic<T>` signature, which roots variadic<T> and slice<T>; i9 measured H's repro 6/6 PASS under win-x64 Native AOT on 85f14bbaf4 (COORD ruling 2026-12-09). Unmeasured residual: a func type built at run time (reflect.FuncOf over a StructOf element, through MakeFunc)
    System.Array tail = System.Array.CreateInstance(GoReflect.StoredTypeOf(tailElem), (int)(len(@in) - fixedCount));
    for (nint i = fixedCount; i < len(@in); i++) {
        tail.SetValue(marshalCallArg(@in[i], tailElem, tail: true), (int)(i - fixedCount));
    }
    return callResults(GoReflect.InvokeVariadic(del, args, tail), outs, outDirs);
}

// One argument, marshalled under the assignability rule emitted asserts use.
//
// Into INTERFACE space the argument packs exactly the way Value.Interface() packs it, because Go's
// assignment to an interface-typed parameter BUILDS an eface and an eface keeps the type half of a
// nil pointer. Reading arg.live straight out handed a bare C# null across that boundary and erased
// it — the very loss packInterfaceValue exists to prevent one call away, reached through a third
// path that had not joined the one-nil-encoding rule. Downstream the erasure is total: the callee's
// `reflect.ValueOf(arg)` answers the INVALID zero Value, so text/template's printableValue reported
// "<no value>" for a nil *int where Go prints "<nil>" (exec_test's "html typed nil" row), and any
// callee asserting the parameter to an interface takes the failure arm.
//
// A CONCRETE parameter type is untouched: no eface is built there, so the box/null the slot already
// holds is what Go assigns.
internal static object? marshalCallArg(Value arg, System.Type want, GoChanDir wantDir = GoChanDir.Unstamped, string op = "Call", bool tail = false) {
    if (arg.flag == 0) {
        throw panic("reflect: " + op + " using zero Value argument");
    }
    if (!marshalIntoSlot(arg, want, out object? marshalled, wantDir)) {
        string given = sourceTypeName(arg);
        string wanted = GoReflect.GoTypeName(want, null, wantDir);
        throw panic(tail ? "reflect: cannot use " + given + " as type " + wanted + " in " + op : "reflect: " + op + " using " + given + " as type " + wanted);
    }
    return marshalled;
}

// The rule above with the message left to the caller — shared with Value.send, the OTHER boundary
// that assigns a Value into a typed slot. Both would otherwise reach Go's assignTo, whose managed
// form returns a Value carrying only the never-populated raw `ptr` slot: the boxed companion the
// bridge actually reads is dropped, so the receiving side gets null. Keeping the two on one
// renderer is what makes a channel send and a call argument box a typed nil the same way.
//
// wantDir is the direction of a channel slot, Both for one that is known to be two-way, and Unstamped where it is not
// known (openChanDir).
internal static bool marshalIntoSlot(Value arg, System.Type want, out object? marshalled, GoChanDir wantDir = GoChanDir.Unstamped) {
    // The element of a []<-chan int names its direction in its type (GoReflect.ChanDirections.cs).
    if (GoReflect.ChanCarrierDirection(want) is var carried && carried != GoChanDir.Unstamped) {
        (want, wantDir) = (GoReflect.StoredTypeOf(want), carried);
    }
    if (refusesInterfaceSource(arg, want, null)) {
        marshalled = null;
        return false;
    }
    object? source = want.IsInterface || want == typeof(object) ? packInterfaceValue(arg) : transferDatum(arg, want, wantDir);
    return GoReflect.TryMarshalAssignable(source, want, out marshalled, GoReflect.GoTypeRelation.Assignable, openChanDir(source, want, wantDir));
}

// The type of a field's Value, []main.Any too where the converter recorded it.
internal static System.Type valueFieldType(GoReflect.GoFieldInfo f) => f.DescriptorSelf ?? f.GoType;

// The func type that a call of v goes by: the delegate's own, or v's where that one names a defined interface type,
// func(main.Any), which the delegate has as object.
internal static System.Type funcTypeOf(Value v, Delegate del) =>
    v.typ_ != nil && GoReflect.IsBuiltOverCarrier(v.typ_.Value.sysType) ? v.typ_.Value.sysType : del.GetType();

// The direction a channel slot is asked for. `channel<T>` is one managed type for `chan T`, `<-chan T` and `chan<- T`, and
// the element of a slice, map or channel type and the parameter of a func literal do not say which they are. Go assigns a
// one-way channel to a slot of its own direction, so a slot whose direction is not known takes it: a right program runs,
// and one that Go stops is not stopped. A defined channel type names its direction, or is two-way.
//
// The variables reflect.New made for a channel type without a direction.
internal static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, object> s_openChanSlots = [];

internal static GoChanDir openChanDir(object? source, System.Type want, GoChanDir wantDir) =>
    wantDir == GoChanDir.Unstamped && source is IChannel channel && typeof(IChannel).IsAssignableFrom(want) && !GoReflect.HasGoName(want)
        ? channel.Direction
        : wantDir;

// The channel direction of each parameter of the func v, called through del (openChanDir): that of the func or method it
// is, or its type's where del is made for the type (MakeFunc).
internal static GoChanDir[]? callChanDirs(Value v, Delegate del, System.Type[] ins) {
    if (!System.Array.Exists(ins, static type => typeof(IChannel).IsAssignableFrom(type))) {
        return null;
    }
    return GoReflect.CalleeChanDirs(del) ?? v.typ_.Value.funcInChanDirs;
}

// The delegate's raw result as Values typed by the func's STATIC out types — a Go multi-return
// arrives as a ValueTuple and destructures positionally.
internal static slice<Value> callResults(object? result, System.Type[] outs, GoChanDir[]? dirs) {
    var ret = new slice<Value>(outs.Length);
    if (outs.Length == 1) {
        ret[0] = withoutChanDir(makeTypedValue(result, outs[0], null, default, abi.funcChanDirAt(dirs, 0)));
    } else if (outs.Length > 1) {
        var tuple = (System.Runtime.CompilerServices.ITuple)result!;
        for (nint i = 0; i < outs.Length; i++) {
            ret[i] = withoutChanDir(makeTypedValue(tuple[(int)i], outs[i], null, default, abi.funcChanDirAt(dirs, (int)i)));
        }
    }
    return ret;
}

} partial class reflectᴛValue {

// ==== Value.Method — a method value is the receiver BOUND into an ordinary func value ====

// Method returns a func value for v's i'th method, with v already bound as the receiver, so a
// Call on it takes only the method's own arguments — Go's method-value contract. Go carries that
// as v's own Value plus a flagMethod bit and the index packed into the flag, then rebuilds the
// signature (typeSlow) and re-resolves the receiver (methodReceiver) on every use, all reads of
// the uncommon() table a synthesized descriptor never populates. Binding the receiver into a
// managed delegate HERE makes the result an ordinary Kind-Func Value, so Type(), NumIn/In/NumOut/
// Out and Call are the existing bridge surface rather than new machinery — and the receiver is
// already gone from the signature, which is exactly what Go's method value reports. Read-only
// bits are inherited (Go's flagRO stickiness), so Call still refuses a method value obtained
// through an unexported field.
public static Value Method(this Value v, nint i) {
    if (v.typ_ == nil) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Method"u8, Invalid)));
    }
    System.Type? st = v.typ_.Value.sysType;
    if (i < 0 || i >= GoReflect.GoMethodCount(st)) {
        throw panic("reflect: Method index out of range");
    }
    object? recv = v.live;
    if (v.kind() == reflect_package.Interface && recv is null) {
        throw panic("reflect: Method on nil interface value");
    }
    var bound = GoReflect.GoMethodValue(st, (int)i, recv);
    return makeTypedValue(bound, bound.GetType(), null, v.flag.ro());
}

// CallSlice is unimplemented on the bridge, and its named next consumer is RETIRED as measured
// wrong: text/template's safeCall reaches Go through `fun.Call(args)` and never CallSlice
// (funcs.go:375), so implementing Call's variadic arm cleared it with nothing left here to serve.
// A GOROOT-wide census finds no other caller either. The machinery it would need now exists
// (GoReflect.InvokeVariadic) — the tail Value would be unpacked into the array instead of built
// from the trailing arguments — so this stays a stub for want of a consumer, not for want of a way.
// CallSlice calls the variadic function v with the input arguments in, assigning the slice
// in[len(in)-1] to v's final variadic argument. It is Call with ONE difference — the final argument
// IS the tail rather than the first of the spread — so it is Call's machinery with that one
// substitution, not a second implementation.
//
// It stood as a NotImplementedException marked "no demonstrated consumer". There are two now
// (TestVariadic, TestVariadicMethodValue), which is the whole trigger for writing it: the marker was
// a statement about the corpus, not about the operation's difficulty.
[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
public static slice<Value> CallSlice(this Value v, slice<Value> @in) {
    // The kind check precedes everything deliberately: a WRONG-KIND call has a defined Go answer
    // (a recoverable ValueError) and reflect's own TestValuePanic asserts it.
    v.mustBeKind("reflect.Value.CallSlice"u8, Func);
    v.flag.mustBeExported();
    return v.call(@in, slice: true);
}

// Value.call as CallSlice calls it, the second of its frames.
[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
internal static slice<Value> call(this Value v, slice<Value> @in, bool slice) {
    object? fn = v.live;
    if (fn is null or NilFuncValue) {
        throw panic("reflect.Value.CallSlice: call of nil function");
    }
    var del = (Delegate)fn;
    if (!GoReflect.TryFuncShape(funcTypeOf(v, del), out System.Type[]? ins, out System.Type[]? outs, out bool isVariadic)) {
        throw panic("reflect.Value.CallSlice: not a func value");
    }
    // Go's three gates for the CallSlice form, with its own text. Unlike Call, the argument count
    // is EXACT: the tail arrives as one slice rather than as a spread.
    if (!isVariadic) {
        throw panic("reflect: CallSlice of non-variadic function");
    }
    if (len(@in) < ins.Length) {
        throw panic("reflect: CallSlice with too few input arguments");
    }
    if (len(@in) > ins.Length) {
        throw panic("reflect: CallSlice with too many input arguments");
    }
    nint fixedCount = ins.Length - 1;
    object?[] args = new object?[fixedCount];
    GoChanDir[]? dirs = callChanDirs(v, del, ins);
    for (nint i = 0; i < fixedCount; i++) {
        args[i] = marshalCallArg(@in[i], ins[i], abi.funcChanDirAt(dirs, (int)i), "CallSlice");
    }
    // The final argument is checked against the func's own []T parameter — which is exactly what
    // marshalCallArg does, so Go's assignability rule AND its "CallSlice using X as type []T" panic
    // text come for free rather than being restated here.
    // The marshalled slice itself is the tail: Go's CallSlice hands the callee the caller's slice, so
    // element writes in the callee are visible through it (golib InvokeVariadicSlice keeps the header).
    object? tail = marshalCallArg(@in[fixedCount], ins[^1], op: "CallSlice");
    return callResults(GoReflect.InvokeVariadicSlice(del, args, tail), outs, v.typ_.Value.funcOutChanDirs);
}

} partial class reflect_package {

// sysTypeOfReflectType recovers the managed System.Type a canonical reflect.Type wrapper
// describes (the rtype's abi.Type carries it — synthType stamped it).
internal static System.Type? sysTypeOfReflectType(Type typ) {
    var (rt, ok) = typ._<ж<rtype>>(ᐧ);
    return ok && rt != nil ? rt.Value.t.sysType : null;
}

// arrayDimsOfReflectType recovers the descriptor's carried array dims (non-identity cargo).
internal static nint[]? arrayDimsOfReflectType(Type typ) {
    var (rt, ok) = typ._<ж<rtype>>(ᐧ);
    return ok && rt != nil ? rt.Value.t.arrayDims : null;
}

// chanDirChainOfReflectType recovers the whole carried chain, which is what a CONSTRUCTOR needs:
// ChanOf prepends its own direction to the element's chain, so ChanOf(BothDir, <-chan T) describes
// `chan (<-chan T)` rather than collapsing to `chan chan T`.
// elementSysTypeOf is the managed type that a slice, an array, a map, a func or a struct over typ is built with: it has to say the
// direction of a channel, which typ's descriptor has beside its managed type (GoReflect.StateChanDirections).
internal static System.Type? elementSysTypeOf(Type typ) {
    if (sysTypeOfReflectType(typ) is not { } st || typ.common() is not { } t || t == nil) {
        return sysTypeOfReflectType(typ);
    }
    return GoReflect.StateChanDirections(st, t.Value.chanDirChain, t.Value.funcInChanDirs, t.Value.funcOutChanDirs);
}

internal static GoChanDir[]? chanDirChainOfReflectType(Type typ) {
    var (rt, ok) = typ._<ж<rtype>>(ᐧ);
    return ok && rt != nil ? rt.Value.t.chanDirChain : null;
}

// chanDirOfReflectType recovers the descriptor's carried channel direction (non-identity cargo).
// The chain's HEAD is this channel's own direction; its tail belongs to the element.
internal static GoChanDir chanDirOfReflectType(Type typ) {
    var (rt, ok) = typ._<ж<rtype>>(ᐧ);
    return ok && rt != nil && rt.Value.t.chanDirChain is { Length: > 0 } chain ? chain[0] : GoChanDir.Unstamped;
}

// keyDimsOfReflectType recovers the descriptor's carried map-KEY dims (non-identity cargo) — the
// slot Key() hands down, which Elem()'s dims have no room for.
private static nint[]? keyDimsOfReflectType(Type typ) {
    var (rt, ok) = typ._<ж<rtype>>(ᐧ);
    return ok && rt != nil ? rt.Value.t.keyDims : null;
}

internal static nint[]? arrayDimsOfDescriptor(ж<abi.Type> Ꮡt) {
    return Ꮡt == nil ? null : Ꮡt.Value.arrayDims;
}

// methodName returns a best-effort Go-shaped name of the calling reflect method for panic
// messages ("reflect.Value.Set using unaddressable value"). Go resolves it from the PC via
// runtime.Caller — unimplementable here (no Go stack); walk the managed stack to the first
// converted-package frame instead. The name is only ever observed in panic text. A Go method sits in
// its receiver type's holder, `reflectᴛValue`, which names the type as Go's symbol does.
internal static @string methodName() {
    var trace = new System.Diagnostics.StackTrace(2, false);
    for (int i = 0; i < trace.FrameCount; i++) {
        var method = trace.GetFrame(i)?.GetMethod();
        System.Type? decl = method?.DeclaringType;
        if (method is null || decl is null || method.Name.StartsWith("mustBe")) {
            continue;
        }
        int holderMark = decl.Name.IndexOf('ᴛ');
        if (holderMark > 0) {
            return (@string)(decl.Name[..holderMark] + "." + decl.Name[(holderMark + 1)..] + "." + method.Name);
        }
        if (decl.Name.EndsWith("_package")) {
            return (@string)(decl.Name[..^"_package".Length] + "." + method.Name);
        }
    }
    return "unknown method"u8;
}

} partial class reflectᴛMapIter {

// Next advances the map iterator and reports whether there is another entry.
//
// The guards are Go's, not defensive extras: reflect DOCUMENTS these three panics and its own tests
// assert them (TestMapIterSafety, TestMapIterReset). Answering `false` for a zero iterator instead —
// which is what `mapEnum is not null && MoveNext()` did on its own — turns a programmer error into a
// silently empty range, so a loop over a mis-built iterator reads as an empty map.
[GoRecv] public static bool Next(this ref MapIter iter) {
    if (!iter.mapAssociated) {
        throw panic("MapIter.Next called on an iterator that does not have an associated map Value");
    }
    if (iter.mapStarted && iter.mapExhausted) {
        throw panic("MapIter.Next called on exhausted iterator");
    }
    iter.mapStarted = true;
    bool more = iter.mapEnum is not null && iter.mapEnum.MoveNext();
    iter.mapExhausted = !more;
    return more;
}

// mustBeStarted is Go's shared precondition for the four entry readers (Key, Value, SetIterKey,
// SetIterValue): each panics with its OWN name, so the caller supplies it.
[GoRecv] internal static void mustBeStarted(this ref MapIter iter, string what) {
    if (!iter.mapStarted) {
        throw panic((@string)(what + " called before Next"));
    }
    if (iter.mapExhausted) {
        throw panic((@string)(what + " called on exhausted iterator"));
    }
}

// Key returns the key of the iterator's current map entry — typed by the map's DECLARED key type
// (see MapIter): Go's `map[any]V` hands out Kind Interface keys, and a NIL key (golib keeps it in a
// dedicated slot, since Dictionary rejects a null key) is a valid nil Value of that type. Inferring
// the type from the boxed key instead left a nil key as the INVALID zero Value, which
// internal/fmtsort's key ordering cannot compare at all — `compare` fell through to
// `panic("bad type in compare: " + aType.String())` on a nil type, so PRINTING any map with a nil
// key died inside fmt.
[GoRecv] public static Value Key(this ref MapIter iter) {
    iter.mustBeStarted("MapIter.Key");
    object? cur = iter.mapEnum?.Current;
    object? key = cur?.GetType().GetProperty("Key")?.GetValue(cur);

    // Go hands out a COPY of a map key. An array key (or a value struct carrying one) boxed here still
    // shares the STORED key's backing, so a write through the handed-out value would move the key inside
    // the map (golib's map copies a key on insert for the same reason -- see map<K,V>.s_keyNeedsClone).
    if (key is IArray and not ISlice || key is IGoValueClone) {
        key = ((ICloneable)key).Clone();
    }
    return iter.mapKeyType is null ? makeReflectValue(key) : withoutChanDir(makeTypedValue(key, iter.mapKeyType, iter.mapKeyDims, iter.mapRO));
}

// Value returns the value of the iterator's current map entry, typed by the map's declared value
// type (see Key).
[GoRecv] public static Value Value(this ref MapIter iter) {
    iter.mustBeStarted("MapIter.Value");
    object? cur = iter.mapEnum?.Current;
    object? value = cur?.GetType().GetProperty("Value")?.GetValue(cur);
    return iter.mapValueType is null ? makeReflectValue(value) : withoutChanDir(makeTypedValue(value, iter.mapValueType, iter.mapValueDims, iter.mapRO));
}

// Reset modifies iter to iterate over v — Go's own contract, including Reset(Value{}) detaching the
// iterator from any map (which is what makes the subsequent Next panic rather than range emptily).
// Hand-owned because the auto body assigns Go's `hiter`, a struct with no managed form: it left every
// companion field of a reset iterator pointing at the PREVIOUS map.
[GoRecv] public static void Reset(this ref MapIter iter, Value v) {
    if (v.IsValid()) {
        v.mustBe(Map);
    }
    bindMapIter(ref iter, v);
}

} partial class reflectᴛValue {

// SetIterKey assigns to v the key of iter's current map entry — Go's `v.Set(iter.Key())` without the
// intermediate Value allocation, an optimization with no managed analogue, so this IS the Set.
//
// Hand-owned for two independent reasons, either sufficient: the auto body gates on
// `iter.hiter.initialized()`, which is never true here, so it panicked "called before Next" on every
// correct use; and it reaches the map's key type through `iter.m.typ().Reinterpret<abi.Type,
// mapType>()`, the prefix-downcast that cannot alias managed storage for a reference-bearing pair.
public static void SetIterKey(this Value v, ж<MapIter> Ꮡiter) {
    ref var iter = ref Ꮡiter.DerefOrNull();
    iter.mustBeStarted("reflect: Value.SetIterKey");
    v.mustBeAssignable();
    // Go's `iter.m.mustBeExported()` — do not let an unexported map leak through the iterator.
    if ((flag)(iter.mapRO & flagRO) != 0) {
        throw panic("reflect: Value.SetIterKey using value obtained using unexported field");
    }
    v.Set(iter.Key());
}

// SetIterValue assigns to v the value of iter's current map entry (see SetIterKey).
public static void SetIterValue(this Value v, ж<MapIter> Ꮡiter) {
    ref var iter = ref Ꮡiter.DerefOrNull();
    iter.mustBeStarted("reflect: Value.SetIterValue");
    v.mustBeAssignable();
    if ((flag)(iter.mapRO & flagRO) != 0) {
        throw panic("reflect: Value.SetIterValue using value obtained using unexported field");
    }
    v.Set(iter.Value());
}

} partial class reflect_package {

// ==== reflect.Type canonicalization (hand-owned Value.Type + toType) ====
// Go's reflect.Type is a canonical interned descriptor: TypeOf(x) == TypeOf(y) exactly when x and y
// have the same dynamic type, so `aType == bType` is a pointer compare that internal/fmtsort.compare
// relies on (`if aType != bType { return -1 }`). The managed bridge synthesizes a fresh abi.Type box
// per TypeOf call and wraps it in a fresh rtypeжType (an IжAdapter compared by box identity), so two
// Types describing the same Go type never compared equal — compare() always returned -1 and the stable
// sort REVERSED the map keys (map[b:2 a:1] instead of map[a:1 b:2]). Intern the ΔType wrapper by the
// underlying System.Type so identity-equality matches Go. The cache is process-lifetime (type
// descriptors are permanent, exactly like Go's). See docs/phase4/DESIGN-reflection-bridge.md.
private static readonly System.Collections.Concurrent.ConcurrentDictionary<(System.Type, string), Type> s_canonTypeCache = new();
private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<ж<abi.Type>, Type> s_canonTypeByDescriptor = new();

} partial class reflectᴛflag {

// (toRType stays AUTO: the ruled managed-box reinterpret model — FINDING-managed-box-uintptr-
// lifetime.md — makes the converter emit `Ꮡt.Reinterpret<abi.Type, rtype>()`, a GC-safe
// storage-aliasing box, so the descriptor's sysType/arrayDims cargo reads live through the
// managed reference; no hand-owned form is needed.)

// valueMethodName is Go's runtime.Callers-based caller-name resolution for Value panic
// messages (flag.mustBe's ValueError) — unimplementable over getcallersp; walk the managed
// stack like methodName. The name is only ever observed in panic text.
// valueMethodName names the reflect.Value METHOD a panic came from, and Go's callers embed that name
// VERBATIM — "reflect: reflect.Value.Grow using unaddressable value" — so reflect's own tests assert
// on the "Value." in the middle (TestGrow, TestSetIter).
//
// Delegating to methodName() answered "reflect.Grow", dropping it. That is not a spelling slip: a Go
// method on Value is emitted as a STATIC EXTENSION method in reflect_package, so the receiver is a
// parameter and the declaring type is the package, not Value — the receiver methodName() reads off
// DeclaringType simply is not there to read. Recover it the way the emission encodes it instead: the
// first parameter IS the ΔValue receiver.
//
// The two filters are Go's, not ours. Go requires the frame's method to be EXPORTED (it tests the
// first rune's case), which is what walks past the unexported mustBe*/…Slow helpers between the
// panic and the method the caller actually named; and it keeps walking rather than failing, so a
// frame that is not a Value method is skipped, never guessed at.
// The mustBe* family is hand-owned for ONE reason: the [CallerMemberName] attribute has to sit on
// THEIR parameters. Go resolves the panic's method name by CLIMBING the stack (runtime.Callers,
// five frames, filtered to a `reflect.Value.` symbol with an exported initial). A managed
// transcription of that climb works in Debug and FAILS under Release, because the JIT inlines the
// exported Value method into its caller and the frame the walk is looking for is simply not there
// -- measured as reflect's own TestValuePanic, Go="pass" C#="fail", the stack showing mustBe
// invoked straight from the test's closure with no Recv frame between them. A [CallerMemberName]
// argument is a compile-time constant, so no tiering or inlining decision can move it.
//
// Bodies are otherwise Go's, unchanged. The threading is the whole delta.
internal static void mustBe(this flag f, Kind expected,
    [System.Runtime.CompilerServices.CallerMemberName] string method = "") {
    // TODO(mvdan): use f.kind() again once mid-stack inlining gets better
    if (((Kind)(nuint)((uintptr)((flag)(f & flagKindMask)))) != expected) {
        throw panic(Ꮡ(new ValueError(valueMethodName(method), f.kind())));
    }
}

internal static void mustBeExported(this flag f,
    [System.Runtime.CompilerServices.CallerMemberName] string method = "") {
    if (f == 0 || (flag)(f & flagRO) != 0) {
        f.mustBeExportedSlow(method);
    }
}

// The Slow halves take the name EXPLICITLY: they are only ever reached from the entry points above,
// so a [CallerMemberName] here would capture `mustBeExported` and not the public method.
internal static void mustBeExportedSlow(this flag f, string method) {
    if (f == 0) {
        throw panic(Ꮡ(new ValueError(valueMethodName(method), Invalid)));
    }
    if ((flag)(f & flagRO) != 0) {
        throw panic("reflect: " + valueMethodName(method) + " using value obtained using unexported field");
    }
}

internal static void mustBeAssignable(this flag f,
    [System.Runtime.CompilerServices.CallerMemberName] string method = "") {
    if ((flag)(f & flagRO) != 0 || (flag)(f & flagAddr) == 0) {
        f.mustBeAssignableSlow(method);
    }
}

internal static void mustBeAssignableSlow(this flag f, string method) {
    if (f == 0) {
        throw panic(Ꮡ(new ValueError(valueMethodName(method), Invalid)));
    }
    // Assignable if addressable and not read-only.
    if ((flag)(f & flagRO) != 0) {
        throw panic("reflect: " + valueMethodName(method) + " using value obtained using unexported field");
    }
    if ((flag)(f & flagAddr) == 0) {
        throw panic("reflect: " + valueMethodName(method) + " using unaddressable value");
    }
}

} partial class reflect_package {

// Append and AppendSlice are package-level FUNCTIONS in Go, so Go's climb finds a `reflect.Append`
// frame, never `reflect.Value.Append`, and prints "unknown method" -- measured against go1.23.12,
// both of them. They are hand-owned only to thread that sentinel: the emission gives them a ΔValue
// FIRST PARAMETER, which is what let the retired walk match them and manufacture
// "reflect.Value.Append" -- a name Go never prints, on two public entry points, covered by no test.
// Passing "" reaches the composer's uppercase test and lands on Go's own fallback.
// Bodies are Go's, unchanged.
public static Value Append(Value s, params ꓸꓸꓸValue xʗp) {
    var x = xʗp.sslice();

    s.mustBe(Slice, "");
    nint n = s.Len();
    s = s.extendSlice(len(x));
    foreach (var (i, v) in range(x)) {
        s.Index(n + i).Set(v);
    }
    return s;
}

// The converter hoists this literal WITH AppendSlice (Go keeps it in RODATA), so displacing the
// function took the declaration with it -- it is declared nowhere in the emission now. Restored
// here verbatim rather than inlined, so a future regen of value.cs cannot end up declaring it twice.
internal static readonly @string reflectAppendSliceˢ = "reflect.AppendSlice"u8;

public static Value AppendSlice(Value s, Value t) {
    s.mustBe(Slice, "");
    t.mustBe(Slice, "");
    typesMustMatch(reflectAppendSliceˢ, s.Type().Elem(), t.Type().Elem());
    nint ns = s.Len();
    nint nt = t.Len();
    s = s.extendSlice(nt);
    Copy(s.Slice(ns, ns + nt), t);
    return s;
}

internal static @string valueMethodName(string method) {
    // Go CLIMBS the stack here (runtime.Callers, five frames, filtered to a `reflect.Value.` symbol
    // with an EXPORTED initial). We thread the name instead -- the caller is a compile-time constant
    // via [CallerMemberName], so no amount of inlining or tiering can move it. The uppercase test
    // that follows is Go's frame filter, relocated: an internal helper that threads nothing arrives
    // here with its own lowercase name and lands on Go's OWN fallback, which is exactly what Go's
    // climb produces when it finds no Value method. Measured against go1.23.12, three package-level
    // functions rely on that: reflect.Append, reflect.AppendSlice and reflect.Select all print
    // "unknown method", because their frames are `reflect.X`, not `reflect.Value.X`.
    //
    // The retired walk was wrong in the other direction too, and nothing tested it: it rebuilt the
    // `reflect.Value.` prefix from the FIRST PARAMETER'S TYPE, so `Append(ΔValue s, ...)` -- a package
    // function the emission gives a ΔValue first parameter -- matched, and it manufactured
    // "reflect.Value.Append" where Go says "unknown method".
    //
    // A Go method's body is the C# method `<name>⁔` (the converter's glyph suffix; U+2054 is connector
    // punctuation, which no Go identifier can spell), and its extension forwarder `<name>` is a
    // [StackTraceHidden] one-liner, so [CallerMemberName] captures the BODY's name. The Go method is the name
    // without the suffix, as golib's frame naming reads it (GoSyntheticPC): reflect's TestValuePanic printed
    // "call of reflect.Value.Recv⁔ on string Value".
    if (method.Length > 1 && method[^1] == '\u2054')
        method = method[..^1];

    return method.Length != 0 && char.IsUpper(method[0])
        ? (@string)("reflect.Value." + method)
        : "unknown method"u8;
}

// canonType returns the canonical reflect.Type wrapper for the underlying type of Ꮡt, keyed by
// the managed System.Type synthType stamped on the abi.Type PLUS the descriptor's carried array
// dims (increment 2): [4]byte and [8]byte are DISTINCT Go types and must intern separately, or
// the first to intern would answer Len()/Size() for both. A dims-less array descriptor (a
// type-only path — no value, no field source) interns as its own knowledge class; comparing it
// to a dims-carrying Type of the same Go type is the recorded under-equal residual (no measured
// consumer does). A nil descriptor maps to the nil Type; a descriptor with no System.Type
// (never synthesized) falls back to a fresh, uninterned wrapper.
internal static Type canonType(ж<abi.Type> Ꮡt) {
    if (Ꮡt == nil) {
        return default!;
    }
    System.Type? st = Ꮡt.Value.sysType;
    if (st is null) {
        // A descriptor naming NO Go kind is a stack FRAME LAYOUT, not a Go type — the
        // System.Type-less kind the descriptor contract admits as first-class
        // (DESIGN-descriptor-contract.md §3, amended 2026-08-31). reflect.funcLayout mints one per
        // distinct signature and export_test's FuncLayout then wraps it with toType; there is no
        // System.Type for a frame and no synthType path that could stamp one. Un-interned is CORRECT
        // for it — two frames are not "the same Go type" in any sense interning is about, and the
        // measured walk (bank commit) shows the frame descriptor reaches no identity, equality or
        // adapter path: funcLayout's five production callers either discard the frametype or use it
        // only for Size()/unsafe_New/framePool, and no production toType/canonType site is fed one.
        //
        // This is NOT the absence of a System.Type standing in for a mark. The kind is the
        // discriminator, and that keeps the hole the assert exists to close firmly shut: a
        // descriptor that BYPASSED synthType still names a real Go type, still reports a real Kind,
        // and so still lands on the assert below exactly as before.
        // Static form, not extension form: this file imports abi as a class ALIAS, and an alias
        // does not bring extension methods into scope.
        if (abi.IsFrameLayoutDescriptor(Ꮡt)) {
            return new rtypeжType(toRType(Ꮡt));
        }
        // No System.Type stamped on the descriptor: the feeding path did not go through
        // abi.synthType. Such a wrapper is UN-interned — it would compare unequal to the
        // canonical Type for the same Go type, silently reintroducing the reversed-map-sort
        // bug this file fixes. Assert to surface a non-canonical feeder LOUDLY in dev
        // (Debug builds) while still degrading gracefully in Release rather than crashing.
        System.Diagnostics.Debug.Assert(false,
            "reflect.canonType: abi.Type has no System.Type (synthType was bypassed); the " +
            "resulting reflect.Type is non-canonical. Route the feeding path through abi.synthType.");
        return new rtypeжType(toRType(Ꮡt));
    }
    // The key is the descriptor's OWN dims-knowledge rendering (abi.descriptorDimsKey), so a Type
    // wrapper and the descriptor it wraps intern under exactly the same classes — including a func
    // type's per-parameter dims, without which `func([32]byte) bool` and `func([64]byte) bool`
    // (ONE managed delegate type, no arrayDims of their own) would share a wrapper and the first to
    // intern would answer In(0).Len() for both.
    //
    // A descriptor's key never changes (descriptors are immutable once synthesized), so the wrapper it
    // resolved to is remembered on the descriptor itself and a repeat asks no key at all. Rendering the
    // key took a string.Join enumerator on every Type() of an array Value (reflect's TestDeepEqualAllocs
    // [6]byte rows, twice a DeepEqual).
    if (s_canonTypeByDescriptor.TryGetValue(Ꮡt, out Type? known)) {
        return known;
    }
    string dimsKey = abi.descriptorDimsKey(Ꮡt.Value.arrayDims, Ꮡt.Value.funcParamDims, Ꮡt.Value.chanDirChain, Ꮡt.Value.keyDims,
        Ꮡt.Value.funcInChanDirs, Ꮡt.Value.funcOutChanDirs, Ꮡt.Value.funcSig);
    if (Ꮡt.Value.exact) {
        dimsKey += "!";
    }
    // STATIC factory, captured state as GetOrAdd's TArg -- the twin of the descriptor cache at
    // abi/type_impl.cs and for the same reason: a capturing lambda allocates a display class and a
    // delegate on every call, cache HITS included. TypeOf crosses BOTH sites in sequence, which is
    // why its cache-hit cost measured 208 B rather than half that.
    Type canonical = s_canonTypeCache.GetOrAdd((st, dimsKey), static (_, box) => new rtypeжType(toRType(box)).entered(), Ꮡt);
    s_canonTypeByDescriptor.TryAdd(Ꮡt, canonical);
    return canonical;
}

// What a type says is asked where two differ, for they can be one Go type (golib's GoReflect.SharedTypes.cs).
partial class rtypeжType : ISharedGoType {
    private SharedGoType? m_shared;
    private rtypeжType? m_ofContainer;
    private SharedTypeSource m_source;
    private bool m_asked;
    private bool? m_hasDirection;

    SharedGoType? ISharedGoType.Shared => shared();

    private SharedGoType? shared() {
        if (!m_asked) {
            m_shared = m_box == nil ? null : sharedTypeOf(ref m_box.Value.t, m_source);
            m_asked = true;
        }
        return m_shared;
    }

    internal rtypeжType entered() {
        shared()?.Enter(this);
        return this;
    }

    // The same type, read out of the type of a container: a channel type has no direction there where generic code made the container's.
    internal rtypeжType ofContainer() =>
        m_ofContainer ??= new rtypeжType(m_box) { m_source = SharedTypeSource.Container };

    // Whether the type is a channel type, or one that leads to a channel through pointers alone.
    internal bool hasDirection() => m_hasDirection ??= leadsToChannel(m_box.Value.t.sysType);

    private static bool leadsToChannel(System.Type? st) {
        while (st is { IsGenericType: true } && st.GetGenericTypeDefinition() == typeof(ж<>)) {
            st = st.GetGenericArguments()[0];
        }
        return st is { IsGenericType: true } && st.GetGenericTypeDefinition() == typeof(channel<>);
    }
}

private static SharedGoType? sharedTypeOf(ref abi.Type t, SharedTypeSource source = SharedTypeSource.Program) =>
    t.sysType is { } st && (GoReflect.IsSharedType(st) || t.chanDirChain is not null) ?
        new SharedGoType(st, abi.descriptorDimsKey(t.arrayDims, t.funcParamDims, null, t.keyDims, null, null, t.funcSig), t.chanDirChain, t.funcInChanDirs, t.funcOutChanDirs, t.exact ? SharedTypeSource.Exact : source) :
        null;

// A value that is made of a type which lacks nothing has that type.
internal static Value exactlyLike(Type typ, Value made) => exactlyLike(typ.common(), made);

internal static Value exactlyLike(ж<abi.Type> Ꮡt, Value made) {
    if (Ꮡt != nil && Ꮡt.Value.exact) {
        made.typ_ = abi.Exactly(made.typ_);
    }
    return made;
}

// Whether two descriptors are one Go type for all that they say.
internal static bool typesMeet(ж<abi.Type> Ꮡt, ж<abi.Type> Ꮡv, SharedTypeSource source = SharedTypeSource.Program) =>
    GoReflect.CarriersInUse && Ꮡt != nil && Ꮡv != nil && sharedTypeOf(ref Ꮡt.Value, source) is { } one && sharedTypeOf(ref Ꮡv.Value, source) is { } two && one.MayBe(two);

// haveIdenticalType for the types that a container's type or a func's is built of.
private static bool haveIdenticalPart(ж<abi.Type> Ꮡt, ж<abi.Type> Ꮡv, bool cmpTags) =>
    haveIdenticalType(Ꮡt, Ꮡv, cmpTags) || typesMeet(Ꮡt, Ꮡv, SharedTypeSource.Container);

internal static Type partOf(ж<rtype> Ꮡt, Type part) =>
    part is rtypeжType own && own.hasDirection() && Ꮡt.Kind() is var kind && (kind == Slice || kind == Array || kind == Map) ? own.ofContainer() : part;

internal static Type fieldTypeOf(ж<abi.Type> Ꮡt) =>
    toType(Ꮡt != nil && Ꮡt.Value.sysType is { IsInterface: true } st && GoReflect.StoredTypeOf(st) != st ? abi.Exactly(Ꮡt) : Ꮡt);

// The type that reflect builds over others: it lacks nothing if one of them says so.
internal static Type builtOver(ж<abi.Type> Ꮡt, params ReadOnlySpan<Type> parts) {
    foreach (Type part in parts) {
        if (part.common() is var of && of != nil && of.Value.exact) {
            return toType(abi.Exactly(Ꮡt));
        }
    }
    return toType(Ꮡt);
}

} partial class reflectᴛValue {

// Type returns v's type. Hand-owned so the common (non-method) fast path returns the CANONICAL Type
// (canonType); the method-value path stays in the auto typeSlow. Mirrors the auto Value.Type shape.
public static Type Type(this Value v) {
    if (v.flag != 0 && (flag)(v.flag & flagMethod) == 0) {
        return canonType(v.typ_);
    }
    return v.typeSlow();
}

} partial class reflect_package {

// toType converts a *rtype to a client-facing reflect.Type, coalescing multiple descriptors for the
// same underlying type into a single canonical Type (Go's gc interns descriptors; the managed bridge
// interns here). Hand-owned so reflect.TypeOf routes through canonType. The hand-owned rtype.Elem/
// Field re-synthesize their element/field descriptor via abi.synthType and route here too, so they
// are canonical as well. NOTE: rtype.In/Out/Key also call toType, but they read func/map sub-
// descriptors that synthType never populates, so they currently NRE / return the nil Type — an
// unimplemented bridge gap, NOT canonical (tracked separately); do not rely on their identity.
internal static Type toType(ж<abi.Type> Ꮡt) {
    return canonType(Ꮡt);
}

// TypeFor returns the [Type] that represents the type argument T. Hand-owned for the reason toType is:
// Go's body is `toRType(abi.TypeFor[T]())`, an *rtype converted to Type, and that conversion mints a
// fresh wrapper over a fresh box per call. Go interns the descriptor, so TypeFor[T]() is the same Type
// TypeOf answers; route it through toType so it is. abi.TypeFor never answers nil, so canonType's nil
// arm is not reached.
public static Type TypeFor<T>() {
    return toType(abi.TypeFor<T>());
}

} partial class reflectᴛrtype {

// ==== Type side: reflect.rtype's ΔType methods over the abi.Type's carried System.Type ====
// rtype wraps an abi.Type by value, so `Ꮡt.Value.t.sysType` is the managed System.Type the Phase-1
// synthType stamped on the descriptor. These bypass Go's name/offset resolution (resolveNameOff, a
// stub) entirely, deriving Go type info from System.Type via GoReflect.

// String returns the Go source type string (`main.Point`, `[]int`, `*T`) — the value of %T.
internal static @string String(this ж<rtype> Ꮡt) {
    return (@string)GoReflect.GoTypeName(Ꮡt.Value.t.sysType, Ꮡt.Value.t.arrayDims, Ꮡt.Value.t.chanDirChain, Ꮡt.Value.t.keyDims,
        Ꮡt.Value.t.funcInChanDirs, Ꮡt.Value.t.funcOutChanDirs, Ꮡt.Value.t.funcParamDims, Ꮡt.Value.t.funcSig);
}

// Name returns the type's name within its package (empty for an unnamed composite). The gate is
// GoReflect.HasGoName — the managed stand-in for the descriptor's TFlagNamed bit, which a
// synthesized abi.Type never carries. It was `ElementType(st) is not null` until 2026-08-11: a
// proxy for "unnamed composite" that also caught every DEFINED container type, so `type testSET
// []int` reported "" while PkgPath() — reading the same managed nesting — reported "main".
// encoding/asn1's getUniversalType picks the SET tag on `HasSuffix(t.Name(), "SET")` alone, so
// TestMarshal #37 marshalled 0x30 SEQUENCE where Go writes 0x31 SET.
internal static @string Name(this ж<rtype> Ꮡt) {
    System.Type? st = Ꮡt.Value.t.sysType;
    if (!GoReflect.HasGoName(st)) {
        return "";
    }
    string full = GoReflect.GoTypeName(st);
    // The name is what follows the package qualifier, and for an INSTANTIATED generic the qualifier
    // ends before the first '[': the type arguments keep their own qualifiers inside the brackets
    // (`B[reflect_test.A]`, `B[reflect_test.B[reflect_test.A]]`), so cutting at the last '.' of the
    // whole spelling answered `A]` (TestIssue50208).
    int bracket = full.IndexOf('[');
    int dot = (bracket >= 0 ? full[..bracket] : full).LastIndexOf('.');
    return (@string)(dot >= 0 ? full[(dot + 1)..] : full);
}

// PkgPath returns a DEFINED type's package import path ("encoding/gob"), empty for a type that is
// not a defined Go type — the managed nesting carries that identity (GoReflect.GoPackagePath). The
// auto form reads the descriptor's TFlagNamed bit and uncommon().PkgPath name-offset, sub-records a
// synthesized abi.Type never populates, so it answered "" for EVERY type: gob's Register then keyed
// its registry on the bare "N2" instead of "encoding/gob.N2" (TestRegistrationNaming).
internal static @string PkgPath(this ж<rtype> Ꮡt) {
    // A struct type without a name is lifted into its package's class, so its nesting names a package Go does not give it.
    System.Type? st = Ꮡt.Value.t.sysType;
    return GoReflect.HasGoName(st) ? (@string)GoReflect.GoPackagePath(st) : ""u8;
}

// Elem returns the element type of a slice/array/pointer/map/chan. An array descriptor's inner
// dims thread through (the element of a dims-carrying [4][8]byte is [8]byte with dims [8]).
//
// A POINTER descriptor's dims are the POINTEE's and pass through UNSHIFTED — there is nothing else
// they could describe, a pointer having no length of its own. That is the shape a `*[N]T` parameter
// carries (see In and emitGoArrayDimsAttribute): the caller allocates from `In(i).Elem()`, so the
// length has to survive exactly this hop or reflect.New builds a zero-length array for it.
internal static Type Elem(this ж<rtype> Ꮡt) {
    System.Type? st = Ꮡt.Value.t.sysType;
    nint[]? dims = Ꮡt.Value.t.arrayDims;
    nint kind = st is null ? -1 : GoReflect.KindOf(st);
    bool throughPointer = kind == GoReflect.Pointer || kind == GoReflect.UnsafePointer;
    // A MAP's carried dims are its ELEMENT's, so they pass unshifted exactly as a pointer's do —
    // the slot means "what Elem() hands down" for every kind but an array, which consumes its head.
    //
    // A SLICE's and a CHANNEL's are the same: neither has a length of its own, so their carried dims
    // can only describe the element and there is no head to consume. They sat in the consuming arm
    // by omission rather than by decision, and the omission was self-concealing — with nothing ever
    // stamping a slice's dims, consuming the head of an EMPTY vector is a no-op, so the arm looked
    // right because it was never fed. `[][6]uint8` and `[][8]uint8` then keyed identically and
    // interned as ONE canonical reflect.Type, which defeated DeepEqual's own
    // `if v1.Type() != v2.Type()` guard and made it answer true for two different Go types.
    // See docs/phase4/DESIGN-descriptor-cargo.md.
    nint[]? elemDims = GoReflect.KindCarriesElementCargo((int)kind)
        ? dims
        : dims is { Length: > 1 } ? dims[1..] : null;
    // A pointer hands its POINTEE's channel direction down the same unshifted way — the hop
    // `new(chan<- string)` takes to reach Elem().String(). A channel's own direction describes the
    // channel and stops here. A map's KEY dims describe the key, so they stop at a map and descend
    // only through a pointer, whose cargo is its pointee's whole type.
    // A CHANNEL now hands its element the chain's TAIL rather than stopping: that is the whole of
    // increment 2b, and it is what lets `chan (<-chan T)`.Elem() answer `<-chan T` instead of
    // `chan T`. The head was consumed by this frame exactly as an array consumes its dims head.
    GoChanDir[]? chain = Ꮡt.Value.t.chanDirChain;
    GoChanDir[]? elemChanDirChain = throughPointer ? chain
                                 : kind == GoReflect.Chan && chain is { Length: > 1 } ? chain[1..]
                                 : null;
    // The key dims descend through a slice, an array and a channel too, as abi.Elem hands them down: on those
    // kinds the cargo can only be the key of the map the element chain reaches (SliceOf carries its
    // element's; a defined `type SM []map[[2]int]bool` is stamped [2]).
    nint[]? elemKeyDims = throughPointer || kind == GoReflect.Slice || kind == GoReflect.Array || kind == GoReflect.Chan
        ? Ꮡt.Value.t.keyDims : null;
    ж<abi.Type> elem = abi.synthType(GoReflect.DescribedElementType(st), elemDims, null, elemChanDirChain, elemKeyDims);
    return partOf(Ꮡt, toType(Ꮡt.Value.t.exact ? abi.Exactly(elem) : elem));
}

// Key returns a map type's key type — dimensioned from the descriptor's keyDims cargo, the one
// accessor arrayDims cannot feed (see abi.Type.Key).
internal static Type Key(this ж<rtype> Ꮡt) {
    ж<abi.Type> key = abi.synthType(GoReflect.DescribedKeyType(Ꮡt.Value.t.sysType), Ꮡt.Value.t.keyDims);
    return partOf(Ꮡt, toType(Ꮡt.Value.t.exact ? abi.Exactly(key) : key));
}

// Len returns an array type's length, and reads exactly what abi.Type.Len reads one layer down:
// 0 for a non-array kind, then the descriptor's carried dims, then the declared dims of a defined
// array type, and otherwise it REFUSES by name (UnknownGoSize). It used to read the carried dims
// alone and answer 0 when they were missing. That is a plausible length and a wrong one:
// reflect.TypeFor[T]().Len() for T = [4]int32 inside a generic read 0, measured against `go run`
// in the G5 probe, and a 0 flows on silently into New, Convert and type identity.
internal static nint Len(this ж<rtype> Ꮡt) {
    return Ꮡt.common().Len();
}

// NumField returns the number of fields in a struct type (the projected Go fields — shared
// with the value side, so the two walks index identically).
internal static nint NumField(this ж<rtype> Ꮡt) {
    System.Type? st = Ꮡt.Value.t.sysType;
    return st is null ? 0 : GoReflect.GoFields(st).Length;
}

// NumMethod returns the size of the type's method set: every method for an interface type
// (exported and unexported — Go's interface contract), the EXPORTED methods only for a concrete
// type — a pointer type *X counts X's value- AND pointer-receiver methods, a value type only the
// value-receiver ones. The auto form reads uncommon() method tables that a synthesized descriptor
// never populates, so it answered 0 for EVERY concrete type: encoding/json's indirect() gates its
// Unmarshaler/TextUnmarshaler discovery on NumMethod() > 0, so no custom UnmarshalJSON was ever
// dispatched ("json: cannot unmarshal string into Go value of type time.Time" — time's
// TestTimeJSON / TestUnmarshalInvalidTimes). Answered over the same golib method-set machinery the
// emitted asserts resolve through (GoReflect.GoMethodCount), so this gate and the interface assert
// that follows it cannot disagree about a method set.
internal static nint NumMethod(this ж<rtype> Ꮡt) {
    return GoReflect.GoMethodCount(Ꮡt.Value.t.sysType);
}

// Method returns the i'th method in the type's method set, indexing the SAME table NumMethod
// sizes — Go's order, sorted by name. The auto form reads exportedMethods() off the uncommon()
// sub-record a synthesized descriptor never populates, so it found an EMPTY table and panicked
// "reflect: Method index out of range" for every i — which is what a truthful NumMethod turns
// from unreachable into reachable, and why the count and this walk are one increment (math/rand
// and math/rand/v2's TestRegress enumerate every generator method and call it).
// Method.Type carries the receiver as its first argument and Func is the UNBOUND func value, Go's
// contract for the type side; an interface method has neither a receiver nor a Func (zero Value),
// and its PkgPath qualifies an unexported name.
// Func is built LAZILY: it carries the method unbound and binds at its first use (ΔValue.live), so
// Method(i).Name and MethodByName's lookup never bind, as in Go. Binding is where a method with no
// delegate form fails (under Native AOT, any method whose Func/Expression instantiation has no native
// code), and its Go panic belongs to the use of Func. Func's type is Method.Type itself, Go's
// m.Func.Type() == m.Type.
internal static Method Method(this ж<rtype> Ꮡt, nint i) {
    System.Type? st = Ꮡt.Value.t.sysType;
    if (i < 0 || i >= GoReflect.GoMethodCount(st)) {
        throw panic("reflect: Method index out of range");
    }
    string name = GoReflect.GoMethodName(st, (int)i);
    ж<abi.Type> ft = methodFuncType(st, (int)i);
    Value fn = new Value(nil);
    if (GoReflect.GoMethodHasFunc(st, (int)i)) {
        fn = new Value(ft, default!, ((flag)(uintptr)(uint8)Func));
        fn.boxed = new GoReflect.LazyMethodFunc(st, (int)i);
    }
    return new Method(
        Name: (@string)name,
        PkgPath: (@string)(isExportedGoName(name) ? "" : GoReflect.GoPackagePath(st)),
        // The func type carries the method's per-parameter array dims (receiver included, so the
        // indices are In(i)'s): a method type is built from the method TABLE and never passes
        // through a delegate instance, so abi.TypeOf's func-value route cannot supply them here.
        // net/rpc reads exactly this — mtype.In(2) for every service method's reply — and without
        // the cargo a `*[1]int` reply allocated a ZERO-length array through reflect.New.
        Type: toType(ft),
        Func: fn,
        Index: i
    );
}

} partial class reflect_package {

// methodFuncType is the func type Method(i) reports: the method TABLE's signature, with the per-parameter
// array dims, the per-position channel directions and the func-typed parameters' signatures that table carries
// ([GoArrayDims] or [GoParamDims] on the method's parameters; the [GoSigChanDir] and [GoParamSigDims] go2cs-gen emits
// beside its declaring type).
internal static ж<abi.Type> methodFuncType(System.Type? st, int i) {
    (GoChanDir[]? inDirs, GoChanDir[]? outDirs) = GoReflect.MethodChanDirs(st, i);
    ж<abi.Type> descriptor = abi.synthType(GoReflect.GoMethodFuncType(st, i), null, GoReflect.MethodParamDims(st, i), null, null, inDirs, outDirs,
        GoReflect.MethodSigDims(st, i));
    return GoReflect.MethodSaysItsChanDirs(st, i) ? abi.Exactly(descriptor) : descriptor;
}

} partial class reflectᴛrtype {

// MethodByName returns the method with that name from the same table, over the same name
// projection Method(i) reports — so `t.Method(t.MethodByName(n).Index).Name == n` holds. The auto
// form reads the same absent uncommon() table, but MISSES SILENTLY (not-found is a legal answer),
// which is the quieter half of the same descriptor gap.
internal static (Method m, bool ok) MethodByName(this ж<rtype> Ꮡt, @string name) {
    nint i = GoReflect.GoMethodIndex(Ꮡt.Value.t.sysType, name.ToString());
    return i < 0 ? (default!, false) : (Ꮡt.Method(i), true);
}

} partial class reflect_package {

// isExportedGoName reports Go's exported rule — the first RUNE is upper case. Only an interface's
// method table can carry an unexported name (a concrete type's table is exported-only).
internal static bool isExportedGoName(string name) {
    return System.Text.Rune.DecodeFromUtf16(name, out System.Text.Rune first, out _) == System.Buffers.OperationStatus.Done &&
           System.Text.Rune.IsUpper(first);
}

} partial class reflectᴛrtype {

// Field returns the i'th struct field's descriptor: the projected Go name (blank fields are
// "_"; a promoted embed carries the embedded type's name), the field's STATIC Go type
// (dims-stamped when the declaring zero instance reveals an array field's length), the declared
// struct TAG, and the single-hop Index sequence — Value.FieldByIndex(f.Index) must reach the
// field (an EMPTY index makes the auto FieldByIndex return the struct itself, which is how gob's
// encodeStruct walked every wireType field as the whole struct and encIndirect died in
// Elem-on-struct).
//
// The Tag is a real READ, not a reconstruction, so it satisfies the descriptor rule: the
// converter emits every tagged field's tag as `[GoTag]` at the declaration and golib's field
// projection carries it through verbatim. It had never been surfaced, so StructField.Tag came
// back empty for EVERY converted struct and every tag-driven decoder saw an untagged type —
// encoding/asn1 marshalled crypto/x509's `optional` NamedCurveOID instead of omitting its nil
// value, which is the "asn1: structure error: invalid object identifier" behind crypto/ecdsa's
// TestEqual.
//
// PkgPath is a real read too, and the same silent-degradation class as the Tag: Go sets it to
// the declaring package's import path for an UNEXPORTED field and leaves it empty for an
// exported one, so `StructField.IsExported()` — which is nothing but `PkgPath == ""` — answered
// TRUE for every field of every converted struct. Silently, because "" is the correct answer for
// most fields. The consequence is a guard that can never fire: encoding/asn1 opens both its
// struct arms with `if !t.Field(i).IsExported() { return StructuralError{"struct contains
// unexported fields"} }`, so `Marshal(unexported{X:5,y:1})` returned a nil error where Go returns
// that error, and `Unmarshal` ran on to write through the unexported field and panicked in
// mustBeAssignable instead (asn1's TestUnexportedStructField). Note the two halves of the
// read-only model degraded INDEPENDENTLY: the VALUE side was already right (Value.Field stamps
// flagStickyRO from the same GoReflect.GoFields projection, which is why the write panicked
// rather than silently succeeding) — it was the TYPE-side descriptor that had no answer. Both
// now read exportedness from that one projection, so a probe of the type and a write through the
// value can never disagree about a field.
//
// Offset is a real READ, over the SAME memoized Go layout walk abi.StructType already publishes
// (GoReflect.GoFieldOffsets — Go amd64 rules, so a Go zero-size field such as sync/atomic's
// `noCopy` occupies nothing and an align64-bearing field lands on its 8-byte boundary), so a
// probe of the reflect descriptor and a probe of the abi one can never disagree about one struct.
//
// It had stayed unpopulated on the r39d rule — "a descriptor field whose read cannot be honored
// must not be populated to look truthful" — reasoning that a Go byte offset exists only to be
// added to a data pointer, and managed storage has no such pointer. That reasoning applies to
// Offset as an ADDRESS and not to Offset as layout METADATA, which is the only way abi's
// consumers (unique's clone sequencer, reflectlite) have ever read it, and the only way the
// measured consumer here reads it: sync/atomic's TestAutoAligned64 asserts
// `TypeOf(&struct{_ uint32; i Int64}{}).Elem().Field(1).Offset == 8` and got 0 — which is a real
// answer for a field at the front of a struct, so it read as a LAYOUT failure rather than as an
// unpopulated descriptor. The r39d rule is still honored where it bites: a struct holding a field
// whose Go size is unknowable makes every later offset a guess, and GoFieldOffsets answers null
// for the whole struct there, so every field keeps the zero rather than a plausible-looking
// number.
//
// Anonymous IS populated, and its measured consumer is the whole Go EMBEDDING contract:
// encoding/json's typeFields (and encoding/xml's, encoding/gob's, text/template's) flattens a
// field's own fields into the enclosing object exactly when StructField.Anonymous is set and the
// field carries no name tag. Reported false, every embed became an ORDINARY field named after its
// type — `{"S1":{"X":2},"S2":{"X":4}}` where Go writes `{}`, `{"S":"B","BugA":{"S":"A"}}` where Go
// writes `{"S":"B"}` — and `DisallowUnknownFields` then named the promoted field's own key as the
// unknown one. It is a real READ, not a reconstruction: the converter emits an embed as a partial
// property over a marker-prefixed backing box and golib's field projection records that shape as
// GoFieldInfo.Embedded, which is the same flag reflect's struct-identity walk already compares
// (Go's haveIdenticalUnderlyingType ends each field with `tf.Embedded() != vf.Embedded()`).
//
// The recorded next gap of this shape is the field ORDER an embedded field lands in: go2cs-gen
// emits the promoted-embed backing box AFTER the declared fields, so `Host{X; y; Inner; inner; Ptr}`
// walks as X, y, Ptr, Inner, inner here where Go walks it in declaration order. It is deliberately
// NOT fixed with Anonymous, because no measured consumer observes it yet (the r39d rule): json's
// dominance rules are decided by DEPTH and tag, not by declaration order, and its one order-sensitive
// test — TestMarshalEmbeds — declares its single plain field FIRST, so the projected order and Go's
// coincide. A struct that interleaves plain and embedded fields AND is marshalled by key order is
// the shape that will expose it, and the remedy is declaration-order cargo, not a re-sort here.
internal static StructField Field(this ж<rtype> Ꮡt, nint i) {
    System.Type st = Ꮡt.Value.t.sysType!;
    // Go's two guards, in Go's order and with Go's own text — rtype.Field checks the kind and
    // structType.Field the bound. Without the second, an out-of-range index left the CLR to raise
    // IndexOutOfRangeException from the projected-field array, and a CLR exception is not a Go
    // panic: reflect's own fieldIndexRecover recovers and finds nothing, so TestTypeFieldOutOfRange
    // Panic reported an infrastructure error rather than the panic it was asserting. The guard is
    // what turns the failure back into the behavior the test is written about.
    if (Ꮡt.Kind() != Struct) {
        throw panic("reflect: Field of non-struct type " + Ꮡt.String());
    }
    GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(st);
    if (i < 0 || i >= fields.Length) {
        throw panic("reflect: Field index out of bounds");
    }
    return structFieldOf(st, fields[(int)i], [i]);
}

// FieldByIndex walks an index PATH, one hop per element, and is Go's own loop verbatim — the only
// thing hand-owned is where the walk STARTS.
//
// Go seeds it by reinterpreting the rtype as a *structType and taking `&t.Type`. That reinterpret has
// no managed form: structType is LARGER than rtype (it carries PkgPath and Fields past the embedded
// Type), and ж.Reinterpret aliases storage only when the destination FITS in the source, so the pair
// falls to the raw-address route and the derived box's embedded descriptor carries no managed cargo.
// Its sysType is null, so the seeding statement alone tripped canonType's synthType-was-bypassed
// assertion — a Debug.Assert, which KILLS THE PROCESS (0x80131623) rather than failing a test.
// encoding/xml reaches it from getTypeInfo → addFieldInfo whenever it unmarshals a struct with a
// promoted field, and 15 of its verdicts came back EMPTY rather than failed, which reads like a
// missing suite instead of one dead call.
//
// `common()` IS the descriptor Go's `&t.Type` names after that reinterpret — the rtype's own,
// synthType-stamped abi.Type — so seeding from it is the same Go value by a route the managed model
// can express, and no structType is ever synthesized. Every subsequent hop goes through the
// hand-owned rtype.Field above, so the promoted-field projection stays the one GoReflect provides.
internal static StructField FieldByIndex(this ж<rtype> Ꮡt, slice<nint> index) {
    if (Ꮡt.Kind() != Struct) {
        throw panic("reflect: FieldByIndex of non-struct type " + Ꮡt.String());
    }
    StructField f = default!;
    f.Type = toType(Ꮡt.common());
    foreach (var (i, x) in range(index)) {
        if (i > 0) {
            var ft = f.Type;
            if (ft.Kind() == Pointer && ft.Elem().Kind() == Struct) {
                ft = ft.Elem();
            }
            f.Type = ft;
        }
        f = f.Type.Field(x);
    }
    return f;
}

} partial class reflect_package {

// The descriptor for one projected field of `st`, reached by `index`. Split out of Field so a
// PROMOTED field (whose index is a PATH through one or more embeds) is described by the same rule
// as a direct one — everything but Index is the deepest field's own property.
internal static StructField structFieldOf(System.Type st, GoReflect.GoFieldInfo f, nint[] index) {
    // The field's position WITHIN st is index's LAST hop, whether this is a direct field or the
    // deepest field of a promotion path — Go's promoted StructField.Offset is likewise relative to
    // the field's own declaring struct, never to the outer one.
    nint[]? offsets = GoReflect.GoFieldOffsets(st);
    nint at = index.Length == 0 ? -1 : index[^1];
    return new StructField(
        Name: (@string)f.Name,
        // ⚠ GoReflect.GoPackagePath DIRECTLY, never "tidied" to route through rtype.PkgPath():
        // StructField.PkgPath is NOT derivable from the type's own PkgPath. Verified against Go —
        // for an UNNAMED struct both Type.Name() and Type.PkgPath() are "", yet its unexported
        // field's StructField.PkgPath is still the declaring package (e.g. "main"). Routing
        // through the defined-type gate would silently blank exactly the case this exists for.
        // The DECLARING type, not the owner: a defined type over a foreign struct is a [GoType] wrapper
        // whose projection already descends to the underlying struct's fields, and Go answers the
        // package that DECLARED the field (TestFieldPkgPath's localOtherPkgFields row: "reflect", not
        // the defined type's "reflect_test"). Identical to the owner for every non-wrapper struct.
        PkgPath: f.Exported ? "" : (@string)GoReflect.GoPackagePath(f.DeclaringType ?? st),
        Type: fieldTypeOf(structFieldDescriptor(f)),
        Tag: ((StructTag)(@string)f.Tag),
        Offset: offsets is not null && (nuint)at < (nuint)offsets.Length ? (uintptr)(nuint)offsets[at] : 0,
        Index: new slice<nint>(index),
        Anonymous: f.Embedded
    );
}

} partial class reflectᴛrtype {

// ==== the type-relation mirrors: Implements / AssignableTo / PointerTo / Convert ====
// The auto forms walk descriptor sub-records that only exist in Go's runtime layout —
// implements() reinterprets the abi.Type as an interfaceType specialization
// (Reinterpret<abi.Type, interfaceType>) and reads .Methods off a promoted-embed box that is
// DEFAULT behind a synthesized descriptor (the first read throws from ж.ValueSlot); ptrTo
// builds a ptrType prototype through an eface Reinterpret; convertOp's cvt* family allocates
// through the nil unsafe_New stub. Bridged over the SAME golib machinery emitted asserts and
// the Set/Set* family use (GoReflect.GoImplements / TryConvertTo), so reflection and direct
// asserts can never disagree about a method set or a conversion. Demonstrated consumers:
// encoding/gob's init (validUserType → implementsInterface → Implements/PointerTo) and
// internal/fmtsort's package-level ct() table (Convert). Mirrors the reflectlite increment-1
// surface (internal/reflectlite/type_impl.cs).

// Implements reports whether the type implements the interface type u (Go method-set rules:
// nominal or structural via golib StructurallyImplements).
internal static bool Implements(this ж<rtype> Ꮡt, Type u) {
    if (u == default!) {
        throw panic("reflect: nil type passed to Type.Implements");
    }
    if (u.Kind() != Interface) {
        throw panic("reflect: non-interface type passed to Type.Implements");
    }
    return GoReflect.GoImplements(sysTypeOfReflectType(u), Ꮡt.Value.t.sysType);
}

} partial class reflect_package {

// AssignableTo is NO LONGER HAND-OWNED. It read `identity on the carried System.Type, or
// interface-implements`, which is a strictly narrower relation than Go's: Go also admits a value
// whose type has the same UNDERLYING type as the destination when at least one of the two is not
// a defined type. database/sql's TestUserDefinedBytes is the measured consumer — convertAssignRows
// assigns a driver's []byte into a `type userDefinedBytes []byte`, which Go accepts and CLONES,
// while the identity rule rejected it and fell through to the CONVERT arm, handing the caller a
// view over the driver's own array ("got potentially dirty driver memory").
//
// Go's own body is now what runs: `directlyAssignable(uu.t, t.t) || implements(uu.t, t.t)`. It
// could not run before because three of the things it stands on were not answerable — the
// descriptor's TFlagNamed bit (now carried, internal/abi/type_impl.cs), the `implements` free
// function and haveIdenticalUnderlyingType's downcast arms (both below). Retiring a hand-own is
// the point of fixing those: the less of Go's algorithm this bridge restates, the fewer places
// its semantics can drift.

// implements reports whether the type V implements the interface type T — the FREE function Go's
// own directlyAssignable/AssignableTo/convertOp/assignTo all route through, as distinct from the
// rtype.Implements method below (which is the public API boundary and panics for a non-interface
// argument; this one answers false, exactly as Go's does).
//
// The auto form reinterprets the abi.Type as an interfaceType specialization and reads .Methods
// off a promoted-embed box that is DEFAULT behind a synthesized descriptor, so the first read of a
// NON-EMPTY interface throws from ж.ValueSlot. Bridged over GoReflect.GoImplements — the same
// method-set probe the emitted `_<T>` asserts and rtype.Implements use — so a method set can never
// be answered one way by a type assertion and another by reflection, and so the three call sites
// that reach this function cannot disagree with the one that reaches the method.
internal static bool implements(ж<abi.Type> ᏑT, ж<abi.Type> ᏑV) {
    if (ᏑT == nil || ᏑT.Value.Kind() != abi.Interface) {
        return false;
    }
    return GoReflect.GoImplements(ᏑT.Value.sysType, ᏑV == nil ? null : ᏑV.Value.sysType);
}

} partial class reflectᴛrtype {

// ChanDir returns a channel type's direction — the direction the descriptor CARRIES as cargo, and
// BothDir when nothing stamped one. See internal/abi's ChanDir for the sources and the boundaries.
// The auto form downcast the descriptor onto the chanType record Go's linker allocates behind it
// and read a direction out of the memory that follows the value slot instead —
// non-deterministically, so reflect.MakeChan's `ChanDir() != BothDir` guard and the identity
// walk's chan arm each answered differently run to run.
internal static ChanDir ChanDir(this ж<rtype> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();
    if (t.Kind() != Chan) {
        throw panic("reflect: ChanDir of non-chan type " + Ꮡt.String());
    }
    return ((ChanDir)(nint)Ꮡt.common().ChanDir());
}

} partial class reflect_package {

// ==== the channel OPERATIONS: recv / send ====
//
// Both auto forms opened with the same `(*chanType)(unsafe.Pointer(t))` downcast ChanDir above
// retired, one layer down: behind a synthesized descriptor the reinterpreted `.Dir` reads zero, and
// `0 & RecvDir == 0` holds for EVERY channel — so a plain bidirectional `chan string` was refused
// as send-only. Past that test neither could have worked either, because both then hand a uintptr
// channel address and an unsafe.Pointer element slot to `chanrecv`/`chansend0`, external stubs the
// PartialStubGenerator fills with NotImplementedException. Bridging them removes the last live
// caller of both stubs.
//
// The direction guard is asked of the DESCRIPTOR's cargo, which is the one authority, and it is why
// these two could not land before the direction did: a working recv behind a direction that always
// reads bidirectional converts text/template's `range` over a send-only channel from a fast,
// attributable error into an unbounded hang (measured — 51 verdicts lost to a package deadline
// against the 1 the bridge buys). Guard first, receive second, in that order and for that reason.

// Select executes a select operation described by the list of cases — blocks until one case can
// proceed, makes a uniform pseudo-random choice, and returns the chosen index (and, for a receive,
// the value and comma-ok bit).
//
// The auto conversion could not run for TWO reasons, and this closes both:
//   (1) it read each case's channel DIRECTION by reinterpreting the descriptor onto the linker's
//       chanType record (`(~tt).Dir`) — the same NON-DETERMINISTIC read Value.Close was hand-owned
//       to retire; a synthesized descriptor has no trailing chanType record, so a `chan int` was
//       misread as directional and TestSelect/TestSelectMaxCases panicked on a valid case;
//   (2) the select itself was the `rselect` runtime STUB.
// Fixing (1) ALONE is negative — the two rows would stop panicking on direction and reach the
// rselect stub, moving from `fail` to infrastructure-error — so the direction cargo (abi.ChanDir,
// mirroring Close/recv/send) and the engine bridge land together, which is why this is one hand-own
// and not two.
//
// The select ALGORITHM is golib's own — builtin.select / SelectRuntime, already run for the
// converter's own `select` statements — reached here through GoReflect.RunSelect with each case's
// LIVE channel (IChannel) and its already-marshalled boxed send value. No runtimeSelect record, no
// pointer-token round trip, no rselect: the reflect Value holds the channel object directly.
// Concurrency semantics (closed-ready, nil-never-ready, default, blocking, fairness) are the
// engine's contract, unchanged.
//
// selectChannel answers the plain channel of a case. The engine selects on golib's channel<T>; a value of a DEFINED
// channel type (`type C chan int`) is go2cs-gen's wrapper around one, which the engine took for a nil channel: the case
// was never ready, so a select with a default took the default and one without it deadlocked.
private static IChannel selectChannel(IChannel channel, System.Type elem) {
    if (!GoReflect.HasGoName(channel.GetType())) {
        return channel;
    }
    // AOT-CONSTRUCT: type-only -- the wrapper holds a field of this very channel type, so compiled code constructs it
    if (GoReflect.TryConvertTo(channel, typeof(channel<>).MakeGenericType(GoReflect.StoredTypeOf(elem)), out object? plain) && plain is IChannel core) {
        return core;
    }
    throw panic("reflect.Select: channel of type " + GoReflect.GoTypeName(channel.GetType()) + " cannot be selected on");
}

public static (nint chosen, Value recv, bool recvOK) Select(slice<SelectCase> cases) {
    if (len(cases) > 65536) {
        throw panic("reflect.Select: too many cases (max 65536)");
    }
    // Non-default cases, in case order, as parallel arrays for GoReflect.RunSelect; opToCase maps a
    // returned op index back to the original case index, and recvElem carries a receive case's
    // element type for building the result Value. A nil-channel case still occupies an op slot
    // (channel null → never-ready), matching Go's "treat invalid cases as blocking forever".
    var channels = new System.Collections.Generic.List<IChannel?>();
    var isSend = new System.Collections.Generic.List<bool>();
    var sendValues = new System.Collections.Generic.List<object?>();
    var recvElem = new System.Collections.Generic.List<System.Type?>();
    var opToCase = new System.Collections.Generic.List<nint>();
    bool haveDefault = false;
    nint defaultCase = -1;

    for (nint i = 0; i < len(cases); i++) {
        SelectCase c = cases[i];
        var dir = c.Dir;
        if (dir == SelectDefault) {
            if (haveDefault) {
                throw panic("reflect.Select: multiple default cases");
            }
            haveDefault = true;
            defaultCase = i;
            if (c.Chan.IsValid()) {
                throw panic("reflect.Select: default case has Chan value");
            }
            if (c.Send.IsValid()) {
                throw panic("reflect.Select: default case has Send value");
            }
        } else if (dir == SelectSend) {
            var ch = c.Chan;
            if (!ch.IsValid()) {
                // A nil channel: a blocking-forever case, no further validation (Go continues here).
                channels.Add(null); isSend.Add(true); sendValues.Add(null); recvElem.Add(null); opToCase.Add(i);
                continue;
            }
            // package-level reflect.Select: Go's climb answers "unknown method" (measured).
            ch.mustBe(Chan, "");
            ch.mustBeExported("");
            if ((ChanDir)(((ChanDir)(nint)ch.typ().ChanDir()) & SendDir) == 0) {
                throw panic("reflect.Select: SendDir case using recv-only channel");
            }
            var v = c.Send;
            if (!v.IsValid()) {
                throw panic("reflect.Select: SendDir case missing Send value");
            }
            v.mustBeExported("");
            System.Type? elem = chanElementType(ch);
            if (ch.live is not IChannel sch || elem is null) {
                throw panic(Ꮡ(new ValueError("reflect.Select", ch.kind())));
            }
            if (!marshalIntoSlot(v, elem, out object? sent)) {
                throw panic("reflect.Select: value of type " + sourceTypeName(v) +
                            " is not assignable to type " + GoReflect.GoTypeName(elem));
            }
            channels.Add(selectChannel(sch, elem)); isSend.Add(true); sendValues.Add(sent); recvElem.Add(null); opToCase.Add(i);
        } else if (dir == SelectRecv) {
            if (c.Send.IsValid()) {
                throw panic("reflect.Select: RecvDir case has Send value");
            }
            var ch = c.Chan;
            if (!ch.IsValid()) {
                channels.Add(null); isSend.Add(false); sendValues.Add(null); recvElem.Add(null); opToCase.Add(i);
                continue;
            }
            // package-level reflect.Select: Go's climb answers "unknown method" (measured).
            ch.mustBe(Chan, "");
            ch.mustBeExported("");
            if ((ChanDir)(((ChanDir)(nint)ch.typ().ChanDir()) & RecvDir) == 0) {
                throw panic("reflect.Select: RecvDir case using send-only channel");
            }
            System.Type? elem = chanElementType(ch);
            if (ch.live is not IChannel rch || elem is null) {
                throw panic(Ꮡ(new ValueError("reflect.Select", ch.kind())));
            }
            channels.Add(selectChannel(rch, elem)); isSend.Add(false); sendValues.Add(null); recvElem.Add(elem); opToCase.Add(i);
        } else {
            throw panic("reflect.Select: invalid Dir");
        }
    }

    var (opWinner, recvValue, recvOk) = GoReflect.RunSelect(channels.ToArray(), isSend.ToArray(), sendValues.ToArray(), haveDefault);
    if (opWinner < 0) {
        // A default fired (only reachable when haveDefault): the chosen case is the default, and a
        // default carries no received value.
        return (defaultCase, new Value(nil), false);
    }
    nint chosen = opToCase[(int)opWinner];
    // A receive win builds the result Value from the channel's element type — a closed-and-drained
    // receive delivers the element's zero (RunSelect returns null there, ok=false), fabricated
    // through the one zero-builder so IsZero()/Interface() agree with reflect.Zero of the same type.
    // An array element takes its lengths from the channel's type.
    if (recvElem[(int)opWinner] is {} elemType) {
        nint[]? dims = arrayDimsOfReflectType(cases[chosen].Chan.Type());
        object? boxed = recvOk ? recvValue : GoReflect.ZeroValueOf(elemType, dims);
        return (chosen, withoutChanDir(makeTypedValue(boxed, elemType, dims, (flag)0)), recvOk);
    }
    return (chosen, new Value(nil), false);
}

} partial class reflectᴛValue {

// recv receives from a channel Value, blocking unless nb. It reports Go's (value, ok) pair, where
// a not-selected non-blocking receive answers the INVALID zero Value, exactly as the auto form did.
internal static (Value val, bool ok) recv(this Value v, bool nb) {
    if (((ChanDir)(((ChanDir)(nint)v.typ_.ChanDir()) & RecvDir)) == 0) {
        throw panic("reflect: recv on send-only channel");
    }
    System.Type? elem = chanElementType(v);
    if (v.live is not IChannel ch || elem is null) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Recv", v.kind())));
    }
    if (!ch.ChanRecv(out object received, out bool ok, !nb)) {
        return (new Value(nil), false);
    }
    // A closed-and-drained receive yields the ELEMENT's zero, which the channel reports as its own
    // default — null for a reference element, where Go's zero is a typed nil. Fabricating it here
    // through the one zero-builder the bridge uses everywhere keeps `x.IsZero()`/`x.Interface()` on
    // a closed channel's value agreeing with reflect.Zero of the same type. An array element takes its lengths
    // from the channel's type.
    nint[]? dims = arrayDimsOfReflectType(v.Type());
    object? boxed = ok ? received : GoReflect.ZeroValueOf(elem, dims);
    return (withoutChanDir(makeTypedValue(boxed, elem, dims, (flag)0)), ok);
}

// send sends x on a channel Value, blocking unless nb. x is assigned to the channel's element type
// first (Go's assignability rule, same context string Go uses), so a named element or an interface
// element boxes exactly as an ordinary send would.
internal static bool /*selected*/ send(this Value v, Value xʗp, bool nb) {
    if (((ChanDir)(((ChanDir)(nint)v.typ_.ChanDir()) & SendDir)) == 0) {
        throw panic("reflect: send on recv-only channel");
    }
    Value x = xʗp;
    x.mustBeExported(nb ? "TrySend" : "Send");
    System.Type? elem = chanElementType(v);
    if (v.live is not IChannel ch || elem is null) {
        throw panic(Ꮡ(new ValueError("reflect.Value.Send", v.kind())));
    }
    // Go's assignTo, with its message and without its Value: the sent element is the MANAGED value
    // the channel's element slot holds, marshalled by the one rule Value.Call's arguments use.
    if (!marshalIntoSlot(x, elem, out object? sent)) {
        throw panic("reflect.Value.Send: value of type " + sourceTypeName(x) +
                    " is not assignable to type " + GoReflect.GoTypeName(elem));
    }
    return ch.ChanSend(sent!, !nb);
}

} partial class reflect_package {

// chanElementType is the type of a channel Value's elements. The direction of a channel among them, chan (<-chan int), stands beside the
// channel's own (GoReflect.ChanDirections.cs).
internal static System.Type? chanElementType(Value ch) {
    if (ch.typ_ == nil || GoReflect.DescribedElementType(ch.typ_.Value.sysType) is not { } elem) {
        return null;
    }
    return ch.typ_.Value.chanDirChain is { Length: > 1 } chain ? GoReflect.StateChanDirections(elem, chain[1..], null, null) : elem;
}

// ==== type IDENTITY: haveIdenticalUnderlyingType, arm for arm over answerable accessors ====
//
// THE seat of Go's type-identity relation: `ConvertibleTo` reaches it through convertOp,
// `AssignableTo` through directlyAssignable, and Value.assignTo/Convert through both. Go's body is
// a switch on kind, and five of its eight arms already worked here — the scalar arm needs nothing,
// and Array/Map/Pointer/Slice recurse through Elem()/Key()/Len(), which internal/abi synthesizes
// from the descriptor's carried System.Type.
//
// The other three reached their operands by the PREFIX-DOWNCAST idiom the rest of this bridge has
// already had to replace — `(*structType)(unsafe.Pointer(t))` and its funcType/interfaceType
// siblings — and there is nothing behind a ж<abi.Type> to downcast to. They did not fail loudly.
// They read ZERO of everything and returned TRUE:
//
//   * STRUCT — `len(t.Fields)` came back 0 for both operands, so the field loop never ran and any
//     two structs compared identical. Measured: `struct{B []byte; M map[string]int}` was reported
//     convertible to the same struct with `M map[string]int64`, AND to one whose second field is
//     merely RENAMED, AND to one with a different field COUNT.
//   * FUNC — the same, through InCount/OutCount: any two func types compared identical.
//   * INTERFACE — Go's own arm answers true only when BOTH sides have zero methods; reading zero
//     methods off both made every interface pair identical.
//
// A false positive in an identity relation is the most dangerous shape this board tracks, because
// every caller reads it as permission. It was already live through ConvertibleTo, and retiring the
// AssignableTo hand-own would have widened it to assignment — which is why the sequence recorded
// on the board fixes these arms in the SAME change, not after it.
//
// The struct arm is bridged at the REFLECT level rather than in internal/abi on purpose. abi's
// synthesized StructType() deliberately leaves StructField.Name the zero ΔName — a ΔName is a
// pointer into the linker's name blob and every reader walks it with raw-address arithmetic — so
// the field NAMES and TAGS Go's identity walk compares are not there to be had one layer down.
// reflect already owns the named-field projection (rtype.Field, over GoReflect.GoFields), and this
// walk reads the SAME projection, so the fields a type hands out and the fields its identity is
// decided by cannot disagree.
internal static bool haveIdenticalUnderlyingType(ж<abi.Type> ᏑT, ж<abi.Type> ᏑV, bool cmpTags) {
    if (ᏑT == ᏑV) {
        return true;
    }
    if (ᏑT == nil || ᏑV == nil) {
        return false;
    }
    ref var T = ref ᏑT.DerefOrNull();
    ref var V = ref ᏑV.DerefOrNull();
    // One that generic code made says less than one that the program writes (golib's GoReflect.SharedTypes.cs).
    if (typesMeet(ᏑT, ᏑV)) {
        return true;
    }
    // The internal/abi accessors are called in QUALIFIED STATIC form throughout this walk
    // (`abi.Elem(x)`, not `x.Elem()`). Extension-method lookup searches the file's enclosing
    // namespaces, and `go.@internal` is a CHILD of this file's `go`, not a parent — so an
    // unqualified call binds to reflect_package's own same-named extension over ж<rtype> and
    // fails to compile. internal/abi's own type_impl.cs can use the instance form because it
    // lives in that namespace; this file cannot.
    Kind kind = ((Kind)(nuint)(uint8)T.Kind());
    if (kind != ((Kind)(nuint)(uint8)V.Kind())) {
        return false;
    }
    // Non-composite types of equal kind have the same underlying type (the predefined instance).
    if (Bool <= kind && kind <= Complex128 || kind == String || kind == UnsafePointer) {
        return true;
    }
    // Composite types — Go's switch, in Go's order.
    var exprᴛ1 = kind;
    if (exprᴛ1 == Array) {
        return ᏑT.Len() == ᏑV.Len() && haveIdenticalPart(ᏑT.Elem(), ᏑV.Elem(), cmpTags);
    }
    if (exprᴛ1 == Chan) {
        return ᏑT.ChanDir() == ᏑV.ChanDir() && haveIdenticalType(ᏑT.Elem(), ᏑV.Elem(), cmpTags);
    }
    if (exprᴛ1 == Func) {
        return haveIdenticalFuncShape(ᏑT, ᏑV, cmpTags);
    }
    if (exprᴛ1 == Interface) {
        return isEmptyGoInterface(T.sysType) && isEmptyGoInterface(V.sysType);
    }
    if (exprᴛ1 == Map) {
        return haveIdenticalPart(ᏑT.Key(), ᏑV.Key(), cmpTags) && haveIdenticalPart(ᏑT.Elem(), ᏑV.Elem(), cmpTags);
    }
    if (exprᴛ1 == Slice) {
        return haveIdenticalPart(ᏑT.Elem(), ᏑV.Elem(), cmpTags);
    }
    if (exprᴛ1 == Pointer) {
        return haveIdenticalType(ᏑT.Elem(), ᏑV.Elem(), cmpTags);
    }
    if (exprᴛ1 == Struct) {
        return haveIdenticalStructShape(ᏑT, ᏑV, cmpTags);
    }
    return false;
}

// isEmptyGoInterface answers Go's `len(interfaceType.Methods) == 0` for a managed interface type.
// Go's `any`/`interface{}` is emitted as `object`, which is the only interface type this bridge
// can prove methodless, and with it `type Any interface{}`, whose carrier says that `object` stores it:
// a DEFINED empty interface with a managed type of its own is answered false, i.e. NOT identical. That is the conservative direction on purpose — a false negative in
// an identity relation degrades a caller to "this needs a conversion", while a false positive
// hands it a silent wrong assignment. (No measured consumer compares two distinct empty interface
// types; the assignability of a concrete value TO `any` does not come through here at all, it
// comes through implements().)
private static bool isEmptyGoInterface(System.Type? st) {
    return st is not null && GoReflect.StoredTypeOf(st) == typeof(object);
}

// haveIdenticalFuncShape compares two func types by the parameter and result types the delegate's
// Invoke signature carries (GoReflect.TryFuncShape — the SAME shape rtype.NumIn/In/NumOut/Out
// read), plus variadicity, which Go carries in the top bit of the descriptor's OutCount and
// therefore compares as part of the same count check. A parameter's ARRAY DIMS ride the
// descriptor's funcParamDims cargo, so `func([32]byte) bool` and `func([64]byte) bool` — ONE
// managed delegate type — stay distinguishable exactly where a source knew the lengths.
private static bool haveIdenticalFuncShape(ж<abi.Type> ᏑT, ж<abi.Type> ᏑV, bool cmpTags) {
    System.Type? ts = ᏑT.Value.sysType;
    System.Type? vs = ᏑV.Value.sysType;
    if (ts is null || vs is null ||
        !GoReflect.TryDescribedFuncShape(ts, out System.Type[]? tin, out System.Type[]? tout, out bool tVariadic) ||
        !GoReflect.TryDescribedFuncShape(vs, out System.Type[]? vin, out System.Type[]? vout, out bool vVariadic)) {
        return false;
    }
    if (tin!.Length != vin!.Length || tout!.Length != vout!.Length || tVariadic != vVariadic) {
        return false;
    }
    nint[]?[]? tParamDims = ᏑT.Value.funcParamDims;
    nint[]?[]? vParamDims = ᏑV.Value.funcParamDims;
    // A position's channel DIRECTION rides the func's direction cargo, so `func(<-chan int)` and
    // `func(chan int)` — ONE managed delegate type — compare as the distinct types they are.
    for (int i = 0; i < tin.Length; i++) {
        var tp = exactPart(ᏑT, abi.synthType(tin[i], funcParamDimsAt(tParamDims, i), null, abi.funcChanDirAt(ᏑT.Value.funcInChanDirs, i)));
        var vp = exactPart(ᏑV, abi.synthType(vin[i], funcParamDimsAt(vParamDims, i), null, abi.funcChanDirAt(ᏑV.Value.funcInChanDirs, i)));
        if (!haveIdenticalPart(tp, vp, cmpTags)) {
            return false;
        }
    }
    for (int i = 0; i < tout.Length; i++) {
        var tr = exactPart(ᏑT, abi.synthType(tout[i], null, null, abi.funcChanDirAt(ᏑT.Value.funcOutChanDirs, i)));
        var vr = exactPart(ᏑV, abi.synthType(vout[i], null, null, abi.funcChanDirAt(ᏑV.Value.funcOutChanDirs, i)));
        if (!haveIdenticalPart(tr, vr, cmpTags)) {
            return false;
        }
    }
    return true;
}

private static ж<abi.Type> exactPart(ж<abi.Type> Ꮡof, ж<abi.Type> Ꮡpart) => Ꮡof.Value.exact ? abi.Exactly(Ꮡpart) : Ꮡpart;

private static nint[]? funcParamDimsAt(nint[]?[]? paramDims, int i) {
    return paramDims is not null && i < paramDims.Length ? paramDims[i] : null;
}

// haveIdenticalStructShape is Go's field loop over GoReflect.GoFields — the projection rtype.Field
// and the value side already read, so a struct's identity and the fields it hands out are decided
// by one walk. Every clause Go compares is compared here: field COUNT, the struct's PkgPath, and
// per field the NAME, the TYPE, the TAG (only when cmpTags — the single place assignability and
// convertibility diverge, which is why the projection has to carry tags at all), the OFFSET and
// EMBEDDEDNESS (`struct{T}` is not `struct{T T}`, and nothing else separates them: an embed's Go
// field name IS its type name).
//
// The offsets are compared only when BOTH sides can compute a layout. A struct holding a field of
// unknowable Go size has no truthful offset table at all — the same condition under which abi's
// StructType() answers Go's nil — and in that state the comparison is not weakened in any way that
// matters: identical field names, types and order determine identical offsets by construction, so
// Go compares them defensively rather than decisively.
private static bool haveIdenticalStructShape(ж<abi.Type> ᏑT, ж<abi.Type> ᏑV, bool cmpTags) {
    System.Type? ts = ᏑT.Value.sysType;
    System.Type? vs = ᏑV.Value.sysType;
    if (ts is null || vs is null) {
        return false;
    }
    GoReflect.GoFieldInfo[] tFields = GoReflect.GoFields(ts);
    GoReflect.GoFieldInfo[] vFields = GoReflect.GoFields(vs);
    if (tFields.Length != vFields.Length) {
        return false;
    }
    if (structTypePkgPath(ts, tFields) != structTypePkgPath(vs, vFields)) {
        return false;
    }
    nint[]? tOffsets = GoReflect.GoFieldOffsets(ts);
    nint[]? vOffsets = GoReflect.GoFieldOffsets(vs);
    bool compareOffsets = tOffsets is not null && vOffsets is not null;
    for (int i = 0; i < tFields.Length; i++) {
        GoReflect.GoFieldInfo tf = tFields[i];
        GoReflect.GoFieldInfo vf = vFields[i];
        if (tf.Name != vf.Name || tf.Embedded != vf.Embedded) {
            return false;
        }
        if (cmpTags && tf.Tag != vf.Tag) {
            return false;
        }
        if (!haveIdenticalType(structFieldDescriptor(tf), structFieldDescriptor(vf), cmpTags)) {
            return false;
        }
        if (compareOffsets && tOffsets![i] != vOffsets![i]) {
            return false;
        }
    }
    return true;
}

// structTypePkgPath is Go's abi.StructType.PkgPath: the declaring package when the struct holds an
// unexported field, "" otherwise. It is what makes two structurally identical structs from
// DIFFERENT packages non-identical when either hides a field.
//
// The package is the one that DECLARED the field, read off the field exactly as rtype.Field's
// StructField.PkgPath is, never the owner type's. A defined type over a FOREIGN struct (`type
// customTime time.Time`) is a [GoType] wrapper declared in its own package, while the struct
// underlying it is time's: reading the wrapper's package made customTime and time.Time two
// "different" structs, so ConvertibleTo, CanConvert and Convert refused a conversion Go allows
// (testify's assert.Compare on a defined time type, "object should be comparable for type
// time.Time"). Identical to the owner for every non-wrapper struct.
private static @string structTypePkgPath(System.Type st, GoReflect.GoFieldInfo[] fields) {
    foreach (GoReflect.GoFieldInfo f in fields) {
        if (!f.Exported) {
            return (@string)GoReflect.GoPackagePath(f.DeclaringType ?? st);
        }
    }
    return "";
}

// structFieldDescriptor mints a field's descriptor exactly as abi's synthesizeStructType does, so
// the identity walk and the abi.StructType a caller can read are built from one rule.
private static ж<abi.Type> structFieldDescriptor(GoReflect.GoFieldInfo f) {
    nint kind = GoReflect.KindOf(f.Type);
    // An ARRAY field's dims come off the initializer the converter emitted, read from the declaring
    // struct's zero instance; a POINTER's, a MAP's, a SLICE's and a CHANNEL's come off the
    // [GoArrayDims] stamp, because a nil pointee, an absent map entry, an empty slice and an empty
    // channel all reveal nothing — and every one of those hops is ordinary at a DECODE target,
    // which is a struct nothing has populated yet.
    //
    // Slice and chan joined this list with the converter case that stamps them: without both, a
    // `[][6]uint8` field reached the bridge with no dims, keyed identically to `[][8]uint8`, and the
    // two interned as ONE canonical reflect.Type. See docs/phase4/DESIGN-descriptor-cargo.md.
    nint[]? dims = kind == GoReflect.Array || GoReflect.KindCarriesElementCargo((int)kind)
        ? f.ArrayDims
        : null;
    // A map's KEY dims are its own; a pointer's, a slice's, an array's and a channel's are the key of the first map their
    // element chain reaches, handed down by Elem() (the converter's field stamp; abi's synthesizeStructType twin).
    nint[]? keyDims = kind == GoReflect.Map || kind == GoReflect.Pointer || kind == GoReflect.Slice || kind == GoReflect.Array ||
        kind == GoReflect.Chan ? f.KeyDims : null;
    // A channel field carries its DIRECTION the same way an array field carries its length: off
    // the initializer the converter emitted, read from the declaring struct's zero instance.
    // Increment D: the cargo's CHAIN, not the scalar head, or a nested field type's inner
    // direction is lost exactly here: `struct{ x chan<- <-chan int }` rendered `chan<- chan int`
    // through this line while the converter had emitted the full chain into the initializer.
    GoChanDir[]? fieldChain = kind == GoReflect.Chan ? f.ChanCargo?.DirChain : null;
    if (kind == GoReflect.Chan) {
        dims ??= f.ChanCargo?.ElemDims;
    }
    // The DESCRIPTOR CARRIER, when the converter stamped one: this field's Go type is a DEFINED
    // type over a named interface, which the emission erased to a `using` alias, so f.Type is the
    // bare object/target interface and carries no Go name. Substituting the carrier changes only
    // what the DESCRIPTOR reports — the field's storage, offset and Kind are untouched, a carrier
    // being an interface exactly as the erased type is. This is the SAME substitution
    // abi.synthesizeStructType makes, and it has to be made in both places for the reason this
    // function's own header gives: the identity walk and the abi.StructType a caller reads are
    // built from ONE rule, and a carrier applied to only one of them would make two descriptors
    // for one field disagree about its name.
    return abi.synthType(f.DescriptorSelf ?? f.GoType, dims, null, fieldChain, keyDims);
}

// PointerTo returns the pointer type with element t — the managed ж<T> pointer form,
// canonical via toType (gob's implementsInterface probes reflect.PointerTo(typ) for every
// non-pointer user type).
public static Type PointerTo(Type t) {
    System.Type? st = elementSysTypeOf(t);
    if (st is null) {
        throw panic("reflect: PointerTo of non-synthesized type");
    }
    // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed PointerTo over a value-type struct nothing else instantiates
    return builtOver(abi.synthType(typeof(ж<>).MakeGenericType(st), arrayDimsOfReflectType(t), null, null, keyDimsOfReflectType(t)), t);
}

// PtrTo is the deprecated spelling of PointerTo. (The auto form already delegates; kept auto.)

// ArrayOf returns the array type with the given length and element type — PointerTo's sibling, the
// other run-time TYPE CONSTRUCTOR, and the one that failed one step earlier. Before Go's own body
// assembles its arrayType record (Str/Hash/GCData/PtrBytes/Equal, and a SliceOf for the record's
// Slice field) it looks the type up by NAME through typesByString → typelinks(), the linker-built
// type table, which has no managed form and is a NotImplementedException stub. So every call threw
// whatever it was asked for — encoding/gob's TestIgnoreDepthLimit reports it as an infrastructure
// error rather than a failure — and the throw is unrelated to what the caller wanted: it is the
// reconstruction of a LINKER record, which this bridge never needs.
//
// golib's array<T> IS the array type. The one part of a Go array type the managed emission cannot
// hold is its LENGTH (C# has no const generic parameter for the 4 in [4]byte), and that is exactly
// what the descriptor's dims cargo already carries for every declared array. So the whole
// construction is the (managed type, dims) pair abi.TypeOf reaches from a live [n]T value, and
// interning does the rest: ArrayOf(3, TypeOf(byte)) and TypeOf([3]byte{}) intern to the SAME
// canonical reflect.Type by identity (canonType keys on the managed type PLUS the dims rendering),
// so Len/Elem/Size/Align/String/New/Zero all answer from one descriptor rather than agreeing by
// coincidence. Guarded by the ReflectArrayOf behavioral test, whose every row is that identity.
//
// The dims COMPOSE — this array's length, then whatever the element's descriptor already carried —
// and that is not a nested-array special case. The slot means "what Elem() hands down": an array
// consumes the head and passes the tail, while a pointer's or a map's dims pass through unshifted.
// So [n][3]byte and [n]*[3]int are both spelled [n, 3], and each accessor takes back its own share.
//
// What an array has NO slot to hand down is a channel's DIRECTION or a map KEY's dims: abi.Type.Elem
// descends those through a POINTER only, so [n]chan<- T describes [n]chan T here. That is the cargo
// model's shape rather than this function's — a DECLARED [n]chan<- T reads back exactly the same way
// today — so it is recorded, not worked around (the r39d rule: never invent what no source knows).
public static Type ArrayOf(nint length, Type elem) {
    if (length < 0) {
        throw panic("reflect: negative length passed to ArrayOf");
    }
    System.Type? st = elementSysTypeOf(elem);
    if (st is null) {
        throw panic("reflect: ArrayOf of non-synthesized type");
    }
    nint[]? elemDims = arrayDimsOfReflectType(elem);
    nint[] dims = new nint[1 + (elemDims is null ? 0 : elemDims.Length)];
    dims[0] = length;
    elemDims?.CopyTo(dims, 1);
    // Go's own address-space guard, over the size the bridge can know — TryGoSizeOf answers
    // derivability separately from the size (a dimension-less array is unknowable and no basis
    // for a panic), which is what keeps an element of 2^63 bytes and up a SIZE here rather than
    // the negative number the old signed answer made it, silently skipping this very check.
    if (GoReflect.TryGoSizeOf(st, elemDims, out nuint elemSize) && elemSize > 0 &&
        (nuint)length > nuint.MaxValue / elemSize) {
        throw panic("reflect.ArrayOf: array size would exceed virtual address space");
    }
    // AOT-CONSTRUCT: type-only -- COORD ruling 2026-12-09: the type builds under AOT (P5's probe reached the later New); that instance is its own site
    return builtOver(abi.synthType(typeof(array<>).MakeGenericType(st), dims), elem);
}

// SliceOf returns the slice type with element type t — the third run-time type constructor of the
// family and the cheapest of them, the PointerTo shape exactly: golib's slice<T> IS Go's slice type,
// so one MakeGenericType is the whole construction.
//
// It died in the same typesByString → typelinks() lookup ArrayOf's auto body died in, and was in
// fact reached FROM there — Go's arrayType record carries a Slice field, so the auto ArrayOf called
// SliceOf on its way to building one.
//
// The one decision here is what dims to hand the descriptor, and the answer is NONE. abi.TypeOf
// measures dims for an ARRAY value and a POINTER's pointee only, so a DECLARED []T descriptor
// carries null — and the identity that makes SliceOf(elem) and TypeOf([]T{}) one canonical
// reflect.Type is exactly the property gob's type maps stand on. Handing the element's dims through
// would break that identity and would not buy anything either: rtype.Elem's non-pointer, non-map arm
// CONSUMES the head of the dims vector, so a one-element vector hands down nothing. So
// SliceOf(ArrayOf(3, byte)) describes [][3]byte with its element's length unknown, which is exactly
// what a declared [][3]byte reads back today — the cargo model's residual (a slice type has no dims
// slot of its own), not this constructor's, and the r39d rule says record it rather than invent one.
public static Type SliceOf(Type t) {
    System.Type? st = elementSysTypeOf(t);
    if (st is null) {
        throw panic("reflect: SliceOf of non-synthesized type");
    }
    // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed SliceOf over a value-type struct nothing else instantiates
    return builtOver(abi.synthType(typeof(slice<>).MakeGenericType(st), arrayDimsOfReflectType(t), null, null, keyDimsOfReflectType(t)), t);
}

// ChanOf and MapOf are the LAST TWO type constructors still on the typelinks path, and they die
// exactly where PointerTo, ArrayOf and SliceOf died above: before Go's own body assembles the
// chanType/mapType record it looks the type up by NAME through typesByString → typelinks(), the
// linker-built table of every type in the binary, which has no managed form and is a
// NotImplementedException stub. Ten reflect rows reach that stub, nine of them through these two.
//
// Falling through to Go's own "Make a channel type" branch would not help, and that is worth
// stating because it is the tempting smaller fix: that branch reconstructs the record by
// REINTERPRETING a prototype's memory (`(channel<unsafe.Pointer>)(default!)` read back as a
// ж<chanType>), which is the same linker-record reconstruction this bridge never needs. golib's
// channel<T> and map<K,V> ARE the Go types, so the constructed type is composed the way its three
// siblings compose theirs.
//
// Note this is not a shortcut past the lookup: Go's own typesByString is documented to return
// nothing ("It may be empty"), and every caller is written to mint on that miss. The managed
// runtime simply misses always, because it has no ahead-of-time type table to hit.

// isBothNamedMismatch is the one-row assignment-caller predicate the unwrap-arm census produced:
// the exact case Go's assignment rule refuses that the shared marshalling helper (which is also the
// conversion path) admits — two DIFFERENT Go-NAMED types. It answers TRUE only there, so an
// identity pair, a named↔unnamed pair, and an interface destination all pass through to the helper
// unchanged. Kept deliberately narrow — no interface-satisfaction or conversion logic — because
// that breadth is exactly what made the bridge's Type.AssignableTo the wrong tool here.
internal static bool isBothNamedMismatch(System.Type srcType, System.Type dstType) {
    if (srcType == dstType || dstType.IsInterface) {
        return false;
    }
    return GoReflect.HasGoName(srcType) && GoReflect.HasGoName(dstType);
}

// Swapper returns a function that swaps the elements in the provided slice.
//
// Swapper panics if the provided interface is not a slice.
//
// The MIRROR of internal/reflectlite's hand-owned Swapper (swapper_impl.cs), one layer up, for the
// same root: Go's body reads the slice header through unsafe.Pointer and swaps flat memory by
// element size, and the auto form nil-dereferenced unpacking the eface (`~(ж<slice<T>>)(uintptr)
// (v.ptr)` on a bridge Value whose ptr is unused — TestSwapper died in `~`). Swapping through
// golib's non-generic ISlice indexer applies the slice window offset, so swaps land on the shared
// backing store exactly as Go's do — reflectlite's copy has carried sort.Slice on this since the
// first operational hit.
//
// The slice is read through ValueOf, as Go's body reads it, so a slice held behind an interface
// shell is the slice (makeReflectValue's unwrap), not the shell.
public static Action<nint, nint> Swapper(any Δslice) {
    if (ValueOf(Δslice).live is not ISlice s) {
        throw panic(Ꮡ(new ValueError("Swapper", ValueOf(Δslice).Kind())));
    }
    // Fast path for slices of size 0 and 1. Nothing to swap.
    switch (s.Length) {
    case 0: {
        return (nint _, nint _) => {
            throw panic("reflect: slice index out of range");
        };
    }
    case 1: {
        return (nint i, nint j) => {
            if (i != 0 || j != 0) {
                throw panic("reflect: slice index out of range");
            }
        };
    }}
    return (nint i, nint j) => {
        if (!s.IndexIsValid(i) || !s.IndexIsValid(j)) {
            throw panic("reflect: slice index out of range");
        }
        // In place, as Go's typedmemmove swap is: an element that is an array keeps its storage (golib's ReflectSwap).
        if (s is IGoReflectSlice elements && elements.ReflectSwap(i, j)) {
            return;
        }
        (s[i], s[j]) = (s[j], s[i]);
    };
}

// typelinks returns the linker's per-module type sections and the offsets of the types in them.
// There is no such table in a managed process — no ahead-of-time section holds the program's Go
// types — so the honest answer is the EMPTY one, and empty is a contract-legal answer rather than a
// stub's excuse: Go documents typesByString, its only real consumer, as returning a result that
// "may be empty (no known types with that string)", and every caller of that is written to MINT the
// type on the miss. The managed runtime simply misses always, which is exactly why the six type
// constructors above compose their types instead of looking them up.
//
// The auto form is a `NotImplementedException` stub, and a stub is a THROW where the contract
// permits an answer — ten reflect rows died on it. TestTypelinksSorted asserts the table is sorted
// and passes over an empty one because there is no pair to be out of order, which is the correct
// result and not a vacuous one: an empty sequence IS sorted.
internal static (slice<@unsafe.Pointer> sections, slice<slice<int32>> offset) typelinks() {
    return (default!, default!);
}

// FuncOf returns the function type with the given argument and result types — the SIXTH member of
// the family above, and the one that could not compose from an existing generic container. Go's own
// body assembles a funcType record behind a prototype it reads out of memory
// (`ifunc = (func())(nil)` reinterpreted as a ж<funcType>), so the auto form nil-dereferenced in `~`
// before doing anything else; a Go func value here IS a managed delegate, and there is no record.
//
// The composed delegate type is built to be exactly what GoReflect.TryFuncShape reads back, so
// NumIn/In/NumOut/Out/IsVariadic round-trip — the two are written as inverses and live together.
public static Type FuncOf(slice<Type> @in, slice<Type> @out, bool variadic) {
    // Go's own gate, and its exact text.
    if (variadic && (len(@in) == 0 || @in[len(@in) - 1].Kind() != Slice)) {
        throw panic("reflect.FuncOf: last arg of variadic func must be slice");
    }
    if (len(@in) + len(@out) > 128) {
        throw panic("reflect.FuncOf: too many arguments");
    }
    System.Type[] ins = new System.Type[len(@in)];
    for (nint i = 0; i < len(@in); i++) {
        ins[i] = elementSysTypeOf(@in[i]) ?? throw panic("reflect.FuncOf: non-synthesized argument type");
    }
    System.Type[] outs = new System.Type[len(@out)];
    for (nint i = 0; i < len(@out); i++) {
        outs[i] = elementSysTypeOf(@out[i]) ?? throw panic("reflect.FuncOf: non-synthesized result type");
    }
    System.Type ft;
    try {
        ft = GoReflect.MakeGoFuncType(ins, outs, variadic);
    } catch (Exception ex) {
        // A signature outside the Func<>/Action<> families fails LOUD rather than yielding a
        // delegate that would misdescribe it — the boundary MakeDelegateType already draws.
        throw panic("reflect.FuncOf: " + ex.Message);
    }
    // The cargo TypeOf reads off a declared func of this signature, composed from the given types so the two key one Go
    // type the same way: each argument's array dims (funcParamDims) and, in funcSig, each result's dims and each
    // func-typed position's own signature. Without it FuncOf([ArrayOf(4, int32)], …) was a dims-less func type unequal
    // to TypeOf of the matching declaration (COORD ruling 2026-12-06T21:45Z: ins and outs both).
    nint[]?[] inDims = new nint[]?[len(@in)];
    GoSigDims?[] inSigs = new GoSigDims?[len(@in)];
    nint[]?[] outDims = new nint[]?[len(@out)];
    GoSigDims?[] outSigs = new GoSigDims?[len(@out)];
    bool anyInDims = false;
    for (nint i = 0; i < len(@in); i++) {
        (inDims[i], inSigs[i]) = funcPositionCargo(@in[i]);
        anyInDims |= inDims[i] is not null;
    }
    for (nint i = 0; i < len(@out); i++) {
        (outDims[i], outSigs[i]) = funcPositionCargo(@out[i]);
    }
    return builtOver(abi.synthType(ft, null, anyInDims ? inDims : null, null, null, null, null, new GoSigDims(null, outDims, inSigs, outSigs)), [.. @in.ToSpan(), .. @out.ToSpan()]);
}

// funcPositionCargo is the cargo a func signature position of type t carries, by the converter's own rule for a
// parameter or a result (paramArrayDims and paramSigDims): an UNNAMED array's dims, or an unnamed pointer to one its
// pointee's; an UNNAMED func type's own signature. A named type states its own and carries nothing here.
private static (nint[]? dims, GoSigDims? sig) funcPositionCargo(Type t) {
    if (len(t.Name()) != 0) {
        return (null, null);
    }
    var (rt, ok) = t._<ж<rtype>>(ᐧ);
    if (!ok || rt == nil) {
        return (null, null);
    }
    Kind kind = t.Kind();
    if (kind == Array || kind == Pointer && t.Elem().Kind() == Array && len(t.Elem().Name()) == 0) {
        return (rt.Value.t.arrayDims, null);
    }
    if (kind == Func) {
        GoSigDims sig = new(rt.Value.t.funcParamDims, rt.Value.t.funcSig?.Outs, rt.Value.t.funcSig?.NestedIns, rt.Value.t.funcSig?.NestedOuts);
        return (null, sig.IsEmpty ? null : sig);
    }
    return (null, null);
}

// ChanOf returns the channel type with the given direction and element type.
public static Type ChanOf(ChanDir dir, Type t) {
    // Go validates the direction before anything else, and this is its exact text.
    if (dir != RecvDir && dir != SendDir && dir != BothDir) {
        throw panic("reflect.ChanOf: invalid dir");
    }
    System.Type? st = elementSysTypeOf(t);
    if (st is null) {
        throw panic("reflect: ChanOf of non-synthesized type");
    }
    // The direction rides the descriptor as cargo — GoChanDir maps onto abi's ChanDir with no
    // translation (Recv 1, Send 2, Both 3) — which is what rtype.ChanDir reads back out. Increment
    // 2b makes it a CHAIN: this direction is the head and the ELEMENT's own chain is the tail, so a
    // nested construction keeps every level's arrow. synthType normalizes (trailing Both trimmed,
    // all-Both absent), which is what keeps ChanOf(BothDir, T) keyed exactly as it was before 2b.
    GoChanDir head = (GoChanDir)(byte)(nint)dir;
    GoChanDir[]? elemChain = chanDirChainOfReflectType(t);
    GoChanDir[] chain = elemChain is { Length: > 0 } ? [head, .. elemChain] : [head];
    // AOT-CONSTRUCT: type-only -- COORD ruling 2026-12-09: the type builds under AOT (P5's probe reached the later MakeChan); that instance is its own site
    return builtOver(abi.synthType(typeof(channel<>).MakeGenericType(st), arrayDimsOfReflectType(t), null, chain, keyDimsOfReflectType(t)), t);
}

// MapOf returns the map type with the given key and element types.
public static Type MapOf(Type key, Type elem) {
    // Go's own gate FIRST, and its exact text: a key type with no equality cannot key a map. The
    // ORDER is load-bearing, not cosmetic — TestMapOf proves the panic with
    // `MapOf(TypeOf((func())(nil)), TypeOf(false))`, whose key type has no synthesized System.Type
    // to recover, so any check that needs one has to come after this or it reports the wrong panic
    // (and dereferencing the key's common() for its Equal, which is what Go does, is a nil
    // dereference here). Type.Comparable reads the descriptor's Equal — the same signal synthType
    // stamps from GoReflect.IsComparable — so this asks Go's question of Go's own authority.
    // A nil Type reaching here is NOT an invalid key type, and must not be reported as one — that
    // would turn a bridge gap into a passing test. It means reflect.TypeOf answered nil, which it
    // does for a TYPED-NIL FUNC: the converter emits `TypeOf((func())(nil))` as `TypeOf((Action)
    // (default!))`, a bare null, and abi.TypeOf's `a == default!` guard cannot see a type word
    // there. Go's interface carries the type word even when the func value is nil, which is what
    // golib's NilFuncValue exists to reproduce, and it is not being minted at that boxing site.
    // Named here rather than absorbed, so the panic points at the real root instead of a nil
    // dereference. TestMapOf's shouldPanic stays red until the emission carries the type.
    if (key == default! || elem == default!) {
        throw panic("reflect.MapOf: nil Type (reflect.TypeOf answered nil — typed-nil func boxed without its type word; see golib NilFuncValue)");
    }
    if (!key.Comparable()) {
        throw panic("reflect.MapOf: invalid key type " + key.String());
    }
    System.Type? kst = elementSysTypeOf(key);
    System.Type? est = elementSysTypeOf(elem);
    if (kst is null || est is null) {
        throw panic("reflect: MapOf of non-synthesized type");
    }
    // An ARRAY key carries its dimensions as keyDims — the cargo slot a map descriptor already
    // keeps, and what rtype.Key() hands back down.
    // AOT-CONSTRUCT: type-only -- COORD ruling 2026-12-09: the type builds under AOT (P5's probe reached the later MakeMap); that instance is its own site
    return builtOver(abi.synthType(typeof(map<,>).MakeGenericType(kst, est), arrayDimsOfReflectType(elem), null,
        GoChanDir.Unstamped, arrayDimsOfReflectType(key)), key, elem);
}

// StructOf returns the struct type containing fields — ArrayOf's sibling one order of magnitude up,
// and the one run-time type constructor with nothing to compose from. PointerTo and ArrayOf hand
// MakeGenericType an EXISTING managed type because ж<T> and array<T> ARE the Go type; a struct has
// no generic container to instantiate, so a real CLR value type is MINTED for each synthesized Go
// struct (golib's GoStructSynthesis, System.Reflection.Emit).
//
// The auto body dies where ArrayOf's does — typesByString → typelinks(), the linker-built type
// table, a NotImplementedException stub — and, as there, the throw is a red herring: everything
// past that lookup is Go's runtime reconstructing LINKER OUTPUT (structTypeFixedN prototypes, GC
// programs, resolveReflectName into the name blob, unsafe_New). reflect's own two callers of
// StructOf are themselves such reconstructions — a fake struct describing a func's argument frame
// (initFuncTypes), and `struct{S structType; U uncommonType; M [n]Method}` to get an rtype followed
// in memory by a method array — so this hand-own owes them nothing, and the census finds exactly one
// real consumer: encoding/gob's TestIgnoreDepthLimit.
//
// WHAT MAKES THIS HONEST rather than a second reflection path: once the CLR type exists, NOTHING
// downstream is new. abi.synthType describes it exactly as it describes a converted struct, and
// GoFields, structLayoutOf/GoFieldOffsets, structFieldOf, FieldAliasBox, ZeroValueOf,
// haveIdenticalUnderlyingType, GoTypeName and canonType all run unmodified — none of them asks
// where a System.Type came from. So gob's encoder walks a synthesized type through the SAME
// machinery every converted struct uses; there is no synthetic branch for a green row to prove
// instead of the bridge.
//
// Interning is the CONTRACT, not an optimization: gob keys `map[reflect.Type]gobType` and
// `enc.sent map[reflect.Type]typeId` on the result, so a fresh descriptor per call would make every
// recursion a cache miss and every mutually-recursive type an infinite regress. The shape key
// carries each field's dims/direction rendering from abi.descriptorDimsKey — the SAME renderer the
// descriptor and canonType intern on — because a System.Type alone cannot separate them: `[1]int`
// and `[2]int` are one array<nint>, and `chan<- T` and `chan T` are one channel<T>.
//
// The program's own type first: before minting, the intern asks programStructOfShape for a
// converter-lifted anonymous struct of the same shape, so `StructOf(f) == TypeOf(struct{F int}{})`
// is true here as in Go and a value StructOf builds asserts to the program's type (reflect's
// TestStructOf "type already in binary is found" and TestStructOfAnonymous). Only a shape the
// program does not declare is minted. `struct{}` is answered before either, by the managed form
// golib already declares (EmptyStruct IS Go's empty struct, and GoTypeName/HasGoName both
// special-case it).
//
// Also recorded: a directional-channel FIELD keeps its identity (the direction is in the shape key)
// but not its description — the minted field is a plain channel<T>, so Field(i).Type.ChanDir()
// answers BothDir. Carrying it is one more seeded field in a constructor that already exists; it is
// held for a ruling rather than taken here.
public static Type StructOf(slice<StructField> fields) {
    nint n = len(fields);
    if (n == 0) {
        return toType(abi.synthType(typeof(EmptyStruct)));
    }
    var synth = new GoSynthField[(int)n];
    @string pkgpath = ""u8;
    // Go's structOf accumulator, in Go's own three variables and Go's own width. `size` is a
    // uintptr there and must be unsigned here: a legal Go struct reaches 2^64-3, which is what
    // TestStructOfTooLarge builds out of two half-address-space arrays, and a signed accumulator
    // goes negative exactly where the four overflow guards below are supposed to fire.
    nuint size = 0;
    nuint typalign = 1;
    nuint lastzero = 0;
    var seen = new System.Collections.Generic.HashSet<string>(StringComparer.Ordinal);
    for (nint i = 0; i < n; i++) {
        StructField field = fields[i];
        string name = field.Name;
        // Go's own validations, in Go's own order and with Go's own messages (type.cs:2075-2081
        // and runtimeStructField at :2438).
        if (name.Length == 0) {
            throw panic("reflect.StructOf: field " + strconv.Itoa(i) + " has no name");
        }
        if (!isValidFieldName(field.Name)) {
            throw panic("reflect.StructOf: field " + strconv.Itoa(i) + " has invalid name");
        }
        if (field.Type == default!) {
            throw panic("reflect.StructOf: field " + strconv.Itoa(i) + " has no type");
        }
        if (field.Anonymous && field.PkgPath != ""u8) {
            throw panic("reflect.StructOf: field \"" + field.Name + "\" is anonymous but has PkgPath set");
        }
        if (field.IsExported()) {
            // Go's own best-effort misuse check: a lower-case (or blank) first byte with no PkgPath.
            char c = name[0];
            if (('a' <= c && c <= 'z') || c == '_') {
                throw panic("reflect.StructOf: field \"" + field.Name + "\" is unexported but missing PkgPath");
            }
        } else {
            // Go requires every unexported field of ONE StructOf call to share a single pkgpath,
            // which is what makes one package container per synthesized type the right granularity.
            if (pkgpath == ""u8) {
                pkgpath = field.PkgPath;
            } else if (pkgpath != field.PkgPath) {
                throw panic("reflect.Struct: fields with different PkgPath " + pkgpath + " and " + field.PkgPath);
            }
        }
        System.Type? ft = elementSysTypeOf(field.Type);
        if (ft is null) {
            throw panic("reflect.StructOf: field " + strconv.Itoa(i) + " has non-synthesized type");
        }
        if (field.Anonymous) {
            // Go rejects an embedded `**T` and `*interface{}` outright.
            if (field.Type.Kind() == Pointer) {
                var ek = field.Type.Elem().Kind();
                if (ek == Pointer || ek == Interface) {
                    throw panic("reflect.StructOf: illegal embedded field type " + field.Type.String());
                }
            }
            // Promoted methods of embedded fields are the documented gap in Go's OWN StructOf, and
            // the way Go reaches even its partial support is the uncommonType layout trick this
            // hand-own replaces (an rtype followed in memory by a method array). So the boundary is
            // a loud panic, with Go's exact message wherever Go's own condition matches.
            // Go SUPPORTS the shapes below that are not refused here — a first-and-only embed with
            // methods, and an embedded INTERFACE — so the blanket panic that used to sit at the end
            // of this block is gone. The method set those shapes need is emitted onto the minted
            // type by GoStructSynthesis as real methods, which is what lets an interface assertion
            // bind through AdapterBinder exactly as it does for a converted type.
            //
            // Go phrases these over `ft.Uncommon() != nil` — "does the type declare ANY method" —
            // and the two arms inside it are gated DIFFERENTLY (type.go:2465-2470). Both
            // distinctions are load-bearing for TestStructOfWithInterface's four-entry table.
            if (GoReflect.GoHasAnyMethods(ft)) {
                // The not-first-field refusal asks `unt.Mcount > 0`, the METHOD SET — so an embedded
                // value whose methods all take a pointer receiver (StructIPtr, the table's
                // `impl: false` entry) does NOT panic here; it simply fails to implement, which is
                // what that entry asserts.
                if (i > 0 && GoReflect.GoMethodCount(ft) > 0) {
                    throw panic("reflect: embedded type with methods not implemented if type is not first field");
                }
                // For a POINTER embed Go refuses any second field; for a non-pointer it refuses only
                // when the type is pointer-shaped (`ft.IsDirectIface()`, a TFlag bit since Go 1.26),
                // because an interface then holds a pointer to the struct rather than a copy of it.
                // SettablePointer is exactly that case and its method set is EMPTY, which is why the
                // outer gate cannot be a method-count test.
                if (n > 1 && (field.Type.Kind() == Pointer || GoReflect.GoIsDirectIface(ft))) {
                    throw panic(field.Type.Kind() == Pointer
                        ? "reflect: embedded type with methods not implemented if there is more than one field"
                        : "reflect: embedded type with methods not implemented for non-pointer type");
                }
            }
        }
        if (!seen.Add(name) && name != "_") {
            throw panic("reflect.StructOf: duplicate field " + field.Name);
        }
        nint[]? dims = arrayDimsOfReflectType(field.Type);
        nint[]? keyDims = keyDimsOfReflectType(field.Type);
        // Go's address-space guards, all FOUR of them and in Go's order (type.go's structOf):
        //
        //     offset := align(size, uintptr(ft.Align_)); if offset < size { panic(...) }
        //     size = offset + ft.Size_;                  if size < offset { panic(...) }
        //     ... size++ for a trailing zero-sized field, and align(size, typalign) at the end,
        //         each with its own wrap test
        //
        // They are wraparound tests on an UNSIGNED accumulator, which is why the width above is
        // nuint. TryGoSizeOf answers derivability separately from the size, so a dimension-less
        // array is still "no basis for a panic" while a 2^63-and-up field is a real size rather
        // than a negative number the old `fieldSize > 0` gate silently skipped.
        if (GoReflect.TryGoSizeOf(ft, GoReflect.KindOf(ft) == GoReflect.Array ? dims : null, out nuint fieldSize)) {
            nuint fieldAlign = (nuint)GoReflect.GoAlignOf(ft);
            if (fieldAlign == 0) {
                fieldAlign = 1;
            }
            nuint offset = (size + fieldAlign - 1) / fieldAlign * fieldAlign;
            if (offset < size) {
                throw panic("reflect.StructOf: struct size would exceed virtual address space");
            }
            if (fieldAlign > typalign) {
                typalign = fieldAlign;
            }
            size = offset + fieldSize;
            if (size < offset) {
                throw panic("reflect.StructOf: struct size would exceed virtual address space");
            }
            if (fieldSize == 0) {
                lastzero = size;
            }
        }
        synth[(int)i] = synthFieldOf(field, ft);
    }
    // Go's trailing byte for a non-zero struct ending in a zero-sized field, so that a pointer
    // past the last field cannot escape the object -- and its own wrap test, which is the third
    // of the four cases the test exercises.
    if (size > 0 && lastzero == size) {
        size++;
        if (size == 0) {
            throw panic("reflect.StructOf: struct size would exceed virtual address space");
        }
    }

    // And the whole struct's own alignment, the fourth.
    nuint aligned = (size + typalign - 1) / typalign * typalign;
    if (aligned < size) {
        throw panic("reflect.StructOf: struct size would exceed virtual address space");
    }

    return toType(abi.synthType(GoStructSynthesis.SynthesizeStructType(synth, pkgpath, programStructOfShape)));
}

// The program's own unnamed struct types, by shape: Go's StructOf answers the binary's type when the program declares
// one with the same fields (typesByString over typelinks), so `StructOf([F int]) == TypeOf(struct{ F int }{})` and a
// value built from it asserts to `struct{ F int }`. A converter-lifted anonymous struct is a value type marked
// [GoType("dyn")] with no [GoLocalName], the same test GoReflect.HasGoName answers "unnamed" on. Each one is described
// through the same reflect machinery as any struct and its shape key computed from the same field rendering StructOf
// applies to its argument (synthFieldOf), so the two keys agree exactly when Go's two types are identical.
//
// The index is built lazily, only on a StructOf call that misses the intern, and at most once per loaded assembly
// that references golib; an assembly loaded later is indexed at the next miss. Before indexing, loadProgramClosure loads
// every assembly that a loaded golib-referencing assembly references, transitively: go2cs loads an imported package's
// assembly at startup only when the package initializes something, so a package with no init and no variables loads
// when the JIT first compiles a method that calls into it, which can be after StructOf has answered (the
// ReflectStructOfLateAssembly behavioral test). Loading an assembly runs none of its code, so it runs no module
// initializer and Go's init order is unchanged; the assemblies only this walk loads belong to packages with no init.
// Framework assemblies (System*, Microsoft*, netstandard, mscorlib) never reference golib and are not loaded for it.
// Under Native AOT the program is one image whose assemblies are all loaded, so the walk finds nothing to load. A
// converted package's init functions and variable initializers run from its importer's initialization chain (ᴛᴛinit),
// not from a module initializer, so loading an assembly or describing a lift runs none of them. The
// ReflectStructOfLateAssembly test calls StructOf from one package's init for a type only a later-initialized package
// declares, and the two inits print in Go's order.
//
// Where the program lifts one shape twice (in two packages, the board's cross-context lift split), the ordinal-least
// assembly-qualified name is taken, so the answer does not depend on load order; == between the two lifts already
// splits.
//
// Trimming and Native AOT: the index roots nothing new. It holds System.Type values of types the program compiled,
// never an instance, for the life of the process as every Type-keyed cache in this bridge does, and it adds no
// reflection requirement a trimmer must keep. A lift the trimmer removed is not returned by GetTypes, so it is not a
// candidate: no value of that type exists, and minting is the correct answer. A lift kept without its [GoType]
// metadata is answered as before this lookup existed, with a mint. Where assembly references are not available
// (Native AOT), the assembly is scanned rather than skipped.
private static readonly object s_programStructsLock = new();
private static readonly System.Collections.Generic.Dictionary<string, System.Type> s_programStructs = new(StringComparer.Ordinal);
private static readonly System.Collections.Generic.HashSet<System.Reflection.Assembly> s_programStructsIndexed = [];
private static readonly System.Collections.Generic.HashSet<System.Reflection.Assembly> s_programStructsWalked = [];
// An assembly whose types could not be listed at all, with the reason; it is not retried.
private static readonly System.Collections.Generic.Dictionary<System.Reflection.Assembly, string> s_programStructsFailed = [];

private static System.Type? programStructOfShape(string shape) {
    lock (s_programStructsLock) {
        System.Reflection.Assembly golib = typeof(GoStructSynthesis).Assembly;
        string? golibName = golib.GetName().Name;
        loadProgramClosure(golib, golibName);
        foreach (System.Reflection.Assembly assembly in AppDomain.CurrentDomain.GetAssemblies()) {
            if (assembly.IsDynamic || s_programStructsIndexed.Contains(assembly) || s_programStructsFailed.ContainsKey(assembly)) {
                continue;
            }
            if (assembly != golib && !referencesGolib(assembly, golibName)) {
                s_programStructsIndexed.Add(assembly);
                continue;
            }
            System.Type?[] types;
            try {
                types = assembly.GetTypes();
            } catch (ReflectionTypeLoadException e) {
                types = e.Types;
            } catch (Exception e) {
                s_programStructsFailed[assembly] = e.GetType().Name + ": " + e.Message;
                continue;
            }
            foreach (System.Type? candidate in types) {
                // A type whose metadata does not load (an attribute, a field type) is not a candidate; it never takes
                // the rest of its assembly, or StructOf, down with it.
                try {
                    if (candidate is null || !candidate.IsValueType || candidate.IsGenericType || candidate == typeof(EmptyStruct) ||
                        candidate.GetCustomAttribute<GoTypeAttribute>(false) is not { Definition: "dyn" } || GoReflect.HasGoName(candidate)) {
                        continue;
                    }
                } catch (Exception) {
                    continue;
                }
                string? key = programStructShapeKey(candidate);
                if (key is null) {
                    continue;
                }
                if (!s_programStructs.TryGetValue(key, out System.Type? held) ||
                    string.CompareOrdinal(candidate.AssemblyQualifiedName, held.AssemblyQualifiedName) < 0) {
                    s_programStructs[key] = candidate;
                }
            }
            s_programStructsIndexed.Add(assembly);
        }
        return s_programStructs.TryGetValue(shape, out System.Type? declared) ? declared : null;
    }
}

// Loads the references of every loaded assembly that is golib or references it, transitively, so a lift in a package
// whose code has not run yet is indexed (see programStructOfShape). Each assembly is walked once. A reference that does
// not load, or an assembly whose references are not available (Native AOT, where the program is one image), is skipped.
private static void loadProgramClosure(System.Reflection.Assembly golib, string? golibName) {
    var pending = new System.Collections.Generic.Stack<System.Reflection.Assembly>(AppDomain.CurrentDomain.GetAssemblies());
    while (pending.Count > 0) {
        System.Reflection.Assembly assembly = pending.Pop();
        if (assembly.IsDynamic || !s_programStructsWalked.Add(assembly)) {
            continue;
        }
        System.Reflection.AssemblyName[] references;
        try {
            references = assembly.GetReferencedAssemblies();
        } catch (Exception) {
            continue;
        }
        if (assembly != golib && System.Array.FindIndex(references, name => name.Name == golibName) < 0) {
            continue;
        }
        foreach (System.Reflection.AssemblyName reference in references) {
            if (isFrameworkAssemblyName(reference.Name)) {
                continue;
            }
            try {
                pending.Push(System.Reflection.Assembly.Load(reference));
            } catch (Exception) {
            }
        }
    }
}

private static bool isFrameworkAssemblyName(string? name) =>
    name is null || name is "System" or "mscorlib" or "netstandard" ||
    name.StartsWith("System.", StringComparison.Ordinal) || name.StartsWith("Microsoft.", StringComparison.Ordinal);

private static bool referencesGolib(System.Reflection.Assembly assembly, string? golibName) {
    try {
        return System.Array.FindIndex(assembly.GetReferencedAssemblies(), name => name.Name == golibName) >= 0;
    } catch (Exception) {
        return true;
    }
}

// A lifted struct's shape key, or null when it cannot be described as a StructOf argument could (no fields, a field
// whose type has no synthesized form) or the description throws: such a type is simply not a candidate.
private static string? programStructShapeKey(System.Type lifted) {
    try {
        Type rt = toType(abi.synthType(lifted));
        nint n = rt.NumField();
        if (n == 0) {
            return null;
        }
        var synth = new GoSynthField[(int)n];
        @string pkgpath = ""u8;
        for (nint i = 0; i < n; i++) {
            StructField field = rt.Field((nint)i);
            if (!field.IsExported() && pkgpath == ""u8) {
                pkgpath = field.PkgPath;
            }
            System.Type? ft = elementSysTypeOf(field.Type);
            if (ft is null) {
                return null;
            }
            synth[(int)i] = synthFieldOf(field, ft);
        }
        return GoStructSynthesis.ShapeKey(synth, pkgpath);
    } catch (Exception) {
        return null;
    }
}

// One field as GoStructSynthesis keys and mints it. The dims rendering comes from abi.descriptorDimsKey and is not
// restated, so a shape key and the descriptor it stands for can never separate the same two types differently.
private static GoSynthField synthFieldOf(StructField field, System.Type ft) {
    nint[]? dims = arrayDimsOfReflectType(field.Type);
    nint[]? keyDims = keyDimsOfReflectType(field.Type);
    string dimsKey = abi.descriptorDimsKey(dims, null, chanDirOfReflectType(field.Type), keyDims);
    return new GoSynthField(field.Name, ft, (@string)field.Tag, field.Anonymous, dims, keyDims, dimsKey);
}

} partial class reflectᴛValue {

// Convert returns the value v converted to type t under Go's conversion rules, routed through
// GoReflect.TryConvertTo — THE convertibility relation (assignability with adapter/box unwrap,
// named-wrapper construction/unwrap, kinded scalar conversions with Go truncation semantics).
// A conversion the relation cannot express panics with Go's message (fail loud, never a
// silent wrong value). The result carries the DESTINATION type and inherits v's read-only
// bits (Go flag stickiness).
//
// CONVERSION IS STRICTLY WIDER THAN ASSIGNMENT, AND THAT IS WHY THE SHAPES BELOW LIVE HERE.
// TryConvertTo is the ASSIGNMENT relation: Value.Set, SetMapIndex and the whole Set{Int,Uint,
// Float,Complex,String,Bool} family resolve through it. Go permits `[]byte("s")` as a CONVERSION
// while rejecting `var b []byte = "s"` as an assignment, so teaching TryConvertTo about
// string↔slice would make `Value.Set` accept a string into a []byte slot — an assignment Go
// panics on, admitted silently. These shapes are therefore answered HERE, before the shared
// relation is consulted, and TryConvertTo keeps meaning exactly what its consumers rely on.
public static Value Convert(this Value v, Type t) {
    System.Type? dstType = sysTypeOfReflectType(t);
    if (dstType is null) {
        throw panic("reflect.Value.Convert: convert to non-synthesized type");
    }
    // An interface-typed v converts by its declared type, whatever it holds: Go's convertOp admits another interface that
    // the declared one implements and nothing else, so an any holding an int does not convert to int.
    // So does one of two types that differ in the name of a defined interface type, []main.Any and []interface {}.
    if ((v.kind() == reflect_package.Interface || GoReflect.IsBuiltOverCarrier(dstType) || GoReflect.IsBuiltOverCarrier(v.typ_.Value.sysType)) && convertOp(t.common(), v.typ()) is null) {
        throw panic("reflect.Value.Convert: value of type " + v.Type().String() + " cannot be converted to type " + t.String());
    }
    if (tryConvertOnlyShape(v, t, dstType, out Value only)) {
        return only;
    }
    // The result is a new value: converting the variable x must not hand out its array.
    object? src = copiedDatum(v);
    if (!GoReflect.TryConvertTo(src, dstType, out object? converted)) {
        throw panic("reflect.Value.Convert: value of type " + GoReflect.GoTypeName(src is null ? null : GoReflect.GoDynamicTypeOf(src)) +
                    " cannot be converted to type " + t.String());
    }
    return makeTypedValue(converted, dstType, arrayDimsOfReflectType(t), v.flag.ro());
}

} partial class reflect_package {

// tryConvertOnlyShape answers the conversions Go allows that ASSIGNMENT does not (see Convert's
// header for why they cannot go in the shared relation), and reports false for everything else so
// the caller falls through unchanged.
//
// The slice→array arms are not symmetric, and Go is deliberate about it: `[N]T(s)` COPIES, while
// `(*[N]T)(s)` ALIASES s's backing array. Only the copy is implemented — reflect's own
// TestConvertSlice2Array pins exactly that ("converting a slice to non-empty array needs to return
// a non-addressable copy") by mutating the source afterward and requiring the result not to move.
// The POINTER form's success path would have to hand back a box aliasing the slice's storage;
// returning a pointer to a copy would satisfy the type and silently break the aliasing Go
// guarantees, so it refuses instead — Convert's own "fail loud, never a silent wrong value" rule,
// and the same want-of-a-consumer stance CallSlice takes. Its LENGTH panic is implemented, because
// that path is reachable and specified (reflect's TestConvertPanic asserts the message).
internal static bool tryConvertOnlyShape(Value v, Type t, System.Type dstType, out Value result) {
    result = default!;
    Kind srcKind = v.kind();
    Kind dstKind = t.Kind();

    // string ↔ []byte / []rune. DELEGATED to the auto-converted cvt* functions rather than
    // rewritten: unlike the slice→array pair below they contain no unsafe memory work — they are
    // ordinary reflect-level operations (New/Elem/SetBytes/SetString/setRunes, all bridge-supported)
    // carrying Go's own UTF-8 encode/decode semantics. Forking that behaviour by hand would buy
    // nothing. The reason the slice→array arms ARE hand-written is the opposite: their auto forms
    // move raw memory (unsafeheader.Slice, unsafe_New, typedmemmove) through v.ptr, and the bridge
    // has no address there — v.live holds a managed object.
    //
    // The ELEMENT must be unnamed. That is Go's own rule rather than an approximation of it
    // (convertOp gates these on pkgPathFor(Elem()) == ""): a named `[]MyByte` does NOT convert to
    // string, while a named SLICE type over an unnamed element — MyBytes, in reflect's own
    // convertTests — does.
    if (srcKind == String && dstKind == Slice && t.Elem().PkgPath() == ""u8) {
        Kind strElem = t.Elem().Kind();
        if (strElem == Uint8) {
            result = cvtStringBytes(v, t);
            return true;
        }
        if (strElem == Int32) {
            result = cvtStringRunes(v, t);
            return true;
        }
    }

    // INTEGER → string is a RUNE conversion in Go — string(97) is "a", not "97" — and an
    // out-of-range value yields U+FFFD rather than failing. Getting that wrong is silent and
    // plausible-looking, which is why it delegates to Go's own cvtIntString/cvtUintString instead of
    // being retyped here. Like the shapes around it this is conversion-only: Go rejects the same
    // pairing as an assignment, so it must not reach TryConvertTo.
    if (dstKind == String) {
        if (srcKind == Int || srcKind == Int8 || srcKind == Int16 || srcKind == Int32 || srcKind == Int64) {
            result = cvtIntString(v, t);
            return true;
        }
        if (srcKind == Uint || srcKind == Uint8 || srcKind == Uint16 || srcKind == Uint32 ||
            srcKind == Uint64 || srcKind == Uintptr) {
            result = cvtUintString(v, t);
            return true;
        }
    }

    if (srcKind == Slice && dstKind == String && v.Type().Elem().PkgPath() == ""u8) {
        Kind sliceElem = v.Type().Elem().Kind();
        if (sliceElem == Uint8) {
            result = cvtBytesString(v, t);
            return true;
        }
        if (sliceElem == Int32) {
            result = cvtRunesString(v, t);
            return true;
        }
    }

    if (srcKind == Slice && dstKind == Array) {
        nint want = t.Len();
        if (want > v.Len()) {
            throw panic("reflect: cannot convert slice with length " + strconv.Itoa(v.Len()) +
                        " to array with length " + strconv.Itoa(want));
        }
        result = sliceToArrayCopy(v, t, dstType, want);
        return true;
    }

    if (srcKind == Slice && dstKind == Pointer && t.Elem().Kind() == Array) {
        nint want = t.Elem().Len();
        if (want > v.Len()) {
            throw panic("reflect: cannot convert slice with length " + strconv.Itoa(v.Len()) +
                        " to pointer to array with length " + strconv.Itoa(want));
        }
        // The SUCCESS path (increment E3 root 5): `(*[N]T)(s)` ALIASES s's backing array -- the
        // bridge the arm's first author named as missing is GoReflect.AliasSliceAsArrayPointer, the
        // element-typed `array<T>.Alias` window (whose doc names a copy behind this pointer "a silent
        // wrong answer", image/png's TestWriteRGBA the witness) boxed as the pointer, with a defined
        // array pointee wrapping the aliased header and a defined pointer type wrapping the box. A
        // nil slice converts to the destination's nil (Go: `(*[0]byte)([]byte(nil)) == nil`); a
        // longer-than-nil source already passed the length rule above.
        if (v.IsNil()) {
            // Go's typed nil, carrying the SOURCE's read-only bit exactly as every other result does
            // (`MakeRO(v).Convert(t)` must be read-only: TestConvert's RO rows).
            result = Zero(t);
            result.flag |= v.flag.ro();
            return true;
        }
        object arrayPointer = GoReflect.AliasSliceAsArrayPointer(v.live!, dstType, want);
        result = makeTypedValue(arrayPointer, dstType, arrayDimsOfReflectType(t), v.flag.ro());
        return true;
    }

    // Struct -> struct whose underlying types are identical IGNORING TAGS (Go >= 1.8; increment E3 root 5):
    // ConvertibleTo already says yes through convertOp's tag-blind identity, and the value conversion is
    // a COPY, so a layout-compatible reinterpret of a copy is exactly Go's answer. Two lifted anonymous
    // structs differing only in tags are two C# types of one shape (TestConvert's `some:\"foo\"` rows).
    // Channel -> channel (increment E3 follow-up 7e): Go's result carries the DESTINATION's direction
    // (`IntChan` to `chan<- int` describes itself as `chan<- int`). On this bridge the direction is cargo
    // on the channel VALUE (increment D), so the live channel is re-stamped -- same core, new cargo --
    // and the descriptor takes the direction through makeTypedValue. A defined channel type on either
    // side is its generated wrapper: unwrapped on the way in, constructed on the way out. Nil converts
    // to the destination's typed nil with the source's read-only bit (TestConvert's channel rows).
    if (srcKind == Chan && dstKind == Chan) {
        // Go's convertOp decides the PAIR first, nil or not: a direction never widens, and two named types differ by it.
        // A map, slice or array element, a func result and a received value lose their direction in v's type, and the
        // channel still carries it: asked of a destination that states one (a DEFINED type, or a directional one), the
        // channel's own answers, as in transferDatum. A plain `chan T` destination may have lost its direction as well.
        Type from = v.Type();
        if (from.Name() == ""u8 && chanDirOfReflectType(from) is not (GoChanDir.Send or GoChanDir.Recv) &&
            (t.Name() != ""u8 || chanDirOfReflectType(t) is GoChanDir.Send or GoChanDir.Recv) &&
            v.live is IChannel { Direction: GoChanDir.Send or GoChanDir.Recv } narrowed) {
            from = makeTypedValue(narrowed, narrowed.GetType(), arrayDimsOfReflectType(from), default, narrowed.Cargo?.DirChain, null).Type();
        }
        // A plain destination that does not say its direction (a container's Elem()) may be of v's own (openChanDir): v is
        // the result, and stays the one-way channel it is.
        GoChanDir fromDir = chanDirOfReflectType(from) is var stated && stated != GoChanDir.Unstamped ? stated : (v.live as IChannel)?.Direction ?? GoChanDir.Unstamped;
        if (fromDir is GoChanDir.Send or GoChanDir.Recv && from.Name() == ""u8 && t.Name() == ""u8 && chanDirOfReflectType(t) == GoChanDir.Unstamped &&
            sysTypeOfReflectType(from) == dstType && v.live is not null) {
            result = makeTypedValue(GoReflect.WithChanCargo(v.live, ChanCargo.Of([fromDir], (v.live as IChannel)?.Cargo?.ElemDims)), dstType, arrayDimsOfReflectType(t), v.flag.ro(), fromDir);
            return true;
        }
        if (!from.ConvertibleTo(t)) {
            throw panic("reflect.Value.Convert: value of type " + from.String() + " cannot be converted to type " + t.String());
        }
        if (v.IsNil()) {
            result = Zero(t);
            result.flag |= v.flag.ro();
            return true;
        }
        object liveChan = v.live!;
        if (GoReflect.TryUnwrapWrapperValue(liveChan, out object? innerChan)) {
            liveChan = innerChan;
        }
        GoChanDir dstDir = chanDirOfReflectType(t);
        object restamped = GoReflect.WithChanCargo(liveChan, ChanCargo.Of(dstDir));
        object? convertedChan = restamped;
        if (!dstType.IsInstanceOfType(restamped) && !GoReflect.TryConvertTo(restamped, dstType, out convertedChan)) {
            convertedChan = null;
        }
        if (convertedChan is not null) {
            result = makeTypedValue(convertedChan, dstType, arrayDimsOfReflectType(t), v.flag.ro(), dstDir);
            return true;
        }
    }

    // Go's convertOp rule for struct -> struct is haveIdenticalUNDERLYINGType with cmpTags=false: a
    // DEFINED struct converts to the anonymous struct of its own shape (`MyStruct` to
    // `struct { x int "some:\"foo\"" }`), which haveIdenticalType -- names first -- refuses (7d).
    if (srcKind == Struct && dstKind == Struct && v.live is not null && haveIdenticalUnderlyingType(t.common(), v.typ(), false)) {
        if (GoReflect.TryReinterpretValue(copiedDatum(v), dstType, out object? retyped) && retyped is not null) {
            result = makeTypedValue(retyped, dstType, arrayDimsOfReflectType(t), v.flag.ro());
            return true;
        }
    }

    // `(*B)(p)` between pointer types (increment E3 root 5): only the relations the managed model can
    // ALIAS -- the identity-preserving reinterpret for pointees with one representation (`*int` as
    // `*integer`, `*MyBuffer` as `*bytes.Buffer`), a defined pointer type's wrap or unwrap of the same
    // box, and an array pointee re-typed through its header (elements shared). Nil converts to the
    // destination's nil. A pointee the model cannot alias -- a defined pointer TYPE as the pointee,
    // `**uintptr` as `*T` -- is refused below with Go's own text rather than answered with a copy
    // (TestPtrToGC stays on that boundary, recorded in the mailbox).
    //
    // Go's own convertOp decides the PAIR first, before the nil branch and before the managed door: identical
    // underlying types, or two unnamed pointers whose pointees have identical underlying types (struct tags ignored).
    // The door aliases any pair of one storage (`*int` as `*float64`), so asked alone it converts pairs Go refuses, nil
    // included, and Convert would answer where CanConvert and ConvertibleTo, which run convertOp, say no. One predicate
    // for all three (I9-VALUECONVERT-PTR-OVERREACH, COORD 2026-12-08).
    if (srcKind == Pointer && dstKind == Pointer) {
        if (convertOp(t.common(), v.typ()) is null) {
            throw panic("reflect.Value.Convert: value of type " + v.Type().String() + " cannot be converted to type " + t.String());
        }
        if (v.IsNil()) {
            result = Zero(t);
            result.flag |= v.flag.ro();
            return true;
        }
        if (GoReflect.TryConvertTypedPointer(v.live, dstType, out object? convertedPointer) && convertedPointer is not null) {
            result = makeTypedValue(convertedPointer, dstType, arrayDimsOfReflectType(t), v.flag.ro());
            return true;
        }
    }

    return false;
}

// sliceToArrayCopy builds the NON-ADDRESSABLE copy Go's `[N]T(s)` yields. Non-addressable falls
// out of construction rather than being enforced: the value carries no addrBox, so CanAddr is
// false and Index(i).Set cannot reach the source slice — which is the property
// TestConvertSlice2Array measures.
private static Value sliceToArrayCopy(Value v, Type t, System.Type dstType, nint want) {
    nint[]? dims = arrayDimsOfReflectType(t);
    object? box = GoReflect.ZeroValueOf(dstType, dims);

    // A zero-length destination is complete as constructed, and a nil source slice reaches here
    // legitimately for it — Go converts []byte(nil) to [0]byte. Neither side is indexed.
    // The element move is Copy's: an element that is an array, or holds one, gets storage of its own, so a later store into
    // the slice does not show in the array.
    if (want > 0 && box is IArray && v.live is IArray src) {
        GoReflect.CopyElements(box, src, GoReflect.DescribedElementType(dstType)!, want);
    }

    return makeTypedValue(box, dstType, dims, v.flag.ro());
}

} partial class reflectᴛrtype {

// FieldByName returns the struct field with the given name over the SAME projected Go field
// table NumField/Field/the value side use (the auto form reinterprets the descriptor as a
// structType — the promoted-embed box is default behind a synthesized descriptor). Top-level
// names only: Go's embedded-field depth search (FieldByNameFunc BFS) is deferred with a named
// consumer — a promoted name answers (zero, false), exactly like an absent field, so a caller
// degrades to Go's not-found path rather than crashing. gob's compileDec (matching wire-type
// field names to the local struct) is the demonstrated consumer.
internal static (StructField, bool) FieldByName(this ж<rtype> Ꮡt, @string name) {
    System.Type? st = Ꮡt.Value.t.sysType;
    if (st is null || GoReflect.KindOf(st) != GoReflect.Struct) {
        throw panic("reflect: FieldByName of non-struct type");
    }
    GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(st);
    bool hasEmbeds = false;
    for (nint i = 0; i < fields.Length; i++) {
        if ((@string)fields[i].Name == name) {
            return (Field(Ꮡt, i), true);
        }
        hasEmbeds |= fields[(int)i].Embedded;
    }
    // Go's own shape: the direct scan above is the quick path AND the whole answer for a struct
    // with no embedded fields; only an embed makes a deeper search possible at all.
    if (!hasEmbeds) {
        return (default!, false);
    }
    return fieldByMatch(Ꮡt, st, s => s == name);
}

// FieldByNameFunc returns the struct field whose name satisfies match, by the search FieldByName runs below its
// direct scan. The auto form read the descriptor as Go's structType, which a synthesized descriptor is not, so it
// panicked for every struct. The direct fields go through the search too: two matches among them give no field.
internal static (StructField, bool) FieldByNameFunc(this ж<rtype> Ꮡt, Func<@string, bool> match) {
    System.Type? st = Ꮡt.Value.t.sysType;
    if (st is null || GoReflect.KindOf(st) != GoReflect.Struct) {
        throw panic("reflect: FieldByNameFunc of non-struct type " + Ꮡt.String());
    }
    return fieldByMatch(Ꮡt, st, match);
}

} partial class reflect_package {

// Go's field search — structType.FieldByNameFunc, breadth first over embedded fields. FieldByName asks it for a
// promoted name with an equality, FieldByNameFunc with the caller's own match.
//
// Until StructField.Anonymous became truthful this could not be written: an embed is what defines a
// promotion, and nothing distinguished one. Without it FieldByName answered only DIRECT fields and
// reported a promoted name as ABSENT — silently, and then destructively, because Value.FieldByName
// hands the zero index sequence to FieldByIndex, which answers the STRUCT ITSELF, so a write through
// the "field" landed on the whole value.
//
// Two properties of Go's search are load-bearing and are reproduced exactly rather than
// approximated:
//
//   * BREADTH FIRST, with a SHALLOWER name always winning — that is Go's field-dominance rule, the
//     same one encoding/json states as "the least deeply nested field wins";
//   * an AMBIGUITY at one depth is NOT a match. Two embeds carrying the same name at the same depth
//     annihilate each other and the name is simply absent (Go's `ok == false`), which is why the
//     count at each level is what decides rather than the first hit found.
//
// An embedded POINTER is followed through its pointee, as Go does; a visited set keeps a cyclic
// embed graph finite (`type Loop struct { Loop1 int; *Loop }` — encoding/json's own fixture).
internal static (StructField, bool) fieldByMatch(ж<rtype> Ꮡt, System.Type st, Func<@string, bool> match) {
    // Go's structType.FieldByNameFunc in shape: breadth first, one depth at a time. There must be a
    // UNIQUE instance of the match at a given depth; two annihilate and inhibit any deeper match.
    // MULTIPLICITY is the clause this body lacked: an embedded type reached more than once at the
    // same depth (S3 reaches S1 through S1x and *S1y; S10 reaches S6 through S11 and S12; S14 reaches
    // S11 through S15 and S16) annihilates ITSELF, so its fields count for nothing at the next level
    // -- Go's nextCount. A visited set alone dedups the type and lets its field count ONCE, which is
    // how `S3.B`, `S10.X` and `S14.X` were found where Go reports them absent (TestFieldByName).
    var current = new System.Collections.Generic.List<(System.Type owner, nint[] index)> { (st, []) };
    var visited = new System.Collections.Generic.HashSet<System.Type>();
    System.Collections.Generic.Dictionary<System.Type, int>? nextCount = null;
    while (current.Count > 0) {
        var count = nextCount;
        nextCount = null;
        var next = new System.Collections.Generic.List<(System.Type owner, nint[] index)>();
        nint[]? found = null;
        System.Type? foundOwner = null;
        bool ok = false;
        foreach ((System.Type owner, nint[] index) in current) {
            if (!visited.Add(owner)) {
                continue;
            }
            GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(owner);
            for (int i = 0; i < fields.Length; i++) {
                GoReflect.GoFieldInfo f = fields[i];
                nint[] path = [.. index, (nint)i];
                if (match((@string)f.Name)) {
                    // A match on an owner reached more than once at this depth, or a second match at
                    // this depth, is ambiguous: Go reports absent, and nothing deeper can rescue it.
                    if ((count is not null && count.TryGetValue(owner, out int c) && c > 1) || ok) {
                        return (default!, false);
                    }
                    found = path;
                    foundOwner = owner;
                    ok = true;
                    continue;
                }
                if (ok || !f.Embedded) {
                    continue;
                }
                System.Type embedded = GoReflect.KindOf(f.Type) == GoReflect.Pointer
                    ? GoReflect.ElementType(f.Type)!
                    : f.Type;
                if (embedded is null || GoReflect.KindOf(embedded) != GoReflect.Struct) {
                    continue;
                }
                nextCount ??= new System.Collections.Generic.Dictionary<System.Type, int>();
                if (nextCount.TryGetValue(embedded, out int seen) && seen > 0) {
                    nextCount[embedded] = 2;   // reached again at this depth: annihilated, not re-queued
                    continue;
                }
                nextCount[embedded] = count is not null && count.TryGetValue(owner, out int oc) && oc > 1 ? 2 : 1;
                next.Add((embedded, path));
            }
        }
        if (ok) {
            // A direct field is the one Type.Field gives, with what the type's own descriptor carries for it.
            if (found!.Length == 1) {
                return (Ꮡt.Field(found[0]), true);
            }
            return (structFieldOf(foundOwner!, GoReflect.GoFields(foundOwner!)[(int)found![^1]], found), true);
        }
        current = next;
    }
    return (default!, false);
}

// ==== func-type introspection over the delegate Invoke signature (GoReflect.TryFuncShape) ====
// A converted Go func value is a C# delegate; NumIn/In/NumOut/Out derive from its Invoke
// signature (multi-return = ValueTuple, unambiguous), never from funcType sub-descriptors the
// bridge never populates. In/Out are canonical (toType-interned).

internal static (System.Type[] ins, System.Type[] outs, bool isVariadic) funcShapeOf(ж<rtype> Ꮡt, @string op) {
    System.Type? st = Ꮡt.Value.t.sysType;
    if (st is null || !GoReflect.TryDescribedFuncShape(st, out System.Type[]? ins, out System.Type[]? outs, out bool isVariadic)) {
        throw panic("reflect: " + op + " of non-func type");
    }
    return (ins, outs, isVariadic);
}

} partial class reflectᴛrtype {

internal static nint NumIn(this ж<rtype> Ꮡt) {
    return funcShapeOf(Ꮡt, "NumIn"u8).ins.Length;
}

// In returns the i'th input parameter type. Its ARRAY DIMENSION rides the descriptor's
// funcParamDims cargo: a `[32]byte` parameter emits as a bare `array<byte>` and the delegate type
// is a `Func<array<byte>, bool>` shared with every other `func([N]byte) bool`, so the length has no
// managed type to live in and no value or field initializer to be recovered from — the converter
// stamps it on the parameter as [GoArrayDims] and abi.TypeOf reads it off the delegate instance.
// Without it In(0) answered a dims-less array: Len() 0, String() "[]uint8", and reflect.New of it a
// ZERO-length array — which is why testing/quick generated the empty value for every property test
// over a fixed-size array (edwards25519's TestScalarSetCanonicalBytes indexed `in[len(in)-1]` and
// panicked with index -1). A parameter the cargo does not cover keeps the dims-less descriptor,
// which is the state every other type-only path already produces.
internal static Type In(this ж<rtype> Ꮡt, nint i) {
    nint[]?[]? paramDims = Ꮡt.Value.t.funcParamDims;
    nint[]? dims = paramDims is not null && i >= 0 && (int)i < paramDims.Length ? paramDims[(int)i] : null;
    // Its channel DIRECTION rides funcInChanDirs the same way: `<-chan int` and `chan int` are one
    // managed channel<nint>, so the position's direction is the func descriptor's to carry.
    GoChanDir dir = abi.funcChanDirAt(Ꮡt.Value.t.funcInChanDirs, (int)i);
    // A func-typed parameter hands down its own signature (funcSig), so In(i).In(j) of `func(f func([2]uintptr))`
    // knows its length.
    return toType(abi.funcPositionType(funcShapeOf(Ꮡt, "In"u8).ins[(int)i], dims, dir, GoSigDims.InSigOf(Ꮡt.Value.t.funcSig, (int)i)));
}

internal static nint NumOut(this ж<rtype> Ꮡt) {
    return funcShapeOf(Ꮡt, "NumOut"u8).outs.Length;
}

internal static Type Out(this ж<rtype> Ꮡt, nint i) {
    GoChanDir dir = abi.funcChanDirAt(Ꮡt.Value.t.funcOutChanDirs, (int)i);
    // A result's dims and a func-typed result's signature ride funcSig: carried for a nested func type's results.
    return toType(abi.funcPositionType(funcShapeOf(Ꮡt, "Out"u8).outs[(int)i], GoSigDims.OutDimsOf(Ꮡt.Value.t.funcSig, (int)i), dir,
        GoSigDims.OutSigOf(Ꮡt.Value.t.funcSig, (int)i)));
}

internal static bool IsVariadic(this ж<rtype> Ꮡt) {
    return funcShapeOf(Ꮡt, "IsVariadic"u8).isVariadic;
}

} partial class reflectᴛValue {

// Clear zeroes a slice's elements or empties a map, exactly as Go's Value.Clear does.
//
// Hand-owned because its auto body needs TWO things this bridge cannot give it, in ONE function:
// `~(ж<unsafeheader.Slice>)(uintptr)(v.ptr)` reads the Go data word that is never populated here
// (the SetBytes defect class), and `v.typ().Reinterpret<abi.Type, sliceType>()` is the descriptor
// prefix-downcast ReinterpretAliasesStorage correctly refuses, a ж<abi.Type> holding only an
// abi.Type. Both vanish at this layer: a slice's elements and a map's entries are reachable as
// ordinary managed containers, so neither the data word nor the descriptor is consulted at all.
// That is the general shape — a hand-own does not need the descriptor machinery its auto body was
// reaching for.
//
// Go applies NO assignability or export check here (Clear is not in the mustBeAssignable family),
// so none is added. Zeroing goes through the LIVE container, which aliases the backing array, and
// that aliasing is what makes the clear visible through every other view of the same slice — the
// property Go's typedarrayclear has.
public static void Clear(this Value v) {
    Kind k = v.Kind();

    if (k == reflect_package.Slice) {
        // A nil slice has no backing and length 0: Go clears nothing and does not panic.
        if (v.live is not IArray arr) {
            return;
        }
        System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;
        System.Type? elem = st is null ? null : GoReflect.DescribedElementType(st);
        if (elem is null) {
            throw panic(Ꮡ(new ValueError("reflect.Value.Clear"u8, k)));
        }
        // In place, element by element: one boxed zero stored into every slot gave array elements ONE shared storage.
        if (arr is IGoReflectSlice elements && elements.ReflectClear()) {
            return;
        }
        object? zero = GoReflect.ZeroValueOf(elem, null);
        for (nint i = 0; i < arr.Length; i++) {
            arr[i] = zero;
        }
        return;
    }

    if (k == Map) {
        // Go's mapclear on a nil map is a no-op; golib's nil map answers Clear() the same way.
        if (v.live is IMap m) {
            m.Clear();
        }
        return;
    }

    throw panic(Ꮡ(new ValueError("reflect.Value.Clear"u8, k)));
}

} partial class reflect_package {

} // end reflect_package

partial class reflectᴛValue {

// The M:N twin of Value.Fields (M:N scheduler, opt-in: GoTwins=true; inert otherwise). go2cs-gen wrote it for 1.26.12.3
// and code compiled against that package names it; it writes none now, because Fields holds a C# iterator, which it
// refuses. It calls Fields and returns a finished task, and the mark keeps go2cs-gen from awaiting it.
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[global::go.golib.GoParkForwarder]
public static global::go.golib.GoTask<global::go.iter_package.Seq2<global::go.reflect_package.StructField, global::go.reflect_package.Value>> Fieldsꞏtwin(this global::go.reflect_package.Value v) => new(Fields(v));

} // end reflectᴛValue
