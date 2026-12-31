// value_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - ValueOf, valueInterface, unpackEface, Value.Len, Value.Elem, Value.IsNil, Value.Set, methodName: INSPIRED BY
//   src/internal/reflectlite/value.go, Go 1.26.11, funcs ValueOf, valueInterface, unpackEface, methodName; methods
//   Value.Len, Value.Elem, Value.IsNil, Value.Set. Same contract over the managed value, Go's guards and panics kept.
// - ifaceE2I, typedmemmove, unsafe_New, chanlen, maplen: bodies for the bodyless Go declarations of the same names in
//   src/internal/reflectlite/value.go. Original go2cs code.
// - makeReflectValue, unwrapShell, makeTypedValue: original go2cs code. Helpers over GoReflect.

namespace go.@internal;

using abi = go.@internal.abi_package;
using static reflectlite_package;

partial class reflectlite_package
{
    // Implementation of ifaceE2I
    internal static partial void ifaceE2I(ж<abi_package.Type> t, any src, unsafe_package.Pointer dst)
    {
    }

    // Implementation of typedmemmove
    internal static partial void typedmemmove(ж<abi_package.Type> t, unsafe_package.Pointer dst, unsafe_package.Pointer src)
    {
    }

    // Implementation of unsafe_New
    internal static partial unsafe_package.Pointer unsafe_New(ж<abi_package.Type> _)
    {
        return default!;
    }

    // Implementation of chanlen
    internal static partial nint chanlen(unsafe_package.Pointer _)
    {
        return default;
    }

    // Implementation of maplen
    internal static partial nint maplen(unsafe_package.Pointer _)
    {
        return default;
    }

    // ---- The reflection bridge (Phase 4) — the mini-surface sort.Slice exercises. ----
    //
    // Go's reflectlite reads an interface's eface {type,data} words through unsafe.Pointer; an
    // `any` here is a single System.Object reference, so the auto unpackEface reinterprets the
    // reference and derefs a nil ж<abi.Type> (sort.Slice → ValueOf/Swapper was the first
    // operational hit, sort's TestSlice). Mirror reflect's bridge (reflect/value_impl.cs): the
    // Value carries the boxed managed value DIRECTLY on a companion field; typ_ takes the
    // Phase-1 synthetic abi.Type and the flag takes the Kind bits, so Kind()/IsValid() keep
    // working from value.cs unchanged. The converter skips the auto forms via the
    // manualConversionFuncs registry (go2cs/manualTypeOperations.go). See
    // docs/phase4/DESIGN-reflection-bridge.md.

    // The managed backing for a Value: the boxed managed value this Value represents (null for
    // the zero Value), plus, when ADDRESSABLE (flagAddr), the ж<T> box it ALIASES — reads go
    // through the box lazily and Set writes through its slot ref (mirrors reflect's bridge; see
    // reflect/value_impl.cs).
    partial struct Value
    {
        internal object? boxed;
        internal object? addrBox;

        // The LIVE value this Value represents (read-through for an addressable Value).
        internal object? live => addrBox is null ? boxed : GoReflect.ReadPointerSlot(addrBox);
    }

    // makeReflectValue builds a Value carrying a boxed managed value. typ_ is the Phase-1
    // synthetic abi.Type (Kind_ classified from the value's System.Type); the flag holds the
    // Kind so Kind()/IsValid() resolve from value.cs unchanged.
    //
    // A value that arrives inside an interface SHELL is unwrapped here, once, exactly as reflect's
    // makeReflectValue does it (see reflect/value_impl.cs): sort.Slice over a named slice held in
    // an interface read Len 0 and sorted nothing. No identity token rides along in this package:
    // its Value has no equality that reads the datum.
    internal static Value makeReflectValue(object? boxed)
    {
        if (boxed is null)
            return new Value(nil);

        boxed = unwrapShell(boxed);

        ж<abi_package.Type> t = abi_package.TypeOf(boxed);
        Value v = new Value(t, default!, (flag)(uintptr)(uint8)GoReflect.KindOf(GoReflect.GoDynamicTypeOf(boxed)));

        v.boxed = boxed is go.golib.NamedTypeValue named ? named.Value : boxed;

        return v;
    }

    // unwrapShell mirrors reflect's: the structural chain first, then one adapter, and a shell
    // around a NIL keeps the WHOLE shell, except over a null FUNC, which is the canonical nil func.
    internal static object unwrapShell(object boxed)
    {
        object cur = boxed;

        while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter)
            cur = interfaceAdapter.Value;

