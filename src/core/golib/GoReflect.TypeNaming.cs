// GoReflect.TypeNaming.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - GoTypeName and its type-string helpers: INSPIRED BY src/go/types/typestring.go, Go 1.26.11, method
//   typeWriter.typ. The same spelling rules for Go type strings, read from CLR types.
// - package paths, qualified names and the CLR lookups: original go2cs code.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Numerics;
using System.Reflection;
using System.Text;
using go.golib;
using static go2cs.Symbols;

namespace go;

// ---------------------------------------------------------------------------------------------
// TYPE NAMING — what a converted type is CALLED in Go.
//
// WHAT LIVES HERE
//   Everything behind `reflect.Type.String()`, `Name()`, `PkgPath()` and `fmt`'s `%T`: the Go
//   source spelling of a managed type, the package qualification that turns
//   `go.main_package.Point` into `main.Point`, and the import path that turns
//   `go.encoding.gob_package.N2` into `"encoding/gob"`.
//
// WHY THIS IS RECONSTRUCTION AND NOT LOOKUP
//   Go's own reflect reads a type's NAME out of a runtime type descriptor the compiler emitted.
//   There is no such descriptor here — a converted type is an ordinary CLR type — so the Go name
//   has to be rebuilt from what the converter DID leave behind: the managed nesting
//   (`namespace go.<parents>` + class `<pkg>_package` + the type nested inside it), the
//   `[GoPackage]` / `[GoLocalName]` stamps, and the golib container generics. Every rule in this
//   file is one step of that reconstruction, and each one is exact for the shapes the converter
//   emits and only for those.
//
// THE STAMP OUTRANKS THE NAME
//   `goPackageNameOf` prefers the class's `[GoPackage]` stamp and only falls back to trimming
//   `_package` off the class name. They agree for every ordinary converted package; where they
//   disagree the stamp is right, and the case is not exotic — a `-tests` white-box bridge is class
//   `binary_internal_test_package` yet Go-declares its contents in `package binary`. Trimming
//   would report `binary_internal_test.Person`, and encoding/binary's own tests assert the type
//   name inside an error string and name their subtests from it.
//
// WHERE THE NAMESPACE CANNOT CARRY THE PATH, THE STAMP DOES
//   The namespace-plus-name derivation is not an exact inverse for three shapes: a '.' inside a
//   segment (`example.com/x`, `vendor/golang.org/x/...` — the flattening reads it back as '/'), a
//   major-version directory (`math/rand/v2` emits namespace `go.math.rand` + class `rand_package`,
//   which decodes as `math/rand/rand`), and a package name that differs from its directory. The
//   converter stamps exactly those classes with their VERBATIM path (GoPackageAttribute.ImportPath),
//   and GoPackageClassPath reads it first, so every one of them round-trips too. (These were naming
//   losses recorded rather than fixed until the stamp existed.)
//
// ADAPTERS RENDER AS WHAT THEY STAND FOR, NEVER AS THEMSELVES
//   A generated interface-implementation adapter is a class the converter minted; Go has no such
//   type. So `GoTypeName` unwraps it — a pointer-sourced adapter renders `*T`, a value-sourced one
//   renders the wrapped struct — exactly as `KindOf` and `ElementType` unwrap it in the primary
//   file. Those three must agree; an adapter that named itself would print a C# class name from
//   `%T` and make `reflect.TypeOf` return a type no Go program can name.
//
// THE MEMOIZATION IS NOT OPTIONAL, AND IT IS NOT INVALIDATED
//   Reading a custom attribute materializes a fresh attribute instance on EVERY call — measured
//   at ~361 ns and 200 bytes for one probe — and these reads sit under callers that cache nothing
//   of their own, so the cost was being paid per VALUE printed rather than per type. Deliberately
//   NOT hooked to any assembly-load cache clear, unlike the extension-method caches in
//   runtime/TypeExtensions: a loaded type's own attributes cannot change, so there is nothing a
//   later assembly could invalidate.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    /// <summary>
    /// The Go source type string for a managed <see cref="Type"/> — what `reflect.Type.String()` and
    /// `%T` print. Recurses over the golib container types (`[]int`, `map[string]int`, `*main.Point`),
    /// maps the scalar representations to their Go spelling, and package-qualifies a named/struct type
    /// (`go.main_package.Point` → `main.Point`).
    /// </summary>
    public static string GoTypeName(Type? t)
    {
        return GoTypeName(t, null);
    }

    /// <summary>
    /// The Go source type string with ARRAY DIMS threaded (a dims-carrying array descriptor
    /// renders Go's <c>[4]uint8</c>; without dims the managed type has no length to print,
    /// so it renders <c>[?]T</c> — the recorded limitation).
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims)
    {
        return GoTypeName(t, arrayDims, GoChanDir.Unstamped);
    }

    /// <summary>
    /// The Go source type string with the CHANNEL DIRECTION threaded as well — a direction-carrying
    /// channel descriptor renders Go's <c>chan&lt;- string</c> / <c>&lt;-chan int</c>, where the
    /// managed <c>channel&lt;T&gt;</c> alone can only say <c>chan T</c>. The same shape as the array
    /// dims above and for the same reason: the datum is part of the Go type and not of the managed
    /// one, so it arrives as descriptor cargo from whichever source knew it.
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims, GoChanDir chanDir)
    {
        return GoTypeName(t, arrayDims, chanDir, null);
    }

    /// <summary>
    /// The Go source type string with a map KEY's dims threaded as well — the second half of the
    /// cargo a <c>map[[2]string][2]*float64</c> descriptor carries, where the positional dims are
    /// the ELEMENT's (what <c>Elem()</c> hands down) and these are the KEY's. Without them the
    /// managed <c>map&lt;array&lt;@string&gt;, …&gt;</c> can only say <c>map[[]string][]*float64</c>.
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims, GoChanDir chanDir, nint[]? keyDims)
    {
        return GoTypeName(t, arrayDims, chanDir == GoChanDir.Unstamped ? null : new[] { chanDir }, keyDims);
    }

    /// <summary>
    /// <see cref="GoTypeName(Type?, nint[]?, GoChanDir[]?, nint[]?)"/> for a descriptor that also carries a
    /// FUNC type's per-position channel directions: an unnamed func type prints each stamped parameter
    /// and result as the directional channel Go names (<c>func(time.Duration) &lt;-chan time.Time</c>).
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims, GoChanDir[]? chanDirChain, nint[]? keyDims, GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs)
    {
        return GoTypeName(t, arrayDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs, null, null);
    }

    /// <summary>
    /// <see cref="GoTypeName(Type?, nint[]?, GoChanDir[]?, nint[]?, GoChanDir[]?, GoChanDir[]?)"/> for a descriptor that
    /// also carries a FUNC type's per-parameter array dims and its signature cargo (result dims, and the signature of
    /// each func-typed position): an unnamed func type prints each carried array position with its length
    /// (<c>func([2]int) ([3]int, error)</c>), the same lengths <c>In(i)</c> and <c>Out(i)</c> hand out. Without them a
    /// carried <c>[2]int</c> position printed <c>[]int</c> while <c>In(i).Len()</c> answered 2.
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims, GoChanDir[]? chanDirChain, nint[]? keyDims, GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs,
        nint[]?[]? funcParamDims, GoSigDims? funcSig)
    {
        if (t is not null && (funcInChanDirs is not null || funcOutChanDirs is not null || funcParamDims is not null || funcSig is not null) && isUnnamedFuncType(t))
            return goFuncTypeString(t, funcInChanDirs, funcOutChanDirs, funcParamDims, funcSig);

        return GoTypeName(t, arrayDims, chanDirChain, keyDims);
    }

    /// <summary>
    /// The Go source type string with the channel direction threaded as a PER-LEVEL CHAIN rather
    /// than one scalar. A scalar could only describe the outermost channel, so every nested
    /// direction was dropped on the way in and `chan (&lt;-chan int)` rendered `chan chan int` —
    /// the same shape of loss the array dims had before they became a chain, and fixed the same way:
    /// this frame consumes the head and hands the TAIL to the element.
    /// </summary>
    public static string GoTypeName(Type? t, nint[]? arrayDims, GoChanDir[]? chanDirChain, nint[]? keyDims)
    {
        if (t is null) return "<nil>";

        if (t.IsGenericType && t.GetGenericTypeDefinition() == typeof(channel<>))
        {
            // ONE arm for all three directions now. The DIMS are the element's and pass unshifted;
            // the direction chain's HEAD belongs to this channel and its TAIL to the element, which
            // is what carries `chan<- (<-chan T)` all the way down.
            GoChanDir head = chanDirChain is { Length: > 0 } ? chanDirChain[0] : GoChanDir.Unstamped;
            GoChanDir[]? tail = chanDirChain is { Length: > 1 } ? chanDirChain[1..] : null;
            // The key dims pass down too: a channel has no key, so they are the key of the map its element reaches.
            string elem = GoTypeName(t.GetGenericArguments()[0], arrayDims, tail, keyDims);
            // Go parenthesises the element ONLY when THIS channel is the bare bidirectional `chan` AND
            // the element is receive-only: `chan <-chan int` would re-parse as `chan<- chan int`, so
            // Go writes `chan (<-chan int)`. Under a directional head the arrow is already bound and
            // nothing wraps: `chan<- <-chan int` and `<-chan <-chan int` print bare, as does a send
            // element under any head (`chan chan<- int`). This is go/types' own rule (typestring.go,
            // the SendRecv arm alone sets parens). The first cut of this rule keyed on the element
            // alone and was found wrong by the `chan<- <-chan int` field row — five oracle rows had
            // never put a directional head over a receive element.
            if (head is GoChanDir.Both or GoChanDir.Unstamped && elem.StartsWith("<-chan", StringComparison.Ordinal))
                elem = "(" + elem + ")";
            return head switch
            {
                GoChanDir.Recv => "<-chan " + elem,
                GoChanDir.Send => "chan<- " + elem,
                _ => "chan " + elem
            };
        }

        if (arrayDims is { Length: > 0 } && t.IsGenericType && t.GetGenericTypeDefinition() == typeof(array<>))
        {
            nint[]? innerDims = arrayDims.Length > 1 ? arrayDims[1..] : null;
            // An array has no key, so the key dims are those of the map its element reaches, handed down as Elem() does.
            return "[" + arrayDims[0] + "]" + GoTypeName(t.GetGenericArguments()[0], innerDims, (GoChanDir[]?)null, keyDims);
        }

        // A member of the inline-array family (go.arrays arrayN<T>) IS the Go array [N]T: its dims are those handed down,
        // or its own when none are. Without this arm a [0][N]T carrier's element, array<arrayN<T>>, printed as
        // [0]arrayN[T] where Go prints [0][N]T (W15, P3's review, 2026-11-15).
        if (InlineArrayLength(t) is > 0 and int inlineLength)
        {
            nint[] dims = arrayDims is { Length: > 0 } ? arrayDims : inlineArrayDims(t, inlineLength);
            nint[]? innerDims = dims.Length > 1 ? dims[1..] : null;
            return "[" + dims[0] + "]" + GoTypeName(t.GetGenericArguments()[0], innerDims, (GoChanDir[]?)null, keyDims);
        }

        if (t == typeof(bool)) return "bool";
        if (t == typeof(nint)) return "int";
        if (t == typeof(sbyte)) return "int8";
        if (t == typeof(short)) return "int16";
        if (t == typeof(int)) return "int32";
        if (t == typeof(long)) return "int64";
        if (t == typeof(nuint)) return "uint";
        if (t == typeof(byte)) return "uint8";
        if (t == typeof(ushort) || t == typeof(char)) return "uint16";
        if (t == typeof(uint)) return "uint32";
        if (t == typeof(ulong)) return "uint64";
        if (t == typeof(uintptr)) return "uintptr";
        if (t == typeof(float)) return "float32";
        if (t == typeof(double)) return "float64";
        if (t == typeof(Complex)) return "complex128";
        if (t == typeof(complex64)) return "complex64";
        if (t == typeof(@string) || t == typeof(string)) return "string";
        if (t == typeof(object)) return "interface {}";

        // @unsafe.Pointer names itself by its marker — BEFORE the box arm, whose base-chain walk
        // would otherwise render it `*uintptr` (M-before-W, DESIGN-zh-box-b1.md §3.1).
        if (typeof(IUnsafePointer).IsAssignableFrom(t)) return "unsafe.Pointer";

        if (t.IsGenericType)
        {
            Type gd = t.GetGenericTypeDefinition();
            Type[] a = t.GetGenericArguments();

            // A SLICE's dims are its ELEMENT's and pass UNSHIFTED — the rule the map arm below and
            // the pointer arm further down already follow, and the one Elem() hands them down by.
            // Rendered with the cargo-less overload, `[][6]uint8` printed `[][]uint8`: the element's
            // length was applied at the position that owned it and dropped on the way in.
            // See docs/phase4/DESIGN-descriptor-cargo.md.
            if (gd == typeof(slice<>)) return "[]" + GoTypeName(a[0], arrayDims, chanDirChain, keyDims);
            // An array whose length nothing carried names it unknown, [?]T: the managed array<T> has no length, and
            // the old "[]T" was a slice's name, a different Go type (P2-DIMS-FOLLOWON 3b). Go never prints [?], so
            // the name is still wrong against Go; it is never confusable with a slice, and it never throws.
            if (gd == typeof(array<>)) return "[?]" + GoTypeName(a[0]);
            // A MAP descriptor's positional dims are its ELEMENT's and its key dims are its KEY's —
            // the two accessors, each fed from the slot that reaches it, so
            // `map[[2]string][2]*float64` renders both lengths instead of neither.
            if (gd == typeof(map<,>)) return "map[" + GoTypeName(a[0], keyDims) + "]" + GoTypeName(a[1], arrayDims);
            // (The bidirectional channel case that used to sit here is gone: the unified arm at the
            //  top of this method now handles every direction, so reaching here with a channel was
            //  no longer possible and a dead arm is a false-green seed.)
        }

        // A pointer descriptor's dims are the POINTEE's, unshifted (the same rule Elem() hands the
        // cargo down by) — so `*[10]int` renders its array, not `*[]int`. The channel direction and
        // the map key dims ride down the same way, so `*chan<- string` keeps its arrow and
        // `*map[[2]string]V` keeps its key length. Resolved by the base-chain walk (fix W) so a
        // per-kind subclass instance names the same `*T` its declared type does.
        if (TryBoxPointee(t, out Type? pointee)) return "*" + GoTypeName(pointee, arrayDims, chanDirChain, keyDims);

        // An UNNAMED func type renders STRUCTURALLY, exactly as an unnamed struct does — `func()`,
        // `func(*testing.T)`, `func(int, ...string) (bool, error)`. A Go DEFINED func type keeps its
        // name, and the two are told apart by the SAME test every other named type uses: a defined
        // func type is emitted as a `delegate` nested in its `<pkg>_package` class
        // (`http.HandlerFunc`), while an unnamed one lands on a BCL/golib delegate family
        // (`Action<ж<T>>`, `Func<…>`, the variadic `Funcꓸꓸꓸ`/`Actionꓸꓸꓸ`) that no Go package
        // declares. Without this arm the family's own C# name leaked out of `%v`/`%T` —
        // `Sprintf("%#v", TestFmtInterface)` printed ``(Action`1)(0x…)`` where Go prints
        // `(func(*testing.T))(0x…)`.
        if (isUnnamedFuncType(t))
            return goFuncTypeString(t);

        // A generated interface-implementation adapter stands in for the Go dynamic value it
        // wraps: a pointer-sourced ж-adapter renders as Go's *T, a value-sourced ᴠ-adapter as
        // the wrapped struct type itself — never as the adapter class.
        if (TryAdapterWrappedType(t, out Type? wrapped, out bool pointerSourced))
            return pointerSourced ? "*" + GoTypeName(wrapped) : GoTypeName(wrapped);

        // An UNNAMED struct type has no Go name to report, so Go renders it STRUCTURALLY —
        // `struct { X int; y int }`. golib's EmptyStruct IS Go's `struct{}`, and the converter
        // LIFTS every other anonymous struct into a named C# type stamped [GoType("dyn")]; that
        // stamp is what distinguishes a lift from an ordinary declared struct, whose Go name is
        // its own. Without this arm the lift's synthesized C# name leaked out of
        // reflect.Type.String()/%T — go/ast's TestPrint reported `ast_internal_test.typeᴛ1`.
        // A lift that ALSO carries [GoLocalName] is not anonymous at all: it is a NAMED
        // function-local type (`type Person struct{...}` inside a func), which Go renders by
        // name — the stamp GoQualifiedName prefers — so the structural arm must skip it
        // (guarded by GolibTests' ALiftedTypesLocalNameStampIsNotReReadPerCall).
        if (t == typeof(EmptyStruct))
            return "struct {}";

        if (t.IsValueType && goLocalNameOf(t) is null && goTypeMarkerOf(t) is { Definition: "dyn" })
            return goStructTypeString(t);

        // An anonymous INTERFACE lift is the struct lift's rule one type category over: the same
        // [GoType("dyn")] stamp, and Go renders it structurally — `interface { F() }` — never by
        // the lifted C# identifier (internal/reflectlite's TestNames measured `typeᴛ30` escaping
        // from Name(), which is this method's output with the qualifier trimmed).
        if (t.IsInterface && goLocalNameOf(t) is null && goTypeMarkerOf(t) is { Definition: "dyn" })
            return goInterfaceTypeString(t);

        return GoQualifiedName(t);
    }

    /// <summary>
    /// Whether a managed <see cref="Type"/> stands for a Go DEFINED (named) type — the gate behind
    /// <c>reflect.Type.Name()</c>, which reports a name for a defined type and <c>""</c> for every
    /// other one. This is the managed reconstruction of the descriptor bit Go's own
    /// <c>rtype.Name()</c> consults, <c>abi.Type.HasName()</c>.
    /// </summary>
    /// <remarks>
    /// Mirrors <see cref="GoTypeName"/> ARM FOR ARM, and has to: <c>Name()</c> is that method's
    /// output with the package qualifier trimmed off, so the two disagreeing would let a type report
    /// a name it does not have — or hide one it does. False for exactly the arms that render Go
    /// STRUCTURALLY (the raw golib containers <c>[]T</c>/<c>[N]T</c>/<c>map[K]V</c>/<c>chan T</c>/
    /// <c>*T</c>, <c>interface {}</c>, <c>struct {}</c>, an anonymous-struct lift, and the
    /// pointer-sourced adapter that stands for <c>*T</c>); true everywhere else — including the
    /// predeclared scalars, since Go's <c>int</c> IS a named type, and, the case this exists for, a
    /// DEFINED type whose underlying type is a composite.
    ///
    /// That last case is the whole point, and it is why the test cannot be
    /// <c>ElementType(t) is null</c> — which is what stood in <c>rtype.Name()</c> until 2026-08-11.
    /// A named container HAS an element type exactly as the unnamed one does, so that proxy answered
    /// <c>""</c> for <c>type testSET []int</c> while <c>PkgPath()</c>, reading the same managed
    /// nesting, correctly answered <c>"main"</c>. encoding/asn1's <c>getUniversalType</c> chooses
    /// between SEQUENCE and SET on <c>strings.HasSuffix(t.Name(), "SET")</c> and nothing else, so
    /// the entire visible symptom was one byte: <c>30</c> where Go writes <c>31</c>. Guarded by the
    /// ReflectStructTagCopy behavioral test, which pairs every named shape with its unnamed control.
    /// </remarks>
    public static bool HasGoName(Type? t)
    {
        if (t is null)
            return false;

        // Go's empty interface is an unnamed type.
        if (t == typeof(object))
            return false;

        // The raw golib containers ARE Go's unnamed composites. A DEFINED container type is a
        // converted wrapper struct that merely IMPLEMENTS one of the container interfaces, so it
        // never matches here — which is the distinction the old element-type proxy could not draw.
        if (t.IsGenericType)
        {
            Type gd = t.GetGenericTypeDefinition();

            if (gd == typeof(slice<>) || gd == typeof(array<>) || gd == typeof(map<,>) ||
                gd == typeof(channel<>))
                return false;
        }

        // A ж box at any depth is unnamed too (fix W — a per-kind subclass instance must not fall
        // past this arm and claim a Go name it does not have; the asn1 SET/SEQUENCE class). The
        // M-before-W order holds here in the EXEMPTION polarity: @unsafe.Pointer's chain carries
        // ж<uintptr>, but it is Go's one NAMED pointer type ("unsafe.Pointer") and must keep
        // answering true through the fall-through, as it always has.
        if (!typeof(IUnsafePointer).IsAssignableFrom(t) && TryBoxPointee(t, out _))
            return false;

        // An adapter renders as what it stands for (R10): a pointer-sourced one as the unnamed
        // `*T`, a value-sourced one as the struct it wraps — whose own name is then the answer.
        if (TryAdapterWrappedType(t, out Type? wrapped, out bool pointerSourced))
            return !pointerSourced && HasGoName(wrapped);

        // `struct {}` and every lifted anonymous struct render structurally; a lift that carries
        // [GoLocalName] is a NAMED function-local type and keeps its name, matching GoTypeName.
        if (t == typeof(EmptyStruct))
            return false;

        if ((t.IsValueType || t.IsInterface) && goLocalNameOf(t) is null && goTypeMarkerOf(t) is { Definition: "dyn" })
            return false;

        // An unnamed func type renders structurally, so it has no name — the same arm GoTypeName
        // grew for it. A DEFINED func type is a delegate the converter declared inside a
        // `<pkg>_package` class and keeps its name here, as it does there.
        if (isUnnamedFuncType(t))
            return false;

        return true;
    }

    /// <summary>
    /// Whether a managed type is a Go UNNAMED func type — a delegate that no converted package
    /// declares, i.e. one of the BCL/golib delegate families the converter uses to spell a func
    /// type it has no name for.
    /// </summary>
    /// <remarks>
    /// A Go DEFINED func type (<c>type HandlerFunc func(ResponseWriter, *Request)</c>) IS emitted
    /// as its own <c>delegate</c> nested in the declaring <c>&lt;pkg&gt;_package</c> class, so the
    /// declaring-class test is exact for both directions and needs no name parsing. The residual
    /// is stated rather than hidden: a defined METHODLESS func type the converter renders inline as
    /// its base delegate family is indistinguishable from an unnamed one here, and reports the
    /// unnamed answer — the conservative direction, and the same "describe the type the bridge can
    /// actually build a descriptor for" rule <c>ChanDir</c> settles on.
    /// </remarks>
    private static bool isUnnamedFuncType(Type t)
    {
        return typeof(Delegate).IsAssignableFrom(t) && goPackageNameOf(t.DeclaringType).Length == 0;
    }

    /// <summary>
    /// Go's structural spelling of an unnamed func type — the text <c>reflect.Type.String()</c>
    /// reports for a func type literal.
    /// </summary>
    /// <remarks>
    /// Built from <see cref="TryFuncShape"/>, the SAME projection <c>rtype.NumIn</c>/<c>In</c>/
    /// <c>NumOut</c>/<c>Out</c>/<c>IsVariadic</c> read, so the name a func type reports and the
    /// signature it hands out cannot disagree. Go's format, verified against the toolchain:
    /// <c>func(</c> + the inputs joined by <c>", "</c> + <c>)</c>, the variadic tail written
    /// <c>...T</c> over its ELEMENT type; then nothing for no results, <c>" T"</c> for one, and
    /// <c>" (T, U)"</c> for several.
    /// </remarks>
    private static string goFuncTypeString(Type t) => goFuncTypeString(t, null, null, null, null);

    // A position's channel direction, when the descriptor carries one, names it through the channel arm
    // (GoTypeName's GoChanDir overload). Its array dims, when carried, name its length, passed as the position
    // descriptor's own dims (unshifted through a slice, pointer, map element or channel, as In(i) hands them down).
    // A func-typed position whose signature the cargo carries prints that signature's own lengths, as In(i).In(j) reads.
    private static string funcPositionName(Type type, GoChanDir[]? dirs, int i, nint[]? dims, GoSigDims? nested)
    {
        if (nested is not null && isUnnamedFuncType(type))
            return goFuncTypeString(type, null, null, nested.Ins, nested);

        GoChanDir dir = dirs is not null && i < dirs.Length ? dirs[i] : GoChanDir.Unstamped;
        return dir == GoChanDir.Unstamped ? GoTypeName(type, dims) : GoTypeName(type, dims, dir);
    }

    private static string goFuncTypeString(Type t, GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs, nint[]?[]? funcParamDims, GoSigDims? funcSig)
    {
        if (!TryFuncShape(t, out Type[]? ins, out Type[]? outs, out bool isVariadic))
            return "func()";

        StringBuilder builder = new("func(");

        for (int i = 0; i < ins.Length; i++)
        {
            if (i > 0)
                builder.Append(", ");

            nint[]? dims = funcParamDims is not null && i < funcParamDims.Length ? funcParamDims[i] : null;

            // The variadic slice's dims are its element's (a slice passes them unshifted).
            if (isVariadic && i == ins.Length - 1)
                builder.Append("...").Append(GoTypeName(ElementType(ins[i]), dims));
            else
                builder.Append(funcPositionName(ins[i], funcInChanDirs, i, dims, GoSigDims.InSigOf(funcSig, i)));
        }

        builder.Append(')');

        if (outs.Length == 1)
        {
            builder.Append(' ').Append(funcPositionName(outs[0], funcOutChanDirs, 0, GoSigDims.OutDimsOf(funcSig, 0), GoSigDims.OutSigOf(funcSig, 0)));
        }
        else if (outs.Length > 1)
        {
            builder.Append(" (");

            for (int i = 0; i < outs.Length; i++)
            {
                if (i > 0)
                    builder.Append(", ");

                builder.Append(funcPositionName(outs[i], funcOutChanDirs, i, GoSigDims.OutDimsOf(funcSig, i), GoSigDims.OutSigOf(funcSig, i)));
            }

            builder.Append(')');
        }

        return builder.ToString();
    }

    /// <summary>
    /// Go's structural spelling of an unnamed struct type — the text
    /// <c>reflect.Type.String()</c> reports for a type literal.
    /// </summary>
    /// <remarks>
    /// Built from <see cref="GoFields"/>, the SAME projection <c>NumField</c>/<c>Field</c> and the
    /// value side read, so the name a type reports and the fields it hands out cannot disagree. Go's
    /// format, verified against the toolchain: <c>struct {}</c> when empty, otherwise
    /// <c>struct { </c> + <c>Name Type</c> members joined by <c>"; "</c> + <c> }</c>; an EMBEDDED
    /// field contributes its type alone, and a tagged field appends the Go-quoted tag.
    /// </remarks>
    private static string goStructTypeString(Type t)
    {
        GoFieldInfo[] fields = GoFields(t);

        if (fields.Length == 0)
            return "struct {}";

        StringBuilder builder = new("struct { ");

        for (int i = 0; i < fields.Length; i++)
        {
            if (i > 0)
                builder.Append("; ");

            string fieldType = GoTypeName(fields[i].DescriptorSelf ?? fields[i].Type, fields[i].ArrayDims);

            // An ordinary field may have the name of its type (`struct{ Inner Inner }`), and an embed's name may differ from
            // the type's text (`struct{ byte }` prints uint8), so only the field's own mark tells the two apart.
            if (!fields[i].Embedded)
                builder.Append(fields[i].Name).Append(' ');

            builder.Append(fieldType);

            if (fields[i].Tag.Length > 0)
                builder.Append(' ').Append(quoteGoTag(fields[i].Tag));
        }

        return builder.Append(" }").ToString();
    }

    /// <summary>
    /// Go's structural spelling of an unnamed interface type — the text
    /// <c>reflect.Type.String()</c> reports for an interface literal the converter lifted.
    /// </summary>
    /// <remarks>
    /// Methods are gathered flattened (Go flattens embedded interfaces) and rendered in sorted
    /// order, which is the descriptor order Go's own String() walks. Signatures render types
    /// only — parameter names are not in Go's descriptors either — in goFuncTypeString's format:
    /// a ValueTuple return is Go's multi-result list, a params-array tail is Go's variadic.
    /// Property accessors and other special-name members are skipped; a converted Go interface
    /// declares methods alone.
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static string goInterfaceTypeString(Type t)
    {
        List<System.Reflection.MethodInfo> methods = [];

        // An M:N twin member (the opt-in GoTwinsIface=default shape writes `Mꞏtwin` onto the interface) is never a Go
        // method, so `%T` never prints it (golib.TypeExtensions.IsTwinMember).
        foreach (System.Reflection.MethodInfo method in t.GetMethods())
        {
            if (!method.IsSpecialName && !golib.TypeExtensions.IsTwinMember(method))
                methods.Add(method);
        }

        foreach (Type embedded in t.GetInterfaces())
        {
            foreach (System.Reflection.MethodInfo method in embedded.GetMethods())
            {
                if (!method.IsSpecialName && !golib.TypeExtensions.IsTwinMember(method))
                    methods.Add(method);
            }
        }

        if (methods.Count == 0)
            return "interface {}";

        // Sorted by the BARE name, and the package qualification below is applied afterwards, as a
        // rendering step only. That order is measured, not assumed: Go prints
        // `interface { zlib.aaa(); main.zzz() }` for an interface embedding an unexported `aaa` from
        // one package beside an unexported `zzz` from another — bare order (aaa, zzz), not qualified
        // order (main.zzz, zlib.aaa). Sorting the qualified strings would reverse that pair.
        methods.Sort(static (a, b) => string.CompareOrdinal(a.Name, b.Name));

        StringBuilder builder = new("interface { ");
        HashSet<string> written = [];

        foreach (System.Reflection.MethodInfo method in methods)
        {
            // A Go method set holds a method once, whichever of the embedded interfaces declare it. The C# interface
            // has it once for each base that declares it, and once more where the converter declares it again with
            // `new` so that a call is not ambiguous.
            string methodName = goInterfaceMethodName(method, t);

            if (!written.Add(methodName))
                continue;

            if (written.Count > 1)
                builder.Append("; ");

            System.Reflection.ParameterInfo[] parameters = method.GetParameters();

            builder.Append(methodName).Append('(');

            for (int j = 0; j < parameters.Length; j++)
            {
                if (j > 0)
                    builder.Append(", ");

                if (j == parameters.Length - 1 && parameters[j].GetCustomAttributes(typeof(ParamArrayAttribute), false).Length > 0)
                    builder.Append("...").Append(GoTypeName(ElementType(parameters[j].ParameterType)));
                else
                    builder.Append(GoTypeName(parameters[j].ParameterType));
            }

            builder.Append(')');

            Type returnType = method.ReturnType;

            if (returnType != typeof(void))
            {
                if (returnType.IsGenericType && returnType.FullName?.StartsWith("System.ValueTuple", StringComparison.Ordinal) == true)
                {
                    Type[] results = returnType.GetGenericArguments();

                    builder.Append(" (");

                    for (int j = 0; j < results.Length; j++)
                    {
                        if (j > 0)
                            builder.Append(", ");

                        builder.Append(GoTypeName(results[j]));
                    }

                    builder.Append(')');
                }
                else
                {
                    builder.Append(' ').Append(GoTypeName(returnType));
                }
            }
        }

        return builder.Append(" }").ToString();
    }

    /// <summary>
    /// Go's <c>strconv.Quote</c> of a struct tag, which is how a tag appears inside a struct type's
    /// string. Tags are printable text by convention, where Quote escapes only the quote and the
    /// backslash; the C0 controls carry Go's own escapes so an unconventional tag still round-trips.
    /// </summary>
    private static string quoteGoTag(string tag)
    {
        StringBuilder builder = new("\"");

        foreach (char c in tag)
        {
            switch (c)
            {
                case '"': builder.Append("\\\""); break;
                case '\\': builder.Append("\\\\"); break;
                case '\a': builder.Append("\\a"); break;
                case '\b': builder.Append("\\b"); break;
                case '\f': builder.Append("\\f"); break;
                case '\n': builder.Append("\\n"); break;
                case '\r': builder.Append("\\r"); break;
                case '\t': builder.Append("\\t"); break;
                case '\v': builder.Append("\\v"); break;
                default:
                    if (c < 0x20 || c == 0x7F)
                        builder.Append("\\x").Append(((int)c).ToString("x2"));
                    else
                        builder.Append(c);
                    break;
            }
        }

        return builder.Append('"').ToString();
    }

    private static readonly ConcurrentDictionary<Type, GoLocalNameAttribute?> s_goLocalNames = new();

    /// <summary>The type's own <c>[GoLocalName]</c> stamp, or <c>null</c> when it carries none.</summary>
    /// <remarks>Memoized per type for the reason given on <see cref="goTypeMarkerOf"/>.</remarks>
    private static GoLocalNameAttribute? goLocalNameOf(Type t)
    {
        return s_goLocalNames.GetOrAdd(t, static type =>
            type.GetCustomAttributes(typeof(GoLocalNameAttribute), false) is [GoLocalNameAttribute localName] ? localName : null);
    }

    private static readonly ConcurrentDictionary<Type, string> s_goPackageNames = new();

    /// <summary>
    /// The GO package name a converted type's declaring class stands for, or <c>""</c> when the
    /// class is not a package class at all.
    /// </summary>
    /// <remarks>
    /// The class's own <c>[GoPackage]</c> stamp is the authority; trimming <c>_package</c> off the
    /// class NAME is only a fallback for a hand-written class that carries no stamp. The two agree
    /// for every ordinary converted package, and where they disagree the stamp is right: a `-tests`
    /// white-box bridge is class <c>binary_internal_test_package</c> yet stamped
    /// <c>[GoPackage("binary")]</c>, because the internal <c>_test.go</c> declarations it hosts are
    /// Go-declared in <c>package binary</c> — which is what <c>reflect</c> must report
    /// (<c>binary.Person</c>, not <c>binary_internal_test.Person</c>: encoding/binary's
    /// TestNoFixedSize asserts the type name inside an error string, and TestSizeAllocs names its
    /// subtests from it). Memoized per declaring type for the reason given on
    /// <see cref="goTypeMarkerOf"/> — this sits under every <c>GoTypeName</c>/<c>PkgPath</c> read.
    /// </remarks>
    private static string goPackageNameOf(Type? decl)
    {
        if (decl is null)
            return "";

        return s_goPackageNames.GetOrAdd(decl, static type =>
        {
            if (!type.Name.EndsWith(PackageSuffix, StringComparison.Ordinal))
                return "";

            if (type.GetCustomAttributes(typeof(GoPackageAttribute), false) is [GoPackageAttribute marker] &&
                marker.PackageName.Length > 0)
                return marker.PackageName;

            return type.Name[..^PackageSuffix.Length];
        });
    }

    // The package-qualified Go name of a converted named type: a converted type is nested in a
    // `<pkg>_package` class, so `go.main_package.Point` → `main.Point`. A lifted function-local
    // type prefers its stamped original Go name ([GoLocalName] — `binary.Person`, never the
    // lifted `TestNoFixedSize_Person`). A Δ-collision rename (ΔHandle) strips the marker; a type
    // with no `_package` declaring class falls back to its bare name.
    // Go QUALIFIES an interface's UNEXPORTED method names with their package in the type string --
    // `interface { B(); main.a(int) string }` -- and never qualifies an exported one. The package is
    // part of an unexported method's identity, because only its own package can satisfy it.
    //
    // The package taken is the METHOD's, not the interface's, which is what makes an embedded
    // interface from another package render as its own: `interface { zlib.aaa(); main.zzz() }`.
    private static string goInterfaceMethodName(System.Reflection.MethodInfo method, Type owner)
    {
        string name = method.Name;

        if (isExportedGoName(name))
            return name;

        Type? declaringPackage = method.DeclaringType?.DeclaringType ?? owner.DeclaringType;

        return goPackageNameOf(declaringPackage) is { Length: > 0 } packageName
            ? packageName + "." + name
            : name;
    }

    // Go's own rule, and it is about a RUNE: a name is exported iff its first rune is an upper-case
    // letter (`unicode.IsUpper`). Decoding a whole rune rather than reading `name[0]` is what keeps a
    // surrogate pair from being judged by its high half, and it answers the underscore-initial case
    // -- unexported in Go -- correctly for free.
    private static bool isExportedGoName(string name)
    {
        if (name.Length == 0)
            return false;

        return Rune.DecodeFromUtf16(name, out Rune first, out _) == System.Buffers.OperationStatus.Done &&
               Rune.IsUpper(first);
    }

    private static string GoQualifiedName(Type t)
    {
        string name = goBareTypeName(t);

        if (goPackageNameOf(t.DeclaringType) is { Length: > 0 } packageName)
            return t_typeArgumentDepth > 0 ? GoPackagePath(t) + "." + name + localTypeNumber(t) : packageName + "." + name;

        return name;
    }

    // Nonzero while goTypeArgumentName renders a type ARGUMENT: every defined type inside it, at any depth, is
    // qualified by import path. Per thread, because the rendering is a synchronous recursion through GoTypeName.
    [ThreadStatic]
    private static int t_typeArgumentDepth;

    // The UNQUALIFIED Go name of a converted named type — GoQualifiedName without the package
    // prefix. An INSTANTIATED generic type replaces the CLR arity spelling (`B`1`) with Go's
    // bracket instantiation (`B[<args>]`), each type argument qualified by IMPORT PATH per
    // goTypeArgumentName — which is what makes rtype.Name()'s trim-at-the-last-dot-outside-
    // brackets recover Go's exact `B[internal/reflectlite_test.A]`.
    private static string goBareTypeName(Type t)
    {
        string name = t.Name;

        // A lifted function-local type's [GoLocalName] IS its Go name, so no marker is removed from it.
        // One written in a generic function has the function's type arguments in Go, `item[int]`, and
        // the C# type has those it mentions, so its arity suffix is kept for the arguments below.
        // Any other type takes its [GoName] stamp when the Go name starts with Δ, or loses the
        // converter's leading rename marker. The stamp carries no CLR arity suffix: keep the emitted one
        // so an instantiated generic still renders its type arguments below.
        if (goLocalNameOf(t) is { } localName)
        {
            int arity = name.IndexOf('`');

            name = arity >= 0 ? localName.Name + name[arity..] : localName.Name;
        }
        else if (name.StartsWith(ShadowVarMarker, StringComparison.Ordinal))
        {
            int arity = name.IndexOf('`');
            string suffix = arity >= 0 ? name[arity..] : "";

            name = GoNameAttribute.GoNameOf(t, arity >= 0 ? name[..arity] : name) + suffix;
        }

        if (t.IsGenericType && !t.IsGenericTypeDefinition)
        {
            int arity = name.IndexOf('`');

            if (arity >= 0)
            {
                StringBuilder builder = new(name[..arity]);
                Type[] args = t.GetGenericArguments();

                builder.Append('[');

                if (goTypeArgsOf(t, args) is { } goArgs)
                {
                    builder.Append(goArgs);
                }
                else
                {
                    int enclosing = goLocalNameOf(t)?.Enclosing ?? 0;

                    for (int i = 0; i < args.Length; i++)
                    {
                        if (i > 0)
                            builder.Append(i == enclosing ? ';' : ',');

                        builder.Append(goTypeArgumentName(args[i]));
                    }
                }

                name = builder.Append(']').ToString();
            }
        }

        return name;
    }

    // A type declared through the pointer-method idiom (`Box[T any, PT interface{ *T; M() }]`) does
    // not carry Go's type arguments: its C# type drops PT or holds a shape witness in its place. The
    // converter stamps the Go list on the definition ([GoTypeArgs("T", "*T")]), each entry a C# type
    // parameter by name or a pointer to one, so the instantiation renders as Go's `Box[main.Label,
    // *main.Label]`. Null when the definition carries no stamp, or names a parameter it does not have.
    private static string? goTypeArgsOf(Type t, Type[] args)
    {
        Type definition = t.GetGenericTypeDefinition();

        if (definition.GetCustomAttribute<GoTypeArgsAttribute>(inherit: false) is not { } stamp)
            return null;

        Type[] parameters = definition.GetGenericArguments();
        StringBuilder builder = new();

        for (int i = 0; i < stamp.Args.Length; i++)
        {
            string entry = stamp.Args[i];
            bool pointer = entry.StartsWith('*');
            string parameterName = pointer ? entry[1..] : entry;
            int index = System.Array.FindIndex(parameters, parameter => parameter.Name == parameterName);

            if (index < 0 || index >= args.Length)
                return null;

            if (i > 0)
                builder.Append(',');

            if (pointer)
                builder.Append('*');

            // The length of an unnamed array argument is in the type's array-dims companion: `stack<array<nint>, ᴀ2>`.
            int companion = System.Array.FindIndex(parameters, parameter => parameter.Name == parameterName + "ᴀ");

            if (!pointer && companion >= 0 && companion < args.Length && dimsOfCompanion(args[companion]) is { Length: > 0 } dims)
                builder.Append(goTypeArgumentName(args[index], dims));
            else
                builder.Append(goTypeArgumentName(args[index]));
        }

        return builder.ToString();
    }

    // The dims that an array-dims companion names (IGoArrayDims): its public static property.
    private static nint[]? dimsOfCompanion(Type companion) =>
        typeof(IGoArrayDims).IsAssignableFrom(companion) ? companion.GetProperty(nameof(IGoArrayDims.Dims))?.GetValue(null) as nint[] : null;

    // Go qualifies the type ARGUMENTS of an instantiated type by IMPORT PATH, never by package
    // name — `B[internal/reflectlite_test.A]`, verified against the toolchain by reflectlite's
    // TestNames. A predeclared or unnamed argument keeps its ordinary Go spelling (`B[int]`,
    // `B[[]byte]`), and nesting recurses through the same rule, into an unnamed argument too:
    // `B[[]example/lib.Item]`, `B[map[string]*example/lib.Item]`.
    //
    // A pointer-sourced adapter stands for *T here as everywhere (R10, TryAdapterWrappedType), and a
    // self-referential CONSTRAINT PROXY is the one adapter that reaches a type argument: Go's
    // `lib.Ord2[*elem.Node]` is `lib.Ord2<lib.жLesser<elem.Node>>`. Nested in its package class, the
    // proxy has a package path of its own, so it is unwrapped before the path is read.
    private static string goTypeArgumentName(Type t, nint[]? dims = null)
    {
        if (TryAdapterWrappedType(t, out Type? wrapped, out bool pointerSourced) && pointerSourced)
            return "*" + goTypeArgumentName(wrapped);

        string path = GoPackagePath(t);

        // A lifted anonymous struct or interface sits in a package class, so it has a path, and has no Go name: it renders
        // structurally as well (`main.Plain[struct { X example/lib.Item }]`), never by its lifted C# name.
        if (path.Length == 0 || !HasGoName(t))
        {
            // An unnamed argument (`*lib.Item`, `[]lib.Item`, `map[string]*lib.Item`, `func(*lib.Item)`, a struct
            // literal) renders structurally, and Go qualifies every defined type inside it by import path as well:
            // `main.Plain[[]example/lib.Item]`. GoQualifiedName reads the depth, so the whole recursion follows it.
            t_typeArgumentDepth++;

            try
            {
                return dims is null ? GoTypeName(t) : GoTypeName(t, dims);
            }
            finally
            {
                t_typeArgumentDepth--;
            }
        }

        return path + "." + goBareTypeName(t) + localTypeNumber(t);
    }

    // Go tells a function-local type inside a type argument from another of its name by a number, `main.G[main.loc·1]`.
    private static string localTypeNumber(Type t) => goLocalNameOf(t) is { Number: > 0 } local ? $"·{local.Number}" : "";

    /// <summary>
    /// The Go IMPORT PATH of the package that DEFINES a converted named type
    /// (<c>go.encoding.gob_package.N2</c> → <c>"encoding/gob"</c>) — <c>reflect.Type.PkgPath</c>.
    /// Empty for a type that is not a defined Go type: a primitive, a raw container
    /// (<c>slice&lt;T&gt;</c> / <c>map&lt;K,V&gt;</c> / <c>ж&lt;T&gt;</c>), or anything not nested in a
    /// <c>&lt;pkg&gt;_package</c> class — exactly Go's rule that only a DEFINED type has a package path.
    /// </summary>
    /// <remarks>
    /// Derived from the managed nesting, which is where the converter puts the package identity: the
    /// declaring class names the package and the enclosing namespace names its parent directories
    /// (<c>go</c> is the emission root). Where that derivation cannot reproduce the path — a '.'
    /// inside a segment, a major-version directory, a package name that differs from its directory —
    /// the converter stamps the class with the verbatim path (<see cref="GoPackageAttribute.ImportPath"/>),
    /// which <see cref="GoPackageClassPath"/> reads first.
    /// </remarks>
    public static string GoPackagePath(Type? t)
    {
        return t is null ? "" : GoPackageClassPath(t.DeclaringType);
    }

    /// <summary>
    /// The Go IMPORT PATH a <c>&lt;pkg&gt;_package</c> CLASS itself stands for — the same answer
    /// <see cref="GoPackagePath"/> gives for a type nested in it, reachable when what is in hand
    /// is the package class (an extension METHOD's declaring type) rather than a nested type.
    /// Empty for a class that is not a package class at all — a hand-written golib type has no
    /// Go package identity.
    /// </summary>
    public static string GoPackageClassPath(Type? packageClass)
    {
        if (goPackageNameOf(packageClass) is not { Length: > 0 } pkg)
            return "";

        // The stamped VERBATIM path outranks the derivation below, which cannot see a '.' inside a
        // segment, a major-version directory, or a name that differs from its directory. The converter
        // stamps it exactly where this derivation would not reproduce the path.
        if (GoPackageImportPathOf(packageClass) is { } verbatim)
            return verbatim;

        string ns = packageClass!.Namespace ?? "";

        if (ns.Length > EmissionRootNamespace.Length + 1 && ns.StartsWith(EmissionRootNamespace + ".", StringComparison.Ordinal))
            return ns[(EmissionRootNamespace.Length + 1)..].Replace('.', '/') + "/" + pkg;

        return pkg;
    }

    private static readonly ConcurrentDictionary<Type, string?> s_goPackageImportPaths = new();

    /// <summary>
    /// The verbatim Go import path stamped on a package class (<see cref="GoPackageAttribute.ImportPath"/>),
    /// or null when the class carries none — in which case the namespace-plus-name derivation is exact.
    /// </summary>
    /// <remarks>
    /// The ONE reader of the stamp. Every package-path decoder consults it first — this file's
    /// <see cref="GoPackageClassPath"/>, <see cref="GoSyntheticPC"/>'s function names and the runtime's
    /// frame names — so reflect and runtime can never disagree about a package's path. Memoized per
    /// class for the attribute-read cost recorded on <see cref="goTypeMarkerOf"/>.
    /// </remarks>
    internal static string? GoPackageImportPathOf(Type? packageClass)
    {
        if (packageClass is null)
            return null;

        return s_goPackageImportPaths.GetOrAdd(packageClass, static type =>
            type.GetCustomAttributes(typeof(GoPackageAttribute), false) is [GoPackageAttribute { ImportPath: { Length: > 0 } importPath }]
                ? importPath
                : null);
    }

    // The namespace every converted package is emitted under; its dotted tail mirrors the import
    // path's parent directories (go.encoding.gob_package ⇒ "encoding/gob").
    private const string EmissionRootNamespace = "go";
}