        return cur switch
        {
            IжAdapter { Box: not null } pointerAdapter => pointerAdapter.Box,
            IValueAdapter { Value: not null } valueAdapter => valueAdapter.Value,
            IGoAdapter => (object?)GoReflect.NilFuncOf(cur) ?? boxed,
            _ => cur
        };
    }

    // makeTypedValue builds a Value typed by a STATIC System.Type (a slot's declared type), so
    // an interface-typed slot reports Kind Interface even while holding null — a null in such a
    // slot is a VALID nil Value of the slot's kind, never the invalid zero Value. inheritRO
    // carries the parent's read-only bits (Go's flagRO stickiness). Mirrors reflect's
    // makeTypedValue one layer down.
    internal static Value makeTypedValue(object? boxed, System.Type staticType, nint[]? arrayDims, flag inheritRO, GoChanDir chanDir = GoChanDir.Unstamped)
    {
        ж<abi_package.Type> t = abi_package.synthType(staticType, arrayDims, null, chanDir);
        Value v = new Value(t, default!, ((flag)(uintptr)(uint8)GoReflect.KindOf(staticType)) | ((flag)(inheritRO & flagRO)));

        v.boxed = boxed;

        return v;
    }

    // ValueOf returns a new Value initialized to the concrete value stored in the interface i.
    // ValueOf(nil) returns the zero Value.
    public static Value ValueOf(any i)
    {
        return i == default! ? new Value(nil) : makeReflectValue(i);
    }

    // valueInterface is the mini-bridge's packEface seam — the literal packEface reinterprets a
    // heap `any` as an eface and dereferences the never-populated words ("bad indir" for a
    // typed field Value, a nil ж deref for an addressable one). Mirrors reflect's
    // packInterfaceValue: the LIVE boxed value is the interface value, and a null read out of a
    // POINTER-kinded slot is re-encoded as the canonical typed nil for the slot's static type
    // (ж<T>.NilBox — one nil encoding system-wide; see reflect/value_impl.cs for the full
    // rationale). An interface- or func-typed slot holding null IS the nil interface/func and
    // passes through unchanged.
    internal static any valueInterface(Value v)
    {
        if (v.flag == 0)
            throw panic(Ꮡ(new ValueError("reflectlite.Value.Interface"u8, 0)));

        object? cur = v.live;

        if (cur is not null)
            return go.golib.NamedTypeValue.Of(cur, v.typ_ == nil ? null : v.typ_.Value.sysType);

        abi.Kind k = v.kind();

        // A nil FUNC packs as (type=func-type, value=nil) exactly as a nil pointer does —
        // GoReflect.CanonicalNilFunc, mirroring reflect's packInterfaceValue arm.
        if (k == abi_package.Func)
        {
            System.Type? ft = v.typ_ == nil ? null : v.typ_.Value.sysType;
            return (ft is null ? null : GoReflect.CanonicalNilFunc(ft))!;
        }

        if (k != abi_package.Pointer && k != abi_package.UnsafePointer)
            return cur!;

        System.Type? st = v.typ_ == nil ? null : v.typ_.Value.sysType;

        return (st is null ? null : GoReflect.CanonicalNilPointer(st))!;
    }

    // unpackEface converts the empty interface i to a Value.
    internal static Value unpackEface(any i)
    {
        return ValueOf(i);
    }

} partial class reflectliteᴛValue {

    // Len returns v's length (v must be an Array, Chan, Map, Slice, or String).
    public static nint Len(this Value v)
    {
        return v.live switch
        {
            @string s => s.Length,
            IArray a => a.Length,
            IMap m => m.Length,
            _ => 0
        };
    }

    // ==== Phase-3 write-back: the errors.As surface (Elem, IsNil, Set, methodName) ====
    // Mirrors reflect's bridge (reflect/value_impl.cs) over the same golib machinery. The auto
    // forms read the never-populated v.ptr eface word — IsNil answered TRUE for every pointer
    // (errors.As panicked "target must be a non-nil pointer" for every valid target) and Elem
    // returned the invalid zero Value.

    // Elem returns the value the interface v contains or that the pointer v points to; the
    // pointer form is ADDRESSABLE, aliasing the receiver box (Go: the returned value's address
    // is v's value). A structurally nil pointer yields the invalid zero Value.
    public static Value Elem(this Value v)
    {
        abi.Kind k = v.kind();

        if (k == abi_package.Interface)
            return makeReflectValue(v.live);

        if (k == abi_package.Pointer)
        {
            object? cur = v.live;

            while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter)
                cur = interfaceAdapter.Value;

            if (cur is IжAdapter { Box: not null } pointerAdapter)
                cur = pointerAdapter.Box;

            if (cur is null || (cur is INilPointer nilable && nilable.IsNilPointer))
                return new Value(nil);

            // An OPAQUE managed handle is not a pointer box — the value-side twin of the descent
            // rule (see GoReflect.TryPointerBoxElement). KindOf reports Pointer for every managed
            // reference it does not otherwise recognize, and a hand-owned shim's backing object is
            // exactly that; nothing behind it has a Go representation, so the walk stops here with
            // the invalid Value, as it already does for a nil pointer.
            if (!GoReflect.TryPointerBoxElement(cur.GetType(), out System.Type? pointee))
                return new Value(nil);

            ж<abi_package.Type> t = abi_package.synthType(pointee);
            Value elem = new(t, default!, ((flag)(uintptr)(uint8)GoReflect.KindOf(pointee)) | flagAddr | flagIndir);

            elem.addrBox = cur;

            return elem;
        }

        throw panic(Ꮡ(new ValueError("reflectlite.Value.Elem", v.kind())));
    }

    // IsNil reports whether its argument v is nil — STRUCTURAL nil for pointers (INilPointer):
    // a heap box holding a nil value is a non-nil pointer holding nil.
    public static bool IsNil(this Value v)
    {
        // An INTERFACE-kind value's nilness is a property of the INTERFACE, never of the
        // pointer it happens to carry: an interface holding a typed nil `(*T)(nil)` is a
        // NON-nil interface. Mirrors reflect's IsNil one layer down (the gob
        // TestNilPointerInsideInterface root); reflectlite's own TestIsNil `struct{ x any }`
        // rows exercise both directions.
        if (v.kind() == abi_package.Interface)
            return v.live is null;

        object? cur = v.live;

        while (cur is IInterfaceAdapter { Value: not null } interfaceAdapter)
            cur = interfaceAdapter.Value;

        if (cur is IжAdapter { Box: not null } pointerAdapter)
            cur = pointerAdapter.Box;

        // The shared golib nilness — the SAME rule the emitted `x == nil` comparisons and
        // reflect's IsNil observe (structural pointer predicate, map representational nilness,
        // the generated `== nil` operator for slices/channels/wrappers). The switch this
        // replaces lacked the operator probe, so a nil slice/chan field answered NOT nil
        // (TestIsNil's `struct{ x []string }` / `struct{ x chan int }` rows).
        return GoReflect.IsNilGoValue(cur);
    }

    // Set assigns x to the value v (Go's assignTo semantics; shared golib marshalling — see
    // reflect's Set). The store writes through the aliased box's slot ref; a structurally nil
    // box panics Go-style before any write.
    public static void Set(this Value v, Value x)
    {
        v.flag.mustBeAssignable();
        x.flag.mustBeExported();

        System.Type? dstType = v.typ_ == nil ? null : v.typ_.Value.sysType;

        if (dstType is null || v.addrBox is null)
            throw panic("reflectlite.Set using unaddressable value");

        if (!GoReflect.TryMarshalAssignable(x.live, dstType, out object? marshalled))
        {
            throw panic("reflectlite.Set: value of type " + GoReflect.GoTypeName(x.live?.GetType()) +
                        " is not assignable to type " + GoReflect.GoTypeName(dstType));
        }

        GoReflect.WritePointerSlot(v.addrBox, marshalled);
    }

} partial class reflectlite_package {

    // methodName returns a best-effort Go-shaped name of the calling reflectlite method for
    // panic messages — runtime.Caller has no managed form; walk the managed stack instead. The
    // name is only ever observed in panic text. A Go method sits in its receiver type's holder,
    // `reflectliteᴛValue`, which names the type as Go's symbol does.
    internal static @string methodName()
    {
        System.Diagnostics.StackTrace trace = new(2, false);

        for (int i = 0; i < trace.FrameCount; i++)
        {
            System.Reflection.MethodBase? method = trace.GetFrame(i)?.GetMethod();
            System.Type? decl = method?.DeclaringType;

            if (method is null || decl is null || method.Name.StartsWith("mustBe"))
                continue;

            int holderMark = decl.Name.IndexOf('ᴛ');

            if (holderMark > 0)
                return (@string)(decl.Name[..holderMark] + "." + decl.Name[(holderMark + 1)..] + "." + method.Name);

            if (decl.Name.EndsWith("_package"))
                return (@string)(decl.Name[..^"_package".Length] + "." + method.Name);
        }

        return "unknown method"u8;
    }
}
