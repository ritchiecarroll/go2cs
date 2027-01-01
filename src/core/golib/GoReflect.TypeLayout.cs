// GoReflect.TypeLayout.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;
using static go2cs.Symbols;

namespace go;

// ---------------------------------------------------------------------------------------------
// TYPE LAYOUT — the SHAPE facts a Go type descriptor carries: size, alignment, array dimensions,
// and a func's parameter and result lists.
//
// WHAT LIVES HERE
//   `GoSizeOf`/`GoAlignOf` (what gets stamped into a synthesized descriptor's `Size_`/`Align_`),
//   the array-dimension recovery those need, and `TryFuncShape` (`rtype.NumIn`/`In`/`NumOut`/
//   `Out`/`IsVariadic`, and `Value.Call`'s argument marshalling).
//
// THESE ARE GO'S NUMBERS, NOT THE CLR'S — THAT IS THE WHOLE POINT
//   `GoSizeOf` returns the amd64 size of the GO type, computed from Go's own rules, and it has to,
//   because the managed representation's real size is unrelated: a Go `[]T` is 24 bytes while
//   `slice<T>` is 32; a Go `[2]byte` is 2 while `array<byte>` is one reference to a backing store.
//   (`@string` happens to be 16 bytes like a Go `string` now that it carries an offset/length
//   window, but that is a coincidence of the window's shape, not something a caller may rely on.)
//   Anything that reads a size and expects Go's answer — encoding/binary's `sizeof` is the
//   demonstrated consumer — would get nonsense from `Marshal.SizeOf` or `Unsafe.SizeOf`. Struct
//   sizes follow Go's alignment rules over the PROJECTED Go fields (see GoReflect.FieldAccess.cs),
//   which is best-effort composite fidelity and recorded as such.
//
// THE WALK DESCENDS ONLY THROUGH STRUCTS AND ARRAYS, WHICH IS WHAT MAKES IT FINITE
//   Every other kind is a fixed-size header and is answered without looking inside it — a pointer,
//   slice, map, chan, interface or func field is 8/24/8/8/16/8 bytes whatever it refers to. That is
//   Go's own layout rule, and it is the entire termination argument: only value types recurse, and
//   C# forbids a value type from containing itself (CS0523). It held only once `KindOf` stopped
//   calling an unrecognized managed REFERENCE a struct — until 2026-08-15 a `sync.Mutex`'s
//   `SemaphoreSlim` gate sent this walk into the BCL's own object graph (`SemaphoreSlim` →
//   `TaskNode` → `TaskNode`), where it exhausted the stack and killed the process.
//
//   UNIFIED 2026-08-09 (r56a): `unsafe.Sizeof` now answers through THIS rule too (see
//   core/unsafe/unsafe.cs), so a Go size has one definition in the runtime rather than two. The
//   named consumer the deferral (I2.R R-14) was waiting for arrived as three packages at once —
//   debug/macho, internal/xcoff and go/internal/gccgoimporter all reach `unsafe.Sizeof` through
//   `internal/saferio.SliceCap[E]` with E bound to a managed type, where the old `Marshal.SizeOf`
//   rule does not merely disagree with Go, it throws.
//
// WHY DIMENSIONS ARE RECOVERED FROM A VALUE AND NOT READ FROM THE TYPE
//   `array<T>` carries its element type and not its LENGTH, so the managed type alone cannot tell
//   `[4]T` from `[]T` — which is why size, name and zero-construction all take an optional dims
//   vector rather than deriving one. Dims come from a live value (walking the first element for the
//   nested case) or, for a struct FIELD, from a cached zero instance of the declaring struct: the
//   converter emits the Go dimension as a field initializer (`= new(4)`, nested
//   `new(128, () => new(4))`) that the generated parameterless constructor runs, so the dimension
//   is already sitting in the emitted C# and needs no attribute. An empty outer array is the one
//   case that stays unknowable — there is no first element to ask — and it answers `null` rather
//   than guessing.
//
//   A func PARAMETER is the position where neither source exists — no value, no initializer — and
//   the emitted delegate type is a bare `Func<array<byte>, bool>` that `func([32]byte) bool` and
//   `func([64]byte) bool` share. That one position therefore DOES need an attribute, and gets it:
//   the converter stamps `[GoArrayDims(32)]` on the parameter and `FuncParamDims` reads it back off
//   the delegate INSTANCE. See GoArrayDimsAttribute.
//
// FUNC SHAPE IS READ OFF `Invoke`, AND THE MULTI-RETURN RULE IS UNAMBIGUOUS
//   A `void` return is zero Go results; a `ValueTuple` return is Go's multi-return, unpacked to one
//   result per element; anything else is one result. That rule is safe precisely because a
//   converted Go struct is NEVER emitted as a `ValueTuple` — the converter mints a named struct —
//   so a tuple in return position can only have come from a multi-return signature. Variadic is
//   detected from the golib variadic delegate families, whose `params variadic<T>` tail is reported as
//   Go's `[]T`.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    // -------- Go sizes (descriptor Size_/Align_ stamping; binary's sizeof reads scalars only) --------

    /// <summary>
    /// The Go (amd64) size of the type <paramref name="t"/> represents, or -1 when it cannot be
    /// known (an array whose length the managed type does not carry). Struct sizes follow Go's
    /// alignment rules over the PROJECTED Go fields — best-effort composite fidelity, recorded;
    /// the demonstrated consumer (encoding/binary's sizeof) reads only the scalar kinds.
    /// <c>unsafe.Sizeof</c> answers through this same rule (unified 2026-08-09), so a descriptor's
    /// stamped size and an <c>unsafe.Sizeof</c> of the same type can never disagree.
    /// </summary>
    public static nint GoSizeOf(Type t, nint[]? arrayDims = null)
    {
        return TryGoSizeOf(t, arrayDims, out nuint size) && size <= (nuint)nint.MaxValue ? (nint)size : -1;
    }

    /// <summary>
    /// The Go (amd64) size of the type <paramref name="t"/> represents, as the UNSIGNED width Go
    /// itself uses, with derivability answered by the return value rather than by the size.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <see cref="GoSizeOf"/>'s <c>-1</c> answers TWO different questions, and they stop being the
    /// same question at 2^63: Go's size is a <c>uintptr</c> and a legal Go struct really does reach
    /// 2^64-3 (<c>reflect.TestStructOfTooLarge</c> builds exactly that from two half-address-space
    /// arrays), where a signed answer goes NEGATIVE and is indistinguishable from "not derivable".
    /// Every caller of the signed form read the sentinel as "unknown", so a huge type did not merely
    /// lose precision — <c>unsafe.Sizeof</c> fell back to the managed marshalled size, a synthesized
    /// descriptor left <c>Size_</c> unstamped, and <c>reflect.StructOf</c>/<c>ArrayOf</c> skipped the
    /// address-space guard the huge type was the whole point of.
    /// </para>
    /// <para>
    /// A size that overflows the address space is reported as NOT derivable rather than saturated:
    /// Go answers that case with a panic inside the type constructor, so the panic stays where Go
    /// puts it and this reports only what it can describe.
    /// </para>
    /// </remarks>
    public static bool TryGoSizeOf(Type t, nint[]? arrayDims, out nuint size)
    {
        return tryGoSizeOf(t, arrayDims, 0, out size);
    }

    private static bool tryGoSizeOf(Type t, nint[]? arrayDims, int depth, out nuint size)
    {
        size = 0;

        if (depth > MaxLayoutDepth)
            return false;

        switch (KindOf(t))
        {
            case Bool or Int8 or Uint8: size = 1; return true;
            case Int16 or Uint16: size = 2; return true;
            case Int32 or Uint32 or Float32: size = 4; return true;
            case Int or Uint or Int64 or Uint64 or Uintptr or Float64 or Complex64: size = 8; return true;
            case Complex128 or String or Interface: size = 16; return true;
            case Slice: size = 24; return true;
            case Pointer or UnsafePointer or Map or Chan or Func: size = 8; return true;
            case Array:
            {
                arrayDims ??= DeclaredArrayDims(t);

                if (arrayDims is not { Length: > 0 } || arrayDims[0] < 0)
                    return false;

                if (!tryGoSizeOf(ElementType(t)!, arrayDims.Length > 1 ? arrayDims[1..] : null, depth + 1, out nuint elemSize))
                    return false;

                nuint length = (nuint)arrayDims[0];

                if (elemSize != 0 && length > nuint.MaxValue / elemSize)
                    return false;

                size = elemSize * length;
                return true;
            }
            case Struct:
            {
                StructLayout layout = structLayoutOf(t, depth);
                size = layout.Size;
                return layout.Known;
            }
            default:
                return false;
        }
    }

    /// <summary>
    /// The Go (amd64) <c>PtrBytes</c> of the type <paramref name="t"/> represents — "the number of
    /// (prefix) bytes in the type that can contain pointers", which is what
    /// <c>abi.Type.Pointers()</c> tests and what the garbage collector would scan. 0 for a type that
    /// holds no pointer at all, and -1 when it cannot be known (the same unknowable-array case
    /// <see cref="GoSizeOf"/> reports, since one unknown element size makes the prefix a guess).
    /// </summary>
    /// <remarks>
    /// <para>
    /// It reads the SAME memoized struct pass as <see cref="GoSizeOf"/>, <see cref="GoAlignOf"/> and
    /// <see cref="GoFieldOffsets"/>, so a descriptor's stamped <c>Size_</c> and <c>PtrBytes</c> can
    /// never disagree about one type — the property that made this a sibling of those rather than a
    /// second layout model.
    /// </para>
    /// <para>
    /// The per-kind values are Go's own memory shapes, not C#'s: a <c>string</c> is {ptr, len} so its
    /// pointer prefix is ONE word while its size is two; a slice is {ptr, len, cap} so likewise 8 of
    /// 24; an interface is {type, data} and BOTH words are scanned, so 16 of 16. An array's prefix
    /// runs to the last element that can hold a pointer — <c>(n-1)*elemSize + elemPtrBytes</c>, and 0
    /// when the element holds none, which is why a <c>[1000]int</c> costs the collector nothing.
    /// A struct's prefix ends at its last pointer-bearing field, so it is the max of
    /// <c>offset + fieldPtrBytes</c> and 0 when no field qualifies.
    /// </para>
    /// <para>
    /// The demonstrated consumer is reflect's <c>funcLayout</c>: <c>addTypeBits</c> builds a frame's
    /// pointer bitmap from each parameter's <c>Kind()</c>, but returns immediately unless
    /// <c>Pointers()</c> is true, and <c>Pointers()</c> is exactly <c>PtrBytes != 0</c>. With
    /// PtrBytes unstamped every synthesized descriptor answered "I hold no pointers", so the stack
    /// bitmap came out empty and the frame's own PtrBytes — which funcLayout derives FROM that
    /// bitmap — was then zero as well, emptying the GC bitmap too.
    /// </para>
    /// </remarks>
    public static nint GoPtrBytesOf(Type t, nint[]? arrayDims = null)
    {
        // Memoized for the dims-less case, which is every synthType call that is not an array —
        // i.e. the hot one. It has to be: synthType runs per descriptor synthesis, and an
        // unmemoized walk here made crypto/internal/nistec go from 354s to past its 600s deadline
        // (measured 2026-09-01 by the reflect-consumer canary set, which is what that gate is for).
        // structLayoutOf's own memo does not cover this: it caches a struct's offsets and size, not
        // the pointer-prefix walk over them, and the recursion into field types is the expensive part.
        // A dims-carrying array is NOT cached — nint[] has reference identity, not value identity,
        // so it cannot key a memo correctly, and those calls are rare.
        if (arrayDims is null)
            return s_ptrBytes.GetOrAdd(t, static key => goPtrBytesOf(key, null, 0));

        return goPtrBytesOf(t, arrayDims, 0);
    }

    private static readonly ConcurrentDictionary<Type, nint> s_ptrBytes = new();

    /// <summary>
    /// Reports whether a Go type is POINTER-SHAPED — Go's <c>isDirectIface</c> — i.e. whether an
    /// interface holding it stores the value itself in the data word rather than a pointer to a copy.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go 1.26's rule is a size test: a type is pointer-shaped when its size is one pointer word and
    /// that word holds a pointer, <c>Size_ == PtrBytes == PtrSize</c> (cmd/compile types.IsDirectIface;
    /// reflect's StructOf and ArrayOf stamp <c>TFlagDirectIface</c> by the same test). Through Go 1.25 the
    /// rule was structural: a struct needed EXACTLY one field and an array EXACTLY one element. The two
    /// agree except on a struct whose other fields are all zero-size, such as sync/atomic's
    /// <c>Pointer[T]</c> (<c>_ [0]*T; _ noCopy; v unsafe.Pointer</c>), which 1.26 calls pointer-shaped.
    /// <c>[1]*byte</c> is pointer-shaped and <c>[0]*byte</c> is not under both, which is the distinction
    /// reflect's own TestArrayOfDirectIface and TestStructOfDirectIface turn on.
    /// </para>
    /// <para>
    /// This is a CLASSIFICATION, not a memory-layout claim. It answers what SHAPE a Go type has; it
    /// does not assert that the managed bridge stores such a value inline, because it does not — a
    /// bridge <c>reflect.Value</c> carries a boxed managed object and its <c>ptr</c> word is unused.
    /// Callers that need the classification (reflect's <c>InterfaceData</c>) may read it; callers
    /// that would use it to SELECT a memory model must not. See the note at
    /// <see cref="GoPtrBytesOf"/> for the sibling that does describe layout.
    /// </para>
    /// <para>
    /// An array whose dimensions are unknown answers FALSE (not pointer-shaped) rather than
    /// guessing, which is the conservative direction: it is what every descriptor already reported
    /// before this predicate existed, so an unknown-dims type cannot change behavior by consulting it.
    /// </para>
    /// </remarks>
    public static bool GoIsDirectIface(Type t, nint[]? arrayDims = null)
    {
        // Memoized on the dims-less path for the same reason GoPtrBytesOf is: the struct arm
        // recurses through GoFields, and this is consulted per descriptor synthesis.
        if (arrayDims is null)
            return s_directIface.GetOrAdd(t, static key => goIsDirectIface(key, null, 0));

        return goIsDirectIface(t, arrayDims, 0);
    }

    private static readonly ConcurrentDictionary<Type, bool> s_directIface = new();

    private static bool goIsDirectIface(Type t, nint[]? arrayDims, int depth)
    {
        if (depth > MaxLayoutDepth)
            return false;

        // Size_ == PtrBytes == PtrSize. An underivable size or pointer prefix (unknown array dims)
        // answers false — see the remarks: the conservative direction.
        return tryGoSizeOf(t, arrayDims, depth, out nuint size) && size == (nuint)GoWordSize &&
               goPtrBytesOf(t, arrayDims, depth) == GoWordSize;
    }

    /// <summary>
    /// For a pointer-shaped type (one <see cref="GoIsDirectIface"/> answers true for), reports
    /// whether the single pointer the value reduces to is nil.
    /// </summary>
    /// <remarks>
    /// A pointer-shaped type reduces to exactly ONE pointer — which is why an interface can hold it in
    /// the data word at all: an array of it has one element, and a struct has one field of nonzero size,
    /// every other field being zero-size (the Go 1.26 rule <see cref="GoIsDirectIface"/> states). This answers that pointer's nilness, so a caller
    /// reconstructing an interface data word can distinguish the zero value (a nil pointer, word 0)
    /// from a live one. It lives beside the predicate because the two share the reduction; it
    /// answers a VALUE question where the predicate answers a TYPE one.
    /// </remarks>
    public static bool GoDirectIfaceWordIsNil(object? value, Type t, nint[]? arrayDims = null)
    {
        return IsNilGoValue(goDirectIfaceWordOf(value, t, arrayDims, 0));
    }

    /// <summary>
    /// The one pointer, map, chan or func a live value of a pointer-shaped type reduces to; null where that is nil.
    /// </summary>
    internal static object? GoDirectIfaceWordOf(object? value, Type t, nint[]? arrayDims = null)
    {
        object? word = goDirectIfaceWordOf(value, t, arrayDims, 0);
        return IsNilGoValue(word) ? null : word;
    }

    private static object? goDirectIfaceWordOf(object? value, Type t, nint[]? arrayDims, int depth)
    {
        // A missing value reduces to a nil word, and so does anything we cannot walk: the caller
        // asked about a type it had already classified pointer-shaped, so an unwalkable shape here
        // is a bridge gap, and "nil" is the answer that reports the zero value rather than
        // inventing a live pointer.
        if (value is null || depth > MaxLayoutDepth)
            return null;

        // Unwrap adapter carriers FIRST, and unwrap them exactly as GoDynamicTypeOf does — the
        // caller pairs this value with the type GoDynamicTypeOf reported, so the two walks have to
        // agree about what the value IS or the type says "array" while the value is a shell. Note
        // IsNilGoValue does NOT unwrap (it probes the value's own type for `== nil`), which is why
        // reflectPointerToken unwraps before calling it and why this must too: an adapter-wrapped
        // nil pointer answers its SHELL's nilness otherwise, i.e. "not nil", inverting the word.
        while (value is IInterfaceAdapter { Value: not null } interfaceAdapter)
            value = interfaceAdapter.Value;

        if (value is IжAdapter { Box: not null } pointerAdapter)
            value = pointerAdapter.Box;
        else if (value is IValueAdapter { Value: not null } valueAdapter)
            value = valueAdapter.Value;
        else if (value is IGoAdapter && NilFuncOf(value) is not null)
            return null; // a shell or adapter over a null func: GoDynamicTypeOf reports the func type, and its word is nil

        switch (KindOf(t))
        {
            case Pointer or UnsafePointer or Map or Chan or Func:
                return value;

            case Array:
            {
                Type? elem = ElementType(t);

                if (elem is null)
                    return null;

                return goDirectIfaceWordOf(firstArrayElement(value, elem), elem,
                    arrayDims is { Length: > 1 } ? arrayDims[1..] : null, depth + 1);
            }

            case Struct:
            {
                // The one field of nonzero size carries the word; zero-size fields beside it hold nothing.
                GoFieldInfo? word = null;

                foreach (GoFieldInfo field in GoFields(t))
                {
                    if (tryGoSizeOf(field.Type, field.ArrayDims, depth + 1, out nuint fieldSize) && fieldSize == 0)
                        continue;

                    if (word is not null)
                        return null;

                    word = field;
                }

                return word is { } carrier
                    ? goDirectIfaceWordOf(carrier.Read(value), carrier.Type, carrier.ArrayDims, depth + 1)
                    : null;
            }

            default:
                return null;
        }
    }

    private static nint goPtrBytesOf(Type t, nint[]? arrayDims, int depth)
    {
        if (depth > MaxLayoutDepth)
            return -1;

        switch (KindOf(t))
        {
            // Scalars hold no pointer, so the collector scans none of them.
            case Bool or Int8 or Uint8 or Int16 or Uint16 or Int32 or Uint32 or Float32
                 or Int or Uint or Int64 or Uint64 or Uintptr or Float64
                 or Complex64 or Complex128:
                return 0;

            // One pointer word, and it is first: {ptr, len} and {ptr, len, cap}.
            case String or Slice:
                return 8;

            // Both words of an interface are scanned.
            case Interface:
                return 16;

            case Pointer or UnsafePointer or Map or Chan or Func:
                return 8;

            case Array:
            {
                arrayDims ??= DeclaredArrayDims(t);

                if (arrayDims is not { Length: > 0 })
                    return -1;

                Type? elem = ElementType(t);

                if (elem is null)
                    return -1;

                nint[]? elemDims = arrayDims.Length > 1 ? arrayDims[1..] : null;
                nint elemPtrBytes = goPtrBytesOf(elem, elemDims, depth + 1);

                // A pointer-free element makes the whole array pointer-free however long it is.
                if (elemPtrBytes <= 0)
                    return elemPtrBytes;

                if (arrayDims[0] <= 0)
                    return 0;

                // The prefix arithmetic below is nint, so an element too large to name there is
                // an unanswerable PtrBytes rather than a truncated one.
                if (!tryGoSizeOf(elem, elemDims, depth + 1, out nuint elemSizeBytes) || elemSizeBytes > (nuint)nint.MaxValue)
                    return -1;

                return (arrayDims[0] - 1) * (nint)elemSizeBytes + elemPtrBytes;
            }

            case Struct:
            {
                StructLayout layout = structLayoutOf(t, depth);

                if (!layout.Known)
                    return -1;

                GoFieldInfo[] fields = GoFields(t);

                if (fields.Length != layout.Offsets.Length)
                    return -1;

                nint ptrBytes = 0;

                for (int i = 0; i < fields.Length; i++)
                {
                    nint fieldPtrBytes = goPtrBytesOf(fields[i].Type, fields[i].ArrayDims, depth + 1);

                    if (fieldPtrBytes < 0)
                        return -1;

                    if (fieldPtrBytes == 0)
                        continue;

                    nint end = layout.Offsets[i] + fieldPtrBytes;

                    if (end > ptrBytes)
                        ptrBytes = end;
                }

                return ptrBytes;
            }

            default:
                return -1;
        }
    }

    /// <summary>
    /// The Go (amd64) byte OFFSET of each projected Go field of the struct type
    /// <paramref name="t"/>, in <see cref="GoFields"/> order — or <c>null</c> when
    /// <paramref name="t"/> is not a struct kind, or when any field's Go size cannot be known
    /// (an array whose length the managed type does not carry), since one unknown size makes
    /// every LATER offset a guess rather than an answer.
    /// </summary>
    /// <remarks>
    /// Offsets, <see cref="GoSizeOf"/> and <see cref="GoAlignOf"/> all read the SAME memoized layout
    /// pass, so a descriptor's stamped <c>Size_</c>, its <c>Align_</c> and its fields'
    /// <c>Offset</c>s can never disagree about one struct. The demonstrated consumer
    /// is internal/abi's synthesized <c>StructType()</c> specialization, which is what
    /// <c>unique.buildStructCloneSeq</c> walks to find the string offsets inside a value.
    /// </remarks>
    public static nint[]? GoFieldOffsets(Type t)
    {
        return KindOf(t) == Struct && structLayoutOf(t, 0) is { Known: true } layout ? layout.Offsets : null;
    }

    private static readonly ConcurrentDictionary<Type, string> s_clrLayoutMismatch = new();

    /// <summary>
    /// Why the CLR layout of the Go struct type <paramref name="t"/> is provably NOT its Go layout, naming the
    /// first field that differs, or <c>null</c> when it matches or cannot be proven either way.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A NativeBox reads and writes its struct at CLR offsets, so native memory is the Go value only when the two
    /// layouts agree. Two roots make them disagree:
    /// </para>
    /// <list type="bullet">
    ///   <item><description>a field the CLR holds as a managed REFERENCE where Go has inline bytes: an array, a
    ///   pointer, a string, a slice, an interface, an unsafe.Pointer (its retained box). Read out of native memory
    ///   it is a garbage reference.</description></item>
    ///   <item><description>a field at a different CLR offset. go2cs-gen declares a value embed's storage in the
    ///   generated partial, after every converter-declared field, so `struct{ LFNode; data int }` lays out
    ///   `data` first (runtime's lfstack nodes).</description></item>
    /// </list>
    /// <para>
    /// The check recurses into struct fields. A layout it cannot prove (no Go layout, or a CLR offset the runtime
    /// will not report) answers <c>null</c>, so an unproven struct keeps today's behavior.
    /// </para>
    /// </remarks>
    public static string? ClrLayoutMismatch(Type t)
    {
        string reason = s_clrLayoutMismatch.GetOrAdd(t, static type => clrLayoutMismatch(type, 0) ?? "");

        return reason.Length == 0 ? null : reason;
    }

    private static string? clrLayoutMismatch(Type t, int depth)
    {
        if (depth > MaxLayoutDepth || KindOf(t) != Struct || !t.IsValueType)
            return null;

        if (DefinedStructField(t) is { } valueField)
            return clrLayoutMismatch(valueField.FieldType, depth + 1);

        // A struct held with inline arrays measures its own managed layout, so it is PROVEN either way: the gate of
        // InlineLayoutMismatch, which also compares size and alignment and fails where Go's offsets are unknown.
        if (typeof(IGoManagedLayout).IsAssignableFrom(t))
            return InlineLayoutMismatch(t);

        if (GoFieldOffsets(t) is not { } goOffsets)
            return null;

        GoFieldInfo[] fields = GoFields(t);

        // Marshal.OffsetOf answers the MARSHALED layout, which is the managed one only when no field at any depth is a
        // bool or a char (marshaled as a 4-byte BOOL and a 1-byte char). Otherwise this struct's offsets are unproven,
        // never refused; its reference fields and its fields' own layouts are still checked.
        bool offsetsReadable = marshalLayoutIsManaged(t);

        for (int i = 0; i < fields.Length && i < goOffsets.Length; i++)
        {
            GoFieldInfo field = fields[i];

            if (field.Path is not [var member])
                continue;

            // A zero-size field (an empty struct, `lockRankStruct` with ranking off) holds no bytes, so where the
            // CLR puts it reads nothing.
            if (TryGoSizeOf(field.Type, field.ArrayDims, out nuint size) && size == 0)
                continue;

            Type fieldType = member.FieldType;

            if (!fieldType.IsValueType || containsReferences(fieldType))
                return $"field {field.Name} is a managed reference where Go stores the value inline";

            if (offsetsReadable)
            {
                nint clrOffset;

                try
                {
                    clrOffset = System.Runtime.InteropServices.Marshal.OffsetOf(t, member.Name);
                }
                catch (Exception ex) when (ex is ArgumentException or NotSupportedException)
                {
                    // No CLR offset the runtime will report (a generic or non-blittable layout): unproven, not refused.
                    continue;
                }

                if (clrOffset != goOffsets[i])
                    return $"field {field.Name} is at CLR offset {clrOffset} where Go lays it at {goOffsets[i]}";
            }

            if (clrLayoutMismatch(fieldType, depth + 1) is { } inner)
                return $"field {field.Name}: {inner}";
        }

        return null;
    }

    private static readonly ConcurrentDictionary<Type, bool> s_marshalLayoutIsManaged = new();

    // Whether a value type's marshaled layout is its managed layout: no bool or char in its instance fields, at any
    // depth. A reference field never reaches the offset read (it is refused first), so only value fields are walked.
    [UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static bool marshalLayoutIsManaged(Type valueType) =>
        s_marshalLayoutIsManaged.GetOrAdd(valueType, static type =>
        {
            foreach (FieldInfo field in type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic))
            {
                Type fieldType = field.FieldType;

                if (fieldType == typeof(bool) || fieldType == typeof(char))
                    return false;

                if (fieldType.IsValueType && !fieldType.IsPrimitive && !fieldType.IsEnum && fieldType != type && !marshalLayoutIsManaged(fieldType))
                    return false;
            }

            return true;
        });

    private static readonly ConcurrentDictionary<Type, bool> s_containsReferences = new();

    // Whether a value type holds a managed reference anywhere in its instance fields, walked by reflection rather
    // than through RuntimeHelpers.IsReferenceOrContainsReferences<T>, which a Type in hand could reach only by
    // MakeGenericMethod (not Native AOT safe for a value-type argument).
    [UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static bool containsReferences(Type valueType) =>
        s_containsReferences.GetOrAdd(valueType, static type =>
        {
            foreach (FieldInfo field in type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic))
            {
                Type fieldType = field.FieldType;

                if (!fieldType.IsValueType || !fieldType.IsPrimitive && !fieldType.IsEnum && fieldType != type && containsReferences(fieldType))
                    return true;
            }

            return false;
        });

    /// <summary>The Go (amd64) alignment of a type (struct = max field alignment; array = element alignment).</summary>
    public static nint GoAlignOf(Type t)
    {
        return goAlignOf(t, 0);
    }

    private static nint goAlignOf(Type t, int depth)
    {
        if (depth > MaxLayoutDepth)
            return 8;

        switch (KindOf(t))
        {
            case Bool or Int8 or Uint8: return 1;
            case Int16 or Uint16: return 2;
            case Int32 or Uint32 or Float32 or Complex64: return 4;
            case Array: return ElementType(t) is { } elem ? goAlignOf(elem, depth + 1) : 8;
            case Struct: return structLayoutOf(t, depth).Align;
            default: return 8;
        }
    }

    // -------- the one struct layout walk (offsets, size and alignment from a single pass) --------

    /// <summary>A struct's Go layout: per-field offsets, the aligned total size (-1 when unknowable), and the struct's own alignment.</summary>
    // Size is UNSIGNED and derivability is its own flag rather than a negative sentinel: a legal
    // Go struct reaches 2^64-3, where a signed size is negative and indistinguishable from
    // "unknown" (see TryGoSizeOf). The pass already computed this bool as a local; it now carries
    // it instead of encoding it.
    private readonly record struct StructLayout(nint[] Offsets, nuint Size, nint Align, bool Known);

    private static readonly ConcurrentDictionary<Type, StructLayout> s_structLayouts = new();

    // A recursion ceiling no LEGAL graph can reach, kept as a safety net rather than an algorithm.
    // Only Struct and Array recurse, Struct is answered for value types alone, and C# forbids a value
    // type from containing itself transitively (CS0523) — so the depth of this walk is bounded by a
    // real nesting depth the compiler already had to accept. Tripping the cap therefore means the
    // CLASSIFICATION is wrong somewhere, and the honest answer to that is "size unknown" (the r39d
    // rule: a descriptor field that cannot be read truthfully stays unpopulated), never a stack
    // overflow — which takes the whole process, and with it every verdict the run had not yet
    // produced. That is exactly what a managed reference classified as Struct once cost here.
    private const int MaxLayoutDepth = 128;

    // Go's goarch.PtrSize on the platforms this corpus targets. Named rather than spelled 8 at each
    // use so the GC-mask walk's granularity reads as "one entry per pointer word" and not as an
    // arbitrary divisor -- the distinction the mask's own doc comment turns on.
    private const nint GoWordSize = 8;

    // The one Go struct layout walk. Offsets, size and alignment come out of a SINGLE pass and are
    // memoized per type, so no two of them can describe different shapes, and a struct reached once
    // per field of every enclosing struct is walked once in total.
    //
    // Alignment is accumulated over every field even after a size becomes unknowable, because the two
    // questions are independent: an array whose dims the managed type does not carry has no knowable
    // size, while its alignment is its element's and stays an answer.
    private static StructLayout structLayoutOf(Type t, int depth)
    {
        if (s_structLayouts.TryGetValue(t, out StructLayout cached))
            return cached;

        if (depth > MaxLayoutDepth)
            return new StructLayout([], 0, 8, false);

        if (DefinedStructField(t) is { } valueField)
            return structLayoutOf(valueField.FieldType, depth + 1);

        GoFieldInfo[] fields = GoFields(t);
        nint[] offsets = new nint[fields.Length];
        nuint size = 0;
        nuint lastzero = 0;
        nint maxAlign = 1;
        bool sizeKnown = true;

        for (int i = 0; i < fields.Length; i++)
        {
            GoFieldInfo field = fields[i];
            nint align = goAlignOf(field.Type, depth + 1);
            maxAlign = align > maxAlign ? align : maxAlign;

            if (!sizeKnown)
                continue;

            nint[]? dims = KindOf(field.Type) == Array ? field.ArrayDims : null;

            if (!tryGoSizeOf(field.Type, dims, depth + 1, out nuint fieldSize))
            {
                sizeKnown = false;
                continue;
            }

            nuint alignment = (nuint)align;
            nuint aligned = (size + alignment - 1) / alignment * alignment;

            // Rounding up, adding a field, or naming an offset past the address space describes no
            // layout this can report. Go answers each of them with a panic inside StructOf, so the
            // panic stays there and the QUERY simply says it cannot tell. The offset ceiling is the
            // narrower of the three -- Offsets is nint, and only a struct already past 2^63 can
            // reach it, which is the same population as the other two.
            if (aligned < size || aligned > (nuint)nint.MaxValue)
            {
                sizeKnown = false;
                continue;
            }

            offsets[i] = (nint)aligned;
            size = aligned + fieldSize;

            if (size < aligned)
            {
                sizeKnown = false;
            }

            if (fieldSize == 0)
                lastzero = size;
        }

        // Go's trailing byte: a non-zero-size struct whose LAST field is zero-size is padded by one
        // byte before the final alignment, so a pointer to that field cannot point past the object
        // (cmd/compile's CalcStructSize, and reflect.StructOf's identical `size > 0 && lastzero ==
        // size`). The converter folds unsafe.Sizeof from go/types, which applies it, so without the
        // byte this layout disagreed with the program's own Sizeof -- and every stride and every
        // offset after an array of such structs disagreed with it. A leading or interior zero-size
        // field (the noCopy idiom) never pads, and alignment often absorbs the byte.
        // The byte can wrap only a struct already at the top of the address space, which StructOf
        // panics on; the query says it cannot tell, as for the other three wraps above.
        if (sizeKnown && size > 0 && lastzero == size && ++size == 0)
            sizeKnown = false;

        // A struct the converter laid out with inline arrays carries Go's size and alignment from go/types
        // ([GoInlineLayout(Size, Align)]). They are Go's answer, not a derivation from this declaration: a [0]T carrier
        // missing from the declaration takes Go's alignment with it, and only the stamp still says what it is
        // (DESIGN-array-value-storage.md, part D, stop line S2). Every holder's offsets and size then derive from it.
        GoInlineLayoutAttribute? stamp = t.GetCustomAttribute<GoInlineLayoutAttribute>(false);

        if (stamp is { Align: > 0 })
            maxAlign = stamp.Align;

        nuint totalAlign = (nuint)maxAlign;
        nuint total = sizeKnown ? (size + totalAlign - 1) / totalAlign * totalAlign : 0;

        if (sizeKnown && total < size)
            sizeKnown = false;

        if (sizeKnown && stamp is { Size: > 0 })
            total = (nuint)stamp.Size;

        StructLayout layout = sizeKnown
            ? new StructLayout(offsets, total, maxAlign, true)
            : new StructLayout([], 0, maxAlign, false);

        s_structLayouts[t] = layout;
        return layout;
    }

    // -------- array dimension recovery (descriptor cargo; canonType interning is NOT widened) --------

    private static readonly ConcurrentDictionary<Type, object?> s_zeroInstances = new();

    /// <summary>
    /// Whether an array ELEMENT type has dims of its own to hand down: an array, or a pointer to one
    /// (a pointer passes its pointee's dims through unshifted). An array whose element answers false
    /// is fully described by its own length.
    /// </summary>
    public static bool ElementCarriesArrayDims(Type? elem)
    {
        if (elem is null)
            return false;

        int kind = KindOf(elem);

        return kind == Array || kind == Pointer && TryPointerBoxElement(elem, out Type? pointee) && KindOf(pointee) == Array;
    }

    /// <summary>
    /// The array dims of a LIVE array value (nested dims walk the first element), or null when
    /// unknown (a null/zero-length backing cannot reveal nested dims).
    /// </summary>
    public static nint[]? ArrayDimsOfValue(object? value)
    {
        // An inline array's dims are its TYPE's (go.arrays): it is never an IArray.
        if (value is not null && InlineArrayLength(value.GetType()) > 0)
            return DeclaredArrayDims(value.GetType());

        // An ISlice is an IArray but its Length is not a dimension: refuse it here so no caller can reach
        // the hole (defense in depth beside elemArrayDims).
        if (value is ISlice || value is not IArray arr)
            return null;

        nint length = arr.Length;
        Type? elem = ElementType(value.GetType());

        // A POINTER element hands its pointee's dims down unshifted, so [4]*[4]int is [4, 4], the
        // spelling reflect.ArrayOf composes and every converter producer stamps (arrayOfDims). The
        // pointee is measured through the first element; a nil first element has nothing to measure
        // and the outer length alone is known (the r39d rule: never invent what no source knows).
        if (elem is not null && KindOf(elem) == Pointer && length > 0 && ElementCarriesArrayDims(elem))
        {
            nint[]? behind = PointeeArrayDims(firstArrayElement(value, elem));
            return behind is null ? [length] : [length, .. behind];
        }

        if (elem is null || KindOf(elem) != Array)
            return [length];

        // An empty array has no element to measure. A defined element type states its lengths itself (`[0]E`, `type E [2]int`);
        // those of an unnamed one, [0][2]int, stay unknown.
        if (length == 0)
            return DeclaredArrayDims(elem) is { Length: > 0 } declared ? [0, .. declared] : null;

        object? first = firstArrayElement(value, elem);
        nint[]? inner = ArrayDimsOfValue(first);

        return inner is null ? null : [length, .. inner];
    }

    /// <summary>
    /// The array dims of the value BEHIND a live pointer — <c>*[3]int</c> reports <c>[3]</c> — or
    /// null when <paramref name="value"/> is not a pointer to an array whose length a source knows.
    /// </summary>
    /// <remarks>
    /// A POINTER descriptor carries its POINTEE's dims unshifted (a pointer has no length of its
    /// own), which is the rule <c>abi.Type.Elem</c> and <c>rtype.Elem</c> already apply when they
    /// hand the cargo down. Nothing was populating it: <c>abi.TypeOf</c> measured dims for an ARRAY
    /// value only, so <c>reflect.TypeOf(new([3]int)).Elem()</c> described a dimension-LESS
    /// <c>[N]int</c> and <c>reflect.New</c> of it allocated a ZERO-length array. That is not a
    /// cosmetic loss — the fresh value then has a different Type from the one it is supposed to
    /// mirror, so <c>reflect.DeepEqual(new([3]int), reflect.New(typ).Interface())</c> is false, which
    /// is the precondition encoding/json's whole TestUnmarshal table checks before every subtest.
    /// </remarks>
    // A CONTAINER value's element cargo, measured off a PRESENT element or entry -- the arm abi.TypeOf
    // already uses one kind over (ArrayDimsOfValue reads a nested array through its first element).
    // null when the container is nil or empty: an empty [][6]uint8 has nothing to measure, and that
    // is increment B's stated boundary (DESIGN-descriptor-cargo.md section 12.2), not a value to invent.
    // Increment C lifts that boundary for slices by RECORDING the length at the creation site instead
    // of measuring it here; observation below remains the fallback.

    // ==== the element-dimension side table (descriptor cargo, increment C) ==========================
    //
    // A Go [][3]uint8 and a [][4]uint8 are ONE managed type, slice<array<uint8>>: an array's LENGTH is
    // a constructor argument here, not a type parameter. The length is therefore recovered by
    // OBSERVING an element -- and a slice with no elements has none to observe, so
    // reflect.TypeOf([][3]uint8{}) could not tell its own element length and stopped being
    // identity-equal to reflect.SliceOf(reflect.ArrayOf(3, byteT)) (the ReflectArrayOf regression,
    // 2026-09-03). The fact is not lost, it is DROPPED: the converter knows the length statically at
    // every site that creates such a slice. This table carries it from there to here.
    //
    // Keyed on the BACKING ARRAY, which is the identity the dims belong to: a reslice shares it and so
    // inherits the dims for free. Weak, so recording a length never keeps a backing store alive. The
    // cost falls on the TypeOf path only -- no slice operation touches it, and no slice grows by a
    // byte (the +8 B-per-slice-header alternative was measured and declined: 130 creation sites in the
    // stdlib would need it, 27,143 would pay for it).
    //
    // KNOWN BOUNDARY, recorded rather than papered over: a NIL slice has no backing object to key on,
    // and neither does a slice whose backing was replaced by a reallocating append. Both keep the
    // observation-only answer. No case in the corpus or the roster reaches either; the remedy the day
    // one does is the +8 B field on the slice header.
    private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, nint[]> s_sliceElemDims = new();

    // Records the element array dims of a freshly created slice-of-array, and answers the slice they
    // were recorded ON -- usually the one passed in.
    //
    // The one substitution: Array.Empty<T>() is a SINGLETON shared by every length, so recording
    // against it would make [][3]uint8 and [][4]uint8 collide on one key and answer each other's
    // length. A fresh zero-length backing is substituted instead of refusing -- make([][3]uint8, 0) is
    // a legal Go program and must not throw. Measured on this runtime: new T[0] allocates a distinct
    // object per call and is NOT folded to the singleton, so two empty slices key apart.
    public static slice<T> WithElemDims<T>(slice<T> s, params nint[] dims)
    {
        if (dims is null || dims.Length == 0)
            return s;

        T[]? backing = s.m_array;

        // A nil slice has no backing to key on -- the recorded boundary above. Substituting one here
        // would make it non-nil, so `x == nil` would answer differently: leave it exactly as it is.
        if (backing is null)
            return s;

        if (s.Length == 0 && (s.IsNativeBacked || ReferenceEquals(backing, System.Array.Empty<T>())))
        {
            s = new slice<T>(new T[0]);
            backing = s.m_array;
        }

        if (backing is not null)
            s_sliceElemDims.AddOrUpdate(backing, dims);

        return s;
    }

    // ==== a NIL slice or map in an interface (P2-DIMS-FOLLOWON E2) ===================================
    //
    // A nil slice<T> or map<K, V> has no backing or store to record its lengths against (the boundary the two tables
    // above state), so reflect.TypeOf of a nil [][2]byte read [][?]uint8. Every such nil reaches an interface at a
    // conversion the converter writes, where its static type still names the lengths, so the converter passes them
    // there (PointerExtensions.OrTypedNil on a slice or map) and the nil crosses as ONE interned box per (CLR type, lengths). The
    // box IS a boxed default slice<T> or map<K, V>: a type assertion, a type switch and `x == nil` read it exactly as
    // before, and nothing in golib unboxes in place, so sharing it is safe. The lengths are recorded against the box
    // object, and only a nil slice or map ever looks them up, so a non-nil value pays nothing on TypeOf.
    private sealed record NilContainerDims(nint[]? Elem, nint[]? Key);

    // The boxes one container type has interned, each with its lengths. A nil crossing scans them, so it allocates
    // only the first time its (type, lengths) pair is seen, as Go's convTslice answers a nil slice with no malloc
    // (runtime/iface.go) and a nil map is one pointer (P2-NIL-DIMS-ALLOC). A type keeps a handful of pairs at most.
    private sealed class NilContainerBoxes
    {
        public ImmutableArray<(NilContainerDims Dims, object Box)> Interned = [];
    }

    private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, NilContainerDims> s_nilContainerDims = new();
    private static readonly ConcurrentDictionary<Type, NilContainerBoxes> s_nilContainerBoxes = new();

    /// <summary>
    /// The interned box of a NIL slice or map that carries array lengths into an interface: <paramref name="nilBox"/>
    /// itself the first time a (type, lengths) pair is seen, the box interned then every time after.
    /// </summary>
    /// <param name="nilBox">A boxed nil <c>slice&lt;T&gt;</c> or <c>map&lt;K, V&gt;</c>.</param>
    /// <param name="elemDims">The element's (a map's value's) array lengths, outermost first, or <c>null</c>.</param>
    /// <param name="keyDims">A map key's array lengths, outermost first, or <c>null</c>.</param>
    public static object NilContainerBoxOfDims(object nilBox, nint[]? elemDims, nint[]? keyDims)
    {
        if (elemDims is not { Length: > 0 } && keyDims is not { Length: > 0 })
            return nilBox;

        NilContainerBoxes boxes = s_nilContainerBoxes.GetOrAdd(nilBox.GetType(), static _ => new NilContainerBoxes());

        foreach ((NilContainerDims dims, object box) in boxes.Interned)
        {
            if (sameLengths(dims.Elem, elemDims) && sameLengths(dims.Key, keyDims))
                return box;
        }

        lock (boxes)
        {
            foreach ((NilContainerDims dims, object box) in boxes.Interned)
            {
                if (sameLengths(dims.Elem, elemDims) && sameLengths(dims.Key, keyDims))
                    return box;
            }

            NilContainerDims record = new(elemDims is { Length: > 0 } ? elemDims : null, keyDims is { Length: > 0 } ? keyDims : null);
            return internNilContainerBox(boxes, record, nilBox);
        }
    }

    /// <summary>
    /// <see cref="NilContainerBoxOfDims(object, nint[], nint[])"/> for the lengths the converter writes, which it spells
    /// as <c>long</c> and passes as spans the call builds on the stack: the same intern list, and a nil
    /// <typeparamref name="TBox"/> is boxed and its lengths copied only when a (type, lengths) pair is first interned,
    /// so every later crossing of the same nil allocates nothing (P2-E2-ALLOC, P2-NIL-DIMS-ALLOC).
    /// </summary>
    /// <typeparam name="TBox">The nil container's type, a <c>slice&lt;T&gt;</c> or <c>map&lt;K, V&gt;</c>.</typeparam>
    /// <param name="elemDims">The element's (a map's value's) array lengths, outermost first; empty for none.</param>
    /// <param name="keyDims">A map key's array lengths, outermost first; empty for none.</param>
    public static object NilContainerBoxOfDims<TBox>(ReadOnlySpan<long> elemDims, ReadOnlySpan<long> keyDims) where TBox : struct
    {
        if (elemDims.IsEmpty && keyDims.IsEmpty)
            return default(TBox);

        NilContainerBoxes boxes = s_nilContainerBoxes.GetOrAdd(typeof(TBox), static _ => new NilContainerBoxes());

        foreach ((NilContainerDims dims, object box) in boxes.Interned)
        {
            if (sameLengths(dims.Elem, elemDims) && sameLengths(dims.Key, keyDims))
                return box;
        }

        lock (boxes)
        {
            foreach ((NilContainerDims dims, object box) in boxes.Interned)
            {
                if (sameLengths(dims.Elem, elemDims) && sameLengths(dims.Key, keyDims))
                    return box;
            }

            NilContainerDims record = new(nilContainerLengths(elemDims), nilContainerLengths(keyDims));
            return internNilContainerBox(boxes, record, default(TBox));
        }
    }

    // Records a new box's lengths and publishes it to its type's intern list; the caller holds the list's lock.
    private static object internNilContainerBox(NilContainerBoxes boxes, NilContainerDims record, object box)
    {
        s_nilContainerDims.AddOrUpdate(box, record);
        boxes.Interned = boxes.Interned.Add((record, box));
        return box;
    }

    // Whether an interned record's lengths (null for none) are these lengths.
    private static bool sameLengths(nint[]? recorded, ReadOnlySpan<nint> dims)
    {
        return recorded is null ? dims.IsEmpty : dims.SequenceEqual(recorded);
    }

    private static bool sameLengths(nint[]? recorded, ReadOnlySpan<long> dims)
    {
        if (recorded is null)
            return dims.IsEmpty;

        if (recorded.Length != dims.Length)
            return false;

        for (int i = 0; i < dims.Length; i++)
        {
            if (recorded[i] != dims[i])
                return false;
        }

        return true;
    }

    // A nil container box's lengths record, made once per interned (type, lengths) pair.
    private static nint[]? nilContainerLengths(ReadOnlySpan<long> dims)
    {
        if (dims.IsEmpty)
            return null;

        nint[] lengths = new nint[dims.Length];

        for (int i = 0; i < dims.Length; i++)
            lengths[i] = (nint)dims[i];

        return lengths;
    }

    // The lengths an interned nil container box carries, or null: asked only for a NIL slice or map.
    private static NilContainerDims? nilContainerDims(object? box)
    {
        bool isNil = box switch
        {
            ISlice slice => slice.IsNil,
            IMap map => map.IsNil,
            _ => false
        };

        return isNil && s_nilContainerDims.TryGetValue(box!, out NilContainerDims? recorded) ? recorded : null;
    }

    public static nint[]? SliceElemArrayDims(object? value)
    {
        object? box = unwrapAdapters(value);

        // A nil slice crossing into an interface carries its lengths on its interned box (NilContainerBoxOfDims).
        if (nilContainerDims(box)?.Elem is { } nilRecorded)
            return nilRecorded;

        // The recorded length first, observation as the fallback: a slice that HAS an element still
        // answers from it, so nothing that was already right becomes wrong.
        if (box is ISliceBacking { Backing: { } backing } && s_sliceElemDims.TryGetValue(backing, out nint[]? recorded))
            return recorded;

        // A NAMED slice type (`type UUIDs []UUID`) is a converted wrapper struct holding its slice<T> in
        // one private `m_value` -- not itself an ISliceBacking, so the record the converter makes on the
        // inner slice<T> it wraps and SHARES was unreachable through it: TypeOf(UUIDs{}).Elem().Len()
        // read 0 where Go reads 16. Project through `m_value`, the defined-type-over-struct precedent in
        // GoReflect.FieldAccess.cs. Only one whose element is an array, or a pointer that reaches one, can
        // hold a record (the per-type cached field is null for any other). An array element needs it only
        // when EMPTY (observation below answers the rest); a pointer element at any length, since its
        // element may be nil (`type PS []*[4]int` and `PS{nil}`). So the one box GetValue costs lands only
        // on values that had no answer before.
        if (box is ISlice sliceBox && (sliceBox.Length == 0 || KindOf(ElementType(box.GetType())) == Pointer) && box is not ISliceBacking &&
            namedSliceValueField(box.GetType()) is { } valueField &&
            GetGoFieldValue(valueField, box!) is ISliceBacking { Backing: { } innerBacking } &&
            s_sliceElemDims.TryGetValue(innerBacking, out nint[]? innerRecorded))
            return innerRecorded;

        // Observation reads element 0, so ask the slice's TYPE first whether its element can carry dims:
        // only an array or a pointer can. A scalar, string or slice element is then never read, which
        // boxed it and probed its type for a pointer shape on every TypeOf of a []int8 (reflect's
        // TestDeepEqualAllocs, 280 B a call).
        if (KindOf(ElementType(box?.GetType())) is not (Array or Pointer))
            return null;

        // A one-dimension array element answers in place and shares one dims array per length, as a
        // recorded answer is shared: [][6]byte read element 0 as a boxed array and built [6] on every TypeOf.
        if (box is IGoReflectSequence sequence && sequence.ReflectFirstArrayLength() is var length and >= 0)
            return s_oneDimArrayDims.GetOrAdd(length, static n => [n]);

        return box is ISlice { Length: > 0 } s ? elemArrayDims(((IArray)s)[0]) : null;
    }

    private static readonly ConcurrentDictionary<nint, nint[]> s_oneDimArrayDims = new();

    private static readonly ConcurrentDictionary<Type, FieldInfo?> s_namedSliceValueFields = new();

    // The type a chain of pointers reaches: array<T> for ж<ж<array<T>>>, the type itself for a non-pointer.
    private static Type throughPointers(Type type)
    {
        while (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
            type = type.GetGenericArguments()[0];

        return type;
    }

    // The `m_value` of a named slice-of-ARRAY wrapper, or of a slice whose element is a pointer that reaches
    // an array through pointers alone, or null for every other type: a single instance field of that name
    // whose type is a slice<E> (the only ISliceBacking) with such an element.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static FieldInfo? namedSliceValueField(Type type)
    {
        return s_namedSliceValueFields.GetOrAdd(type, static t =>
        {
            FieldInfo[] fields = t.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);

            return fields is [var valueField] && GoFieldNameOf(valueField) == "m_value" &&
                   typeof(ISliceBacking).IsAssignableFrom(GoFieldTypeOf(valueField)) &&
                   GoFieldTypeOf(valueField).IsGenericType &&
                   KindOf(throughPointers(GoFieldTypeOf(valueField).GetGenericArguments()[0])) == Array
                ? valueField
                : null;
        });
    }

    // A map's array lengths, recorded where the map is CREATED, keyed on its store: the WithElemDims shape for a
    // map. The static type of `map[string][4]int{}` or `make(map[[8]byte]bool)` names the lengths, and an EMPTY
    // map has no entry to measure them from, so TypeOf read `map[string][]int`. The store is the identity every
    // copy of the map shares, so the record follows assignment, passing and ranging for free, and survives a
    // map emptied by delete. Weak, so recording never keeps a store alive. A NIL map has no store: it keeps the
    // observation-only answer, the boundary a nil slice keeps (s_sliceElemDims).
    private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, nint[]> s_mapElemDims = new();
    private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, nint[]> s_mapKeyDims = new();

    /// <summary>
    /// Records the array lengths a freshly created map's VALUE type reaches, outermost first, and answers the map.
    /// The converter wraps a map creation (literal or <c>make</c>) whose value side holds an array:
    /// <c>GoReflect.WithMapElemDims(new map&lt;@string, array&lt;nint&gt;&gt;{}, 4)</c>.
    /// </summary>
    public static map<K, V> WithMapElemDims<K, V>(map<K, V> m, params nint[] dims) where K : notnull
    {
        if (dims is { Length: > 0 } && m.Store is { } store)
            s_mapElemDims.AddOrUpdate(store, dims);

        return m;
    }

    /// <summary>
    /// Records the array lengths a freshly created map's KEY type reaches, outermost first, and answers the map:
    /// <c>GoReflect.WithMapKeyDims(new map&lt;array&lt;byte&gt;, bool&gt;(), 8)</c>.
    /// </summary>
    public static map<K, V> WithMapKeyDims<K, V>(map<K, V> m, params nint[] dims) where K : notnull
    {
        if (dims is { Length: > 0 } && m.Store is { } store)
            s_mapKeyDims.AddOrUpdate(store, dims);

        return m;
    }

    // The recorded lengths for one side of a map, or null. Asked only for a side whose type can hand lengths down
    // (an array, pointer, slice, map or channel): a scalar or interface side was never recorded, so it pays nothing.
    private static nint[]? recordedMapDims(object? box, Type? side, System.Runtime.CompilerServices.ConditionalWeakTable<object, nint[]> records)
    {
        if (side is null || KindOf(side) is not (Array or Pointer or Slice or Map or Chan))
            return null;

        return box is IGoReflectMapFirstEntry { ReflectStore: { } store } && records.TryGetValue(store, out nint[]? recorded) ? recorded : null;
    }

    public static nint[]? MapKeyArrayDims(object? value)
    {
        object? box = unwrapAdapters(value);

        if (nilContainerDims(box)?.Key is { } nilRecorded)
            return nilRecorded;

        if (recordedMapDims(box, KeyType(box?.GetType()), s_mapKeyDims) is { } recordedKey)
            return recordedKey;

        if (mapSideCannotCarryDims(KeyType(box?.GetType())))
            return null;

        return firstMapEntry(box, out object? key, out _) ? elemArrayDims(key) : null;
    }

    public static nint[]? MapElemArrayDims(object? value)
    {
        object? box = unwrapAdapters(value);

        if (nilContainerDims(box)?.Elem is { } nilRecorded)
            return nilRecorded;

        // The recorded lengths first, observation as the fallback, as SliceElemArrayDims orders them.
        if (recordedMapDims(box, ElementType(box?.GetType()), s_mapElemDims) is { } recordedElem)
            return recordedElem;

        if (mapSideCannotCarryDims(ElementType(box?.GetType())))
            return null;

        return firstMapEntry(box, out _, out object? elem) ? elemArrayDims(elem) : null;
    }

    // Observation reads an entry, so ask the map's TYPE first whether that side can carry dims: only an
    // array or a pointer can, as for a slice's element (SliceElemArrayDims). An interface side is the
    // case that matters twice. Its dims would come from the entry's DYNAMIC value, so TypeOf(map[string]any)
    // whose first value was a [3]int carried element dims no interface element has: the type depended on
    // content. And every TypeOf of such a map read an entry, which ranged the whole map (gojq's
    // updateObject calls reflect.ValueOf on the object it is filling once per key: quadratic, 50,000 keys
    // in 117 s where Go takes 0.18 s). A side whose type is unknown keeps the observation path.
    private static bool mapSideCannotCarryDims(Type? side)
    {
        return side is not null && KindOf(side) is not (Array or Pointer);
    }

    // The element's own dims: an array measures itself, a pointer measures its pointee (any depth).
    private static nint[]? elemArrayDims(object? element)
    {
        // A SLICE contributes no dims: its length is a property of the VALUE, not of the type -- stamping
        // it made TypeOf(map[string][]string) depend on the first enumerated entry's length (net/http's
        // http.Header DeepEqual regression, 2026-09-03). Only an array<T> measures itself; ISlice : IArray,
        // so the slice test comes first -- the same predicate trap the array-range Clone defect hit in
        // array.cs this week.
        if (element is ISlice)
            return null;
        return element is IArray ? ArrayDimsOfValue(element) : PointeeArrayDims(element);
    }

    // First entry of a map through its non-generic enumerator; the boxed KeyValuePair is read by
    // reflection so IMap (more than one implementer) need not widen for a path only TypeOf takes.
    // A map's entry is a KeyValuePair<,> (golib's map implements only the generic dictionary), whose two
    // properties the dependency keeps in a trimmed publish (trim stage 1, docs/PLAN-golib-full-trim.md).
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicProperties, typeof(System.Collections.Generic.KeyValuePair<,>))]
    [UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "The entry is a KeyValuePair<,>, whose Key and Value the DynamicDependency on this method keeps.")]
    private static bool firstMapEntry(object? map, out object? key, out object? value)
    {
        key = null;
        value = null;

        if (map is not IMap { Length: > 0 })
            return false;

        // golib's own map reads one entry from its store; the range below snapshots every entry to hand
        // out the first (see map's enumerateStore), which made each TypeOf of a map O(n).
        if (map is IGoReflectMapFirstEntry direct)
            return direct.ReflectFirstEntry(out key, out value);

        if (map is not IEnumerable entries)
            return false;

        foreach (object? entry in entries)
        {
            if (entry is null)
                continue;

            Type pair = entry.GetType();
            key = pair.GetProperty("Key")?.GetValue(entry);
            value = pair.GetProperty("Value")?.GetValue(entry);
            return true;
        }

        return false;
    }

    public static nint[]? PointeeArrayDims(object? value) => pointeeArrayDims(value, 0);

    private static nint[]? pointeeArrayDims(object? value, int depth)
    {
        object? box = unwrapAdapters(value);

        // A nil pointer minted by a `(*[N]E)(nil)` conversion CARRIES its dims, because the
        // construction is the only place they could ride: there is no pointee to measure and no
        // attribute slot at an expression position. Consulted ahead of the nil refusal below, and
        // ONLY that shape answers here among nils — a plain typed nil still answers "nothing to
        // measure". The one LIVE box that answers here is ArrayDimsBox, minted at a zero-value site
        // (`var s [][4]int32` whose address is taken, `new([][4]int32)`): its dims are the pointee's
        // STATIC type, so they hold whatever value the box later carries and are read before any
        // measurement, which a nil slice could not answer (slice-array-addr-dims M2, 2026-12-07).
        if (box is IGoArrayDimsPointer { Dims.Length: > 0 } carrier)
            return toNintDims(carrier.Dims);

        if (pointeeDims(box)?.Elem is { } recorded)
            return recorded;

        // A nil pointer has nothing to measure, and an opaque managed handle has no pointee at all
        // (the descent rule’s value-side twin — see TryPointerBoxElement).
        if (box is null || box is INilPointer { IsNilPointer: true } || depth > MaxLayoutDepth ||
            !TryPointerBoxElement(box.GetType(), out Type? pointee))
        {
            return null;
        }

        // A pointer hands its pointee's cargo down unshifted, and so do a slice, a map's value side and
        // another pointer: only an array consumes the head of the list (the abi Elem rule). So a
        // pointer to a slice, map or pointer answers with the dims its POINTEE's value carries, read by
        // the same readers abi.TypeOf asks of that value directly. Before this, only an array pointee
        // was measured: reflect.TypeOf(&s).Elem().Elem() of `s := make([][4]int32, 2)` refused the
        // length while reflect.TypeOf(s).Elem() answered 4 (slice-array-addr-dims, M1, 2026-12-07).
        return KindOf(pointee) switch
        {
            Array => ArrayDimsOfValue(ReadPointerSlot(box)),
            Slice => SliceElemArrayDims(ReadPointerSlot(box)),
            Map => MapElemArrayDims(ReadPointerSlot(box)),
            Pointer => pointeeArrayDims(ReadPointerSlot(box), depth + 1),
            _ => null
        };
    }

    /// <summary>
    /// The array dims of the KEY of the map a pointer reaches through pointers alone, or null: the key twin of
    /// <see cref="PointeeArrayDims"/>, read into a pointer descriptor's key cargo, which Elem() hands down.
    /// </summary>
    /// <remarks>
    /// A typed nil minted as <c>ж&lt;T&gt;.NilBoxOfKeyDims</c> carries them, because there is no map to ask;
    /// a live pointer asks the map it points at, as <see cref="MapKeyArrayDims"/> asks a map value. Before this
    /// a pointer descriptor's key cargo was never filled, so <c>reflect.TypeOf(&amp;m).Elem().Key().Len()</c> of
    /// <c>m := make(map[[2]int32]bool)</c> refused where Go reads 2.
    /// </remarks>
    public static nint[]? PointeeMapKeyDims(object? value) => pointeeMapKeyDims(value, 0);

    private static nint[]? pointeeMapKeyDims(object? value, int depth)
    {
        object? box = unwrapAdapters(value);

        if (box is IGoArrayDimsPointer { KeyDims.Length: > 0 } carrier)
            return toNintDims(carrier.KeyDims!);

        if (pointeeDims(box)?.Key is { } recorded)
            return recorded;

        if (box is null || box is INilPointer { IsNilPointer: true } || depth > MaxLayoutDepth ||
            !TryPointerBoxElement(box.GetType(), out Type? pointee))
        {
            return null;
        }

        return KindOf(pointee) switch
        {
            Map => MapKeyArrayDims(ReadPointerSlot(box)),
            Pointer => pointeeMapKeyDims(ReadPointerSlot(box), depth + 1),
            _ => null
        };
    }

    /// <summary>
    /// The POINTEE type of a boxed Go pointer value — the managed answer to <c>(*T)</c>'s
    /// <c>T</c> — or null when <paramref name="value"/> is not a Go pointer at all.
    /// </summary>
    /// <remarks>
    /// Unlike <see cref="PointeeArrayDims"/> this asks the TYPE, so a nil pointer answers
    /// normally: <c>ж&lt;T&gt;</c> is a class and a nil one still reports <c>T</c>. Nilness only
    /// bars READING the pointee, which is why the nil test lives in the dims path and not here.
    /// </remarks>
    public static Type? PointeeTypeOfValue(object? value)
    {
        object? box = unwrapAdapters(value);

        return box is not null && TryPointerBoxElement(box.GetType(), out Type? pointee) ? pointee : null;
    }

    // The adapter hops a boxed Go value may carry before the pointer box itself is reached: an
    // interface value wraps its dynamic value, and a named-pointer adapter wraps the ж box. Both
    // value-side descents above need the same unwrap, so it is written once rather than twice.
    private static object? unwrapAdapters(object? value)
    {
        object? box = value;

        while (box is IInterfaceAdapter { Value: not null } interfaceAdapter)
            box = interfaceAdapter.Value;

        if (box is IжAdapter { Box: not null } pointerAdapter)
            box = pointerAdapter.Box;

        return box;
    }

    // Element 0 of an IArray<elemType>, or null for anything else: IArray<T>'s default member (trim stage 3a), compiled
    // for every sequence the program has, where the bridge closed a generic reader over the element type.
    private static object? firstArrayElement(object arrayValue, Type elemType)
    {
        return arrayValue is IGoReflectSequence sequence && sequence.ReflectElementType == elemType ? sequence.ReflectFirstElement() : null;
    }

    /// <summary>
    /// The array dims of an array-typed STRUCT FIELD — from the field's <c>[GoArrayDims]</c> STAMP
    /// when it carries one, and otherwise recovered from a cached zero instance of the declaring
    /// struct, because the converter emits the Go dimension as a field initializer
    /// (<c>= new(4)</c>, nested <c>new(128, () =&gt; new(4))</c>) that the generated parameterless
    /// constructor runs, so a CONVERTED struct's dims are already in the emitted C# with no
    /// attribute needed.
    /// </summary>
    /// <remarks>
    /// The stamp is consulted FIRST, and the order is the whole point rather than an optimization.
    /// A struct minted by <see cref="GoStructSynthesis"/> — every <c>reflect.StructOf</c> result —
    /// knows its array fields' dims at MINT time and now stamps them; asking for those dims used to
    /// mean instantiating the struct and MEASURING the field, which allocates. Go computes such a
    /// length rather than allocating it, so a `StructOf` with a 2^63-element array field answered
    /// Go's question instantly and killed the process here: reflect's <c>TestStructOfTooLarge</c>,
    /// reported as an infrastructure-error because no failure survives to be reported.
    ///
    /// The zero-instance route stays for the converted case, where the datum genuinely lives in the
    /// initializer and there is no stamp — and note that the cache itself is shared with
    /// <see cref="FieldChanDir"/>, which recovers a channel field's direction the same way and is
    /// untouched by this.
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    public static nint[]? FieldArrayDims(Type declaringType, FieldInfo field)
    {
        if (FieldStampedDims(field) is { Length: > 0 } stamped)
            return stamped;

        if (!declaringType.IsValueType)
            return null;

        object? zero = s_zeroInstances.GetOrAdd(declaringType, static t => Activator.CreateInstance(t));

        if (zero is null)
            return null;

        object? value = field.GetValue(zero);

        // An array no initializer sized is a field whose type is a TYPE PARAMETER (Plain[[3]int]'s `V T`), or the
        // element of an array of one (`A [2]T`): the length is the type argument's, and C# spells [3]int and [5]int
        // as the one array<nint>, so the zero instance holds an unsized default. Measuring it would answer 0 for every
        // length; leaving it out of the dims makes the descriptor refuse that length by name, as for any array type
        // built without a value.
        return sizedArrayDims(value);
    }

    // ArrayDimsOfValue, stopping at the first default array no constructor sized: `V T` (null, no length known) or
    // `A [2]T` ([2], the outer length known and the inner one not). Those are the levels ArrayDimsOfValue measures.
    private static nint[]? sizedArrayDims(object? value)
    {
        System.Collections.Generic.List<nint> lengths = [];

        for (object? level = value; level is IArray array and not ISlice;)
        {
            if (level is IUnsizedArray { IsUnsized: true })
                return lengths.Count == 0 ? null : [.. lengths];

            Type? elem = ElementType(level.GetType());

            if (elem is null || KindOf(elem) != Array || array.Length == 0)
                break;

            lengths.Add(array.Length);
            level = firstArrayElement(level, elem);
        }

        return ArrayDimsOfValue(value);
    }

    /// <summary>
    /// Go's GC pointer bitmap for the type <paramref name="t"/> represents: one byte per POINTER
    /// WORD of the object, <c>1</c> where that word holds a pointer the collector must scan and
    /// <c>0</c> where it does not, from the object's base upward. Null when the type's size or
    /// layout is not derivable.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This is the same truth <see cref="GoPtrBytesOf"/> reports at coarser resolution — that one
    /// answers where the LAST pointer word ends, this one answers WHICH words they are — and it
    /// reads the same memoized layout pass, so a type's mask and its <c>PtrBytes</c> can never
    /// disagree. The per-kind pointer words are Go's own memory shapes, not C#'s: a string is
    /// {ptr,len} so word 0 only; a slice is {ptr,len,cap}, likewise word 0; an interface is
    /// {type,data} and BOTH words are scanned; an array repeats its element's mask; a struct places
    /// each field's mask at that field's offset.
    /// </para>
    /// <para>
    /// The GRANULARITY is one entry per pointer-word, taken from <c>runtime.getgcmask</c>'s own
    /// construction (<c>make([]byte, n/goarch.PtrSize)</c>, indexed <c>[i/goarch.PtrSize]</c>) and
    /// NOT from reflect's doc comment, which says "one entry per byte" about the bitmap's storage.
    /// The distinction is load-bearing: <c>verifyGCBits</c> accepts a mask LONGER than expected
    /// (Go's iterator runs out to the size class) but compares by prefix, so a byte-vs-word
    /// transposition fails everywhere while a longer answer passes.
    /// </para>
    /// </remarks>
    public static byte[]? GoGCMaskOf(Type t, nint[]? arrayDims = null)
    {
        // A mask is one BYTE per pointer word, so a type large enough to need more words than an
        // array can hold has no representable mask -- reported as no mask at all, which is what Go
        // reports for a noscan span. That was already the outcome through GoSizeOf's negative
        // sentinel; it is now the stated reason rather than an accident of the signed width.
        if (!TryGoSizeOf(t, arrayDims, out nuint size) || size / (nuint)GoWordSize > int.MaxValue)
            return null;

        byte[] mask = new byte[size / (nuint)GoWordSize];

        return fillGCMask(mask, 0, t, arrayDims, 0) ? mask : null;
    }

    // Sets the pointer words of `t` into `mask`, at `wordBase` words from the object's base.
    // Returns false when the type's layout is not derivable, which makes the whole mask unanswerable
    // rather than silently short — a mask that is WRONG passes no prefix check, and one that is
    // merely absent is an honest "cannot say".
    private static bool fillGCMask(byte[] mask, nint wordBase, Type t, nint[]? arrayDims, int depth)
    {
        if (depth > MaxLayoutDepth)
            return false;

        void set(nint word)
        {
            if (word >= 0 && word < mask.Length)
                mask[word] = 1;
        }

        switch (KindOf(t))
        {
            case Bool or Int8 or Uint8 or Int16 or Uint16 or Int32 or Uint32 or Float32
                 or Int or Uint or Int64 or Uint64 or Uintptr or Float64
                 or Complex64 or Complex128:
                return true;

            // {ptr, len} and {ptr, len, cap}: the pointer is first and it is the only one.
            case String or Slice:
                set(wordBase);
                return true;

            // {type, data} — both words are scanned.
            case Interface:
                set(wordBase);
                set(wordBase + 1);
                return true;

            case Pointer or UnsafePointer or Map or Chan or Func:
                set(wordBase);
                return true;

            case Array:
            {
                arrayDims ??= DeclaredArrayDims(t);

                if (arrayDims is not { Length: > 0 })
                    return false;

                Type? elem = ElementType(t);

                if (elem is null)
                    return false;

                nint[]? elemDims = arrayDims.Length > 1 ? arrayDims[1..] : null;

                // A pointer-free element makes the whole array pointer-free however long it is,
                // which is also what keeps a [1_000_000]int from costing a million iterations here.
                nint elemPtrBytes = goPtrBytesOf(elem, elemDims, depth + 1);

                if (elemPtrBytes < 0)
                    return false;

                if (elemPtrBytes == 0)
                    return true;

                if (!tryGoSizeOf(elem, elemDims, depth + 1, out nuint elemSizeBytes) ||
                    elemSizeBytes == 0 || elemSizeBytes > (nuint)nint.MaxValue)
                {
                    return false;
                }

                nint elemSize = (nint)elemSizeBytes;

                for (nint i = 0; i < arrayDims[0]; i++)
                {
                    nint at = wordBase + i * elemSize / GoWordSize;

                    if (at >= mask.Length)
                        break;

                    if (!fillGCMask(mask, at, elem, elemDims, depth + 1))
                        return false;
                }

                return true;
            }

            case Struct:
            {
                StructLayout layout = structLayoutOf(t, depth);

                if (!layout.Known)
                    return false;

                GoFieldInfo[] fields = GoFields(t);

                if (fields.Length != layout.Offsets.Length)
                    return false;

                for (int i = 0; i < fields.Length; i++)
                {
                    if (!fillGCMask(mask, wordBase + layout.Offsets[i] / GoWordSize, fields[i].Type, fields[i].ArrayDims, depth + 1))
                        return false;
                }

                return true;
            }

            default:
                return false;
        }
    }

    /// <summary>
    /// The array dims a STRUCT FIELD carries as a converter STAMP — <c>[GoArrayDims]</c>, the dims
    /// the field's descriptor hands down through <c>Elem()</c> — or null when the field carries none.
    /// </summary>
    /// <remarks>
    /// The stamp exists for the two hops <see cref="FieldArrayDims"/>' zero-instance route cannot
    /// see: a nil <c>ж&lt;array&lt;T&gt;&gt;</c> has no pointee to measure, and a nil map has no
    /// entry whose element could reveal a length. Both are ordinary shapes at a DECODE target —
    /// encoding/gob reaches <c>*[3]float64</c> and <c>map[[2]string][2]*float64</c> fields through
    /// <c>reflect.Type.Field(i)</c> on a struct nothing has populated yet — so the datum has to be in
    /// the emitted C#, exactly as it is for a func parameter.
    /// </remarks>
    public static nint[]? FieldStampedDims(FieldInfo field)
    {
        if (field.GetCustomAttributes(typeof(GoArrayDimsAttribute), false) is [GoArrayDimsAttribute { Dims.Length: > 0 } stamped])
            return toNintDims(stamped.Dims);

        return RecordedDims(field) is { } recorded ? toNintDims(recorded) : null;
    }

    // -------- TYPE-level descriptor cargo (a DEFINED type's stamp beside its [GoType] marker) --------

    private static readonly ConcurrentDictionary<Type, nint[]?> s_typeStampedDims = new();

    /// <summary>
    /// The array dims a DEFINED type carries on itself -- <c>[GoArrayDims(N)]</c> on the wrapper struct of
    /// <c>type P *[N]T</c> (increment E3 follow-up 7g) -- or null when the type carries none. The twin of
    /// <see cref="TypeStampedChanDirChain"/>, read the same way.
    /// </summary>
    public static nint[]? TypeStampedDims(Type t)
    {
        return s_typeStampedDims.GetOrAdd(t, static type =>
            type.GetCustomAttributes(typeof(GoArrayDimsAttribute), false) is [GoArrayDimsAttribute { Dims.Length: > 0 } stamped]
                ? toNintDims(stamped.Dims)
                : null);
    }

    private static readonly ConcurrentDictionary<Type, nint[]?> s_typeStampedKeyDims = new();

    /// <summary>
    /// The map KEY dims a DEFINED map type carries on itself -- <c>[GoMapKeyDims(2)]</c> on the wrapper of
    /// <c>type MK map[[2]int]int</c> -- or null when the type carries none. The key twin of
    /// <see cref="TypeStampedDims"/>.
    /// </summary>
    public static nint[]? TypeStampedKeyDims(Type t)
    {
        return s_typeStampedKeyDims.GetOrAdd(t, static type =>
            type.GetCustomAttributes(typeof(GoMapKeyDimsAttribute), false) is [GoMapKeyDimsAttribute { Dims.Length: > 0 } stamped]
                ? toNintDims(stamped.Dims)
                : null);
    }

    private static readonly ConcurrentDictionary<Type, (nint[]?[]? paramDims, GoSigDims? sig)> s_delegateTypeDims = new();

    /// <summary>
    /// The array lengths a converted DELEGATE TYPE declares on its own <c>Invoke</c>, or nulls when it declares none
    /// (every <c>Func&lt;&gt;</c> and <c>Action&lt;&gt;</c>): its parameters', the <c>[GoArrayDims(3)]</c> the converter
    /// writes on <c>public delegate void F([GoArrayDims(3)] array&lt;nint&gt; _)</c> for <c>type F func([3]int)</c>, and
    /// the rest of its signature, its results' and its func-typed parameters',
    /// <c>[return: GoSigDims("func()([32])")] public delegate array&lt;byte&gt; HashFunc(slice&lt;byte&gt; _)</c> for
    /// <c>type HashFunc func([]byte) [32]byte</c>.
    /// </summary>
    /// <remarks>
    /// <see cref="FuncParamDims"/> and <see cref="FuncSigDims"/> read the same cargo off a func VALUE's target method; a
    /// route with no value (TypeFor, a struct field, a nil F) reads it here, so both intern to one descriptor and
    /// <c>In(0).Len()</c> answers 3.
    /// </remarks>
    public static (nint[]?[]? paramDims, GoSigDims? sig) DelegateTypeDims(Type t)
    {
        return s_delegateTypeDims.GetOrAdd(t, static type =>
        {
            if (!typeof(Delegate).IsAssignableFrom(type) || type == typeof(Delegate) || type == typeof(MulticastDelegate) ||
                type.GetMethod("Invoke") is not { } invoke)
            {
                return (null, null);
            }

            ParameterInfo[] parameters = invoke.GetParameters();
            return (paramDims(invoke, parameters), paramSigs(invoke, parameters));
        });
    }

    private static readonly ConcurrentDictionary<Type, nint[]?> s_definedArrayDims = new();

    /// <summary>
    /// The dims a DEFINED array type declares -- the whole leading <c>[N][M]...</c> chain of its
    /// <c>[GoType("[N]E")]</c> marker, outermost first -- or null for every other type.
    /// </summary>
    /// <remarks>
    /// <c>type A [4]int</c> emits as a go2cs-gen wrapper struct over an <c>array&lt;nint&gt;</c>, which
    /// carries its length in the INSTANCE, so the marker is the one place the TYPE spells it. A descriptor
    /// built from the type alone (<c>abi.TypeFor[A]()</c>, a pointer's <c>Elem()</c>) read no dims without
    /// it: <c>Size_</c> 0 and a nil <c>ArrayType()</c>, which sent unique.Make down its zero-size arm and
    /// makeCloneSeq into a nil dereference. The chain stops at the first segment that is not a constant
    /// length, so <c>[2]E</c> declares [2] and leaves a NAMED element E to answer its own length from its
    /// own marker when its descriptor is built, as Go's element type carries its own; <c>[2][3]nint</c>
    /// declares [2,3], since an UNNAMED inner array has no type of its own to answer from. (The converter
    /// spells that shape today as a <c>[GoArrayDims]</c> stamp, which <see cref="TypeStampedDims"/>
    /// answers first; this reads the marker's chain whole so the two spellings agree.) A type defined over another NAMED
    /// array, <c>type E2 E</c>, has that type's name for a marker, <c>[GoType("E")]</c>, and declares what that type does:
    /// go2cs-gen's wrapper holds a value of it.
    /// </remarks>
    public static nint[]? DefinedArrayDims(Type t)
    {
        return s_definedArrayDims.GetOrAdd(t, static type =>
            goTypeMarkerOf(type) is not { Definition: { Length: > 0 } definition } ? null :
            definition[0] == '[' ? parseLeadingDims(definition) :
            type.IsValueType && KindOf(type) == Array && ValueAdapterWrappedType(type) is { } over ? DeclaredArrayDims(over) : null);
    }

    // The leading constant-length [N][M]... segments of a Go type spelling, or null when the first is not one.
    private static nint[]? parseLeadingDims(string definition)
    {
        System.Collections.Generic.List<nint> dims = [];
        ReadOnlySpan<char> rest = definition;

        while (rest is ['[', _, ..] && rest.IndexOf(']') is var close and > 1 &&
               long.TryParse(rest[1..close], System.Globalization.NumberStyles.None,
                   System.Globalization.CultureInfo.InvariantCulture, out long declared))
        {
            dims.Add((nint)declared);
            rest = rest[(close + 1)..];
        }

        return dims.Count == 0 ? null : dims.ToArray();
    }

    private static readonly ConcurrentDictionary<Type, nint[]?> s_declaredArrayDims = new();

    /// <summary>
    /// The dims an array TYPE declares on itself -- its <c>[GoArrayDims]</c> stamp, else a defined array's
    /// declared chain (<see cref="DefinedArrayDims"/>) -- or null. A layout walk that reaches an array with
    /// no dims carried down to it reads these: that is a NAMED array element (<c>type N [2]E</c> over
    /// <c>type E [3]int</c>), whose length lives on its own type, as Go's element type carries its own.
    /// </summary>
    internal static nint[]? DeclaredArrayDims(Type t)
    {
        return s_declaredArrayDims.GetOrAdd(t, static type =>
            InlineArrayLength(type) is > 0 and int inline ? inlineArrayDims(type, inline) : TypeStampedDims(type) ?? DefinedArrayDims(type));
    }

    private static readonly ConcurrentDictionary<Type, int> s_ownedArrayDepths = new();
    private static readonly ConcurrentDictionary<Type, int> s_elementArrayDepths = new();

    /// <summary>
    /// The dims cargo <paramref name="dims"/> cut to the positions the type <paramref name="t"/> spells itself: the
    /// array levels its chain reaches, through pointers, slices, channels and map elements, before the first element
    /// that declares its own dims (a NAMED array). Null when it spells none; <paramref name="dims"/> itself when
    /// nothing is cut.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A container of a named array (<c>[]quad</c>, <c>type quad [4]int</c>) is one Go type, but its cargo arrives in
    /// two spellings: a builder or a value hands quad's own length down ([4]), while <c>TypeFor</c> and a typed nil
    /// carry none. The descriptor interns on its dims, so the two spellings made two descriptors and
    /// <c>TypeOf(x) == TypeOf(y)</c> was false for one type. A named element answers its own length from its own
    /// marker when <c>Elem()</c> builds it (<see cref="DefinedArrayDims"/>), as Go's element type carries its own, so
    /// the positions past it say nothing the type does not, and dropping them is the one spelling every route reaches.
    /// </para>
    /// <para>
    /// The descriptor's OWN type is walked from itself whatever its name: a defined container (<c>type S [][3]int</c>)
    /// still spells the unnamed levels under it. <see cref="ElementArrayDims"/> walks a type reached as an element,
    /// a map key or a func parameter, which stops at once when that type is a named array.
    /// </para>
    /// </remarks>
    public static nint[]? OwnArrayDims(Type t, nint[]? dims)
    {
        return dims is { Length: > 0 } ? cutArrayDims(dims, s_ownedArrayDepths.GetOrAdd(t, static type => unnamedArrayDepth(type, false))) : dims;
    }

    /// <summary>
    /// <see cref="OwnArrayDims"/> for a type reached as an element, a map key or a func parameter: a NAMED array there
    /// answers its own dims, so cargo for it is dropped whole.
    /// </summary>
    public static nint[]? ElementArrayDims(Type t, nint[]? dims)
    {
        return dims is { Length: > 0 } ? cutArrayDims(dims, s_elementArrayDepths.GetOrAdd(t, static type => unnamedArrayDepth(type, true))) : dims;
    }

    private static nint[]? cutArrayDims(nint[] dims, int depth)
    {
        return dims.Length <= depth ? dims : depth == 0 ? null : dims[..depth];
    }

    // The count of array levels from t down to the first element that declares its own array dims (a named array, or a
    // type stamped with [GoArrayDims]), or int.MaxValue when the walk reaches none: then every position is the
    // container's to spell, and nothing is cut. A NAMED container that declares no dims of its own (`type S [][3]int`)
    // is walked through, not stopped at: its descriptor cannot answer the 3 itself, so the cargo is the only place the
    // length lives, and dropping it would lose it.
    private static int unnamedArrayDepth(Type t, bool element)
    {
        int depth = 0;

        for (int level = 0; level <= MaxLayoutDepth; level++)
        {
            if ((element || level > 0) && InlineArrayLength(t) <= 0 && DeclaredArrayDims(t) is not null)
                return depth;

            switch (KindOf(t))
            {
                case Array:
                    depth++;
                    break;
                case Slice or Pointer or Chan or Map:
                    break;
                default:
                    return int.MaxValue;
            }

            if (ElementType(t) is not { } elem)
                return int.MaxValue;

            t = elem;
        }

        return int.MaxValue;
    }

    private static readonly ConcurrentDictionary<Type, bool> s_keyDimsBehindName = new();

    /// <summary>
    /// The key-dims cargo <paramref name="keyDims"/> of the type <paramref name="t"/>, or null when the map it describes
    /// lies behind an element that declares those key dims itself (<see cref="TypeStampedKeyDims"/>).
    /// </summary>
    /// <remarks>
    /// The key twin of <see cref="OwnArrayDims"/>, for the same reason: <c>*Sums</c> with
    /// <c>type Sums []map[[2]int]string</c> is one Go type, but <c>PointerTo</c>, <c>New</c> and <c>SliceOf</c> hand the
    /// key's length of Sums down ([2]) while a typed nil carries none, and the two interned to two descriptors. Sums
    /// answers the length from its own stamp when <c>Elem()</c> builds it. A named element WITHOUT a stamp (a generic
    /// <c>type G[K comparable] map[K]string</c>, <c>type PM *map[[2]int]string</c>) cannot, so the cargo stays.
    /// </remarks>
    public static nint[]? OwnKeyDims(Type t, nint[]? keyDims)
    {
        return keyDims is null || !s_keyDimsBehindName.GetOrAdd(t, static type => keyDimsBehindName(type)) ? keyDims : null;
    }

    private static bool keyDimsBehindName(Type t)
    {
        for (int level = 0; level <= MaxLayoutDepth; level++)
        {
            if (level > 0 && TypeStampedKeyDims(t) is not null)
                return true;

            if (KindOf(t) is not (Array or Slice or Pointer or Chan) || ElementType(t) is not { } elem)
                return false;

            t = elem;
        }

        return false;
    }

    private static readonly ConcurrentDictionary<Type, int> s_ownedChanDepths = new();

    /// <summary>
    /// The direction chain <paramref name="chain"/> of the type <paramref name="t"/>, cut to the channel levels before the
    /// first element that declares its own directions (<see cref="TypeStampedChanDirChain"/>). Null when none is left.
    /// </summary>
    /// <remarks>
    /// The channel twin of <see cref="OwnArrayDims"/>: <c>*R</c> with <c>type R &lt;-chan int</c> is one Go type, but
    /// <c>PointerTo</c>, <c>New</c>, <c>SliceOf</c> and <c>ChanOf</c> hand R's direction down while a typed nil carries none.
    /// </remarks>
    public static GoChanDir[]? OwnChanDirs(Type t, GoChanDir[]? chain)
    {
        if (chain is not { Length: > 0 })
            return chain;

        int depth = s_ownedChanDepths.GetOrAdd(t, static type => unnamedChanDepth(type));
        return chain.Length <= depth ? chain : depth == 0 ? null : chain[..depth];
    }

    private static int unnamedChanDepth(Type t)
    {
        int depth = 0;

        for (int level = 0; level <= MaxLayoutDepth; level++)
        {
            if (level > 0 && TypeStampedChanDirChain(t) is not null)
                return depth;

            int kind = KindOf(t);

            if (kind == Chan)
                depth++;

            if (kind is not (Array or Slice or Pointer or Chan or Map) || ElementType(t) is not { } elem)
                return int.MaxValue;

            t = elem;
        }

        return int.MaxValue;
    }

    private static readonly ConcurrentDictionary<Type, GoChanDir[]?> s_typeStampedChanDirChains = new();

    /// <summary>
    /// The channel direction chain a DEFINED channel type carries on itself -- <c>[GoChanDir(...)]</c> on the
    /// wrapper struct of <c>type R &lt;-chan T</c> (increment E3 follow-up 7e-b) -- or null when the type
    /// carries none. Memoized per type like <c>goTypeMarkerOf</c>, for the same reason: <c>abi.synthType</c>
    /// asks on every descriptor, and a type's attributes are an immutable fact.
    /// </summary>
    public static GoChanDir[]? TypeStampedChanDirChain(Type t)
    {
        return s_typeStampedChanDirChains.GetOrAdd(t, static type =>
            type.GetCustomAttributes(typeof(GoChanDirAttribute), false) is [GoChanDirAttribute { DirChain.Length: > 0 } stamped]
                ? stamped.DirChain
                : null);
    }

    /// <summary>
    /// The DESCRIPTOR CARRIER a struct FIELD carries as a converter stamp — the uninhabited
    /// interface that holds the Go name of a defined-over-interface type the emission erased to a
    /// <c>using</c> alias — or null when the field carries none.
    /// </summary>
    /// <remarks>
    /// Read off the <see cref="FieldInfo"/> exactly as <see cref="FieldStampedDims"/> reads
    /// <c>[GoArrayDims]</c>, and for the same reason: the datum cannot live in the managed field
    /// type. A hand-written field states it with the attribute; the converter records it on the
    /// declaring type instead (<see cref="GoMemberFact.Descriptor"/>), in the package's metadata
    /// file, so converted code carries neither. Only <c>Self</c> is read — the
    /// <c>Elem</c>/<c>Key</c> slots need the carrier on the descriptor rather than at the access,
    /// which is a descriptor-shape change sequenced after this one.
    /// </remarks>
    public static Type? FieldDescriptorType(FieldInfo field)
    {
        return field.GetCustomAttributes(typeof(GoDescriptorTypeAttribute), false) is [GoDescriptorTypeAttribute { Self: { } carrier }]
            ? carrier
            : RecordedDescriptorCarrier(field);
    }

    /// <summary>
    /// The array dims of a map-typed STRUCT FIELD's KEY — what <c>reflect.Type.Key()</c> hands down —
    /// from a hand-written <c>[GoMapKeyDims]</c> stamp or the converter's key dims comment, which
    /// go2cs-gen records on the declaring type (<see cref="GoMemberFact.KeyDims"/>), or null when the
    /// field carries none.
    /// </summary>
    public static nint[]? FieldMapKeyDims(FieldInfo field)
    {
        if (field.GetCustomAttributes(typeof(GoMapKeyDimsAttribute), false) is [GoMapKeyDimsAttribute { Dims.Length: > 0 } stamped])
            return toNintDims(stamped.Dims);

        return RecordedKeyDims(field) is { } recorded ? toNintDims(recorded) : null;
    }

    private static nint[] toNintDims(int[] dims)
    {
        nint[] result = new nint[dims.Length];

        for (int i = 0; i < dims.Length; i++)
            result[i] = dims[i];

        return result;
    }

    // The 64-bit twin, for [GoArrayDims]. A Go array length is Go's `int`, 64-bit on a 64-bit
    // platform, and the standard library uses the full range — runtime's `*[1<<50 - 1]byte`
    // unbounded-array idiom. nint is already the destination width here, so the widening costs
    // nothing: this overload exists because the CARRIER widened, not because the target did.
    private static nint[] toNintDims(long[] dims)
    {
        nint[] result = new nint[dims.Length];

        for (int i = 0; i < dims.Length; i++)
            result[i] = (nint)dims[i];

        return result;
    }

    // -------- channel direction (abi.Type.ChanDir; rtype.String; assignability's chan arm) --------
    //
    // The same cargo shape as the array dims above, at the same finite set of positions, and for
    // the same reason: a Go channel's DIRECTION is part of its type, and `chan T`, `chan<- T` and
    // `<-chan T` all emit as one `channel<T>`. Each source below answers for the one position the
    // others cannot reach — a live value, the value behind a pointer, and a struct field's
    // initializer-borne zero. Unstamped is not a failure: it is a channel nothing narrowed, and
    // the bridge reports it as bidirectional, which is what it has always reported.

    /// <summary>
    /// The Go channel direction carried by a LIVE channel value, or
    /// <see cref="GoChanDir.Unstamped"/> when the value is not a channel or no source stamped one.
    /// </summary>
    public static GoChanDir ChanDirOfValue(object? value)
    {
        object? box = value;

        while (box is IInterfaceAdapter { Value: not null } interfaceAdapter)
            box = interfaceAdapter.Value;

        return box is IChannel channel ? channel.Direction : GoChanDir.Unstamped;
    }

    /// <summary>
    /// The Go channel direction of the value BEHIND a live pointer — <c>*chan&lt;- string</c>
    /// reports <see cref="GoChanDir.Send"/> — or <see cref="GoChanDir.Unstamped"/> when there is
    /// no such pointee.
    /// </summary>
    /// <remarks>
    /// A POINTER descriptor carries its pointee's direction unshifted, exactly as it carries the
    /// pointee's array dims (a pointer has no direction of its own), so <c>Elem()</c> hands the
    /// cargo straight down. This is the position <c>new(chan&lt;- string)</c> occupies, and the
    /// reason a NIL channel has to be able to carry a direction at all: the pointee is the zero
    /// value of a directional type, so there is no core to read and no length to measure — only
    /// the direction the converter seeded into the value.
    /// </remarks>
    public static GoChanDir PointeeChanDir(object? value)
    {
        object? box = value;

        while (box is IInterfaceAdapter { Value: not null } interfaceAdapter)
            box = interfaceAdapter.Value;

        if (box is IжAdapter { Box: not null } pointerAdapter)
            box = pointerAdapter.Box;

        if (box is IGoChanPointer carrier)
            return carrier.Cargo.DirChain is { Length: > 0 } chain ? chain[0] : GoChanDir.Unstamped;

        if (box is null || box is INilPointer { IsNilPointer: true } ||
            !TryPointerBoxElement(box.GetType(), out Type? pointee) || KindOf(pointee) != Chan)
        {
            return GoChanDir.Unstamped;
        }

        return ChanDirOfValue(ReadPointerSlot(box));
    }

    /// <summary>
    /// The Go channel direction of a channel-typed STRUCT FIELD, recovered from a cached zero
    /// instance of the declaring struct — the converter emits the direction as a field initializer
    /// (<c>= channel&lt;@string&gt;.SendOnly</c>) that the generated parameterless constructor runs,
    /// which is the same route <see cref="FieldArrayDims"/> takes for an array field's length.
    /// </summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    public static GoChanDir FieldChanDir(Type declaringType, FieldInfo field)
    {
        if (!declaringType.IsValueType)
            return GoChanDir.Unstamped;

        object? zero = s_zeroInstances.GetOrAdd(declaringType, static t => Activator.CreateInstance(t));
        return zero is null ? GoChanDir.Unstamped : ChanDirOfValue(field.GetValue(zero));
    }

    /// <summary>The unified channel-value cargo of a LIVE channel value (increment D), or <c>null</c>.</summary>
    public static ChanCargo? ChanCargoOfValue(object? value)
    {
        object? box = value;

        while (box is IInterfaceAdapter { Value: not null } interfaceAdapter)
            box = interfaceAdapter.Value;

        return box is IChannel channel ? channel.Cargo : null;
    }

    /// <summary>The cargo of the channel BEHIND a live pointer, the <c>new(chan (&lt;-chan T))</c> position, or <c>null</c>.</summary>
    public static ChanCargo? PointeeChanCargo(object? value)
    {
        object? box = value;

        while (box is IInterfaceAdapter { Value: not null } interfaceAdapter)
            box = interfaceAdapter.Value;

        if (box is IжAdapter { Box: not null } pointerAdapter)
            box = pointerAdapter.Box;

        if (box is IGoChanPointer carrier)
            return carrier.Cargo;

        if (box is null || box is INilPointer { IsNilPointer: true } ||
            !TryPointerBoxElement(box.GetType(), out Type? pointee) || KindOf(pointee) != Chan)
        {
            return null;
        }

        return ChanCargoOfValue(ReadPointerSlot(box));
    }

    /// <summary>The cargo of a channel-typed STRUCT FIELD, off the declaring struct's cached zero instance: the <c>typeTests</c> position.</summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    public static ChanCargo? FieldChanCargo(Type declaringType, FieldInfo field)
    {
        if (!declaringType.IsValueType)
            return null;

        object? zero = s_zeroInstances.GetOrAdd(declaringType, static t => Activator.CreateInstance(t));
        return zero is null ? null : ChanCargoOfValue(field.GetValue(zero));
    }

    // -------- func shape (rtype.NumIn/In/NumOut/Out/IsVariadic; Value.Call) --------

    /// <summary>
    /// The Go func shape of a converted delegate type, derived from its <c>Invoke</c> signature:
    /// a <c>void</c> return is zero results, a <c>ValueTuple</c> return is Go's multi-return
    /// (a converted Go struct is never a ValueTuple, so the rule is unambiguous), anything else
    /// one result. A golib variadic family delegate (<c>Funcꓸꓸꓸ</c>/<c>Actionꓸꓸꓸ</c>, whose tail
    /// is <c>params variadic&lt;T&gt;</c>) reports variadic with the tail as Go's <c>[]T</c>.
    /// </summary>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotTypeOnlyJustification)]
    public static bool TryFuncShape(Type delegateType, [NotNullWhen(true)] out Type[]? ins, [NotNullWhen(true)] out Type[]? outs, out bool isVariadic)
    {
        ins = null;
        outs = null;
        isVariadic = false;

        if (!typeof(Delegate).IsAssignableFrom(delegateType))
            return false;

        MethodInfo? invoke = DelegateInvoke(delegateType);

        if (invoke is null)
            return false;

        ParameterInfo[] parameters = invoke.GetParameters();

        ins = new Type[parameters.Length];

        for (int i = 0; i < parameters.Length; i++)
            ins[i] = parameters[i].ParameterType;

        // A trailing `variadic<T>` IS the variadic tail, and testing for it is what makes this exact.
        // The golib variadic delegate families (`Funcꓸꓸꓸ`/`Actionꓸꓸꓸ`) are only ONE of the shapes a
        // converted variadic func value takes: a declared `func(string, ...int)` used as a method
        // group in an `any` position acquires C#'s NATURAL delegate type instead, whose name carries
        // no family marker at all — so the name test reported it non-variadic and `In(1)` handed back
        // a raw `Span<int>`, which then rendered as `func(string, Span\`1)`. A `variadic<T>` parameter
        // cannot arise any other way in converted code (Go has no such type and the converter emits
        // one only for a variadic tail), so the shape test subsumes the name test rather than
        // widening it.
        // The converter's tail is `variadic<T>` (golib variadicPack.cs), the one tail the invoke and make
        // paths can carry; a hand-written `params Span<T>` reads as an ordinary trailing parameter.
        bool spanTail = ins.Length > 0 && ins[^1] is { IsGenericType: true } tail &&
                        tail.GetGenericTypeDefinition() == typeof(variadic<>);

        string name = delegateType.Name;
        isVariadic = spanTail ||
                     name.StartsWith("Func" + EllipsisOperator, StringComparison.Ordinal) ||
                     name.StartsWith("Action" + EllipsisOperator, StringComparison.Ordinal);

        if (spanTail)
            ins[^1] = typeof(slice<>).MakeGenericType(ins[^1].GetGenericArguments()[0]);

        Type ret = invoke.ReturnType;

        if (ret == typeof(void))
            outs = Type.EmptyTypes;
        else if (IsValueTuple(ret))
            outs = FlattenValueTuple(ret);
        else
            outs = [ret];

        return true;
    }

    /// <summary>
    /// The delegate type for a Go func signature — <see cref="TryFuncShape"/>'s INVERSE, and what
    /// <c>reflect.FuncOf</c> constructs.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Composed to be exactly what <see cref="TryFuncShape"/> reads back, so a type built here
    /// round-trips through <c>NumIn</c>/<c>In</c>/<c>NumOut</c>/<c>Out</c>/<c>IsVariadic</c>
    /// unchanged. That is the whole contract, and it is why the two live together: parameters become
    /// the delegate's <c>Invoke</c> parameters; a variadic tail becomes the trailing
    /// <c>variadic&lt;T&gt;</c> that the read side tests for (never a <c>slice&lt;T&gt;</c>, which it
    /// would report non-variadic); and the results become <c>void</c>, the single type, or a
    /// ValueTuple that nests past seven exactly as <c>FlattenValueTuple</c> unnests it.
    /// </para>
    /// <para>
    /// Go's own <c>FuncOf</c> builds a funcType record by reinterpreting a prototype func value's
    /// memory. There is no such record here — a Go func value IS a managed delegate — so the type is
    /// composed rather than reconstructed, the same substitution ChanOf and MapOf make.
    /// </para>
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    public static Type MakeGoFuncType(Type[] ins, Type[] outs, bool isVariadic)
    {
        Type[] parameters = (Type[])ins.Clone();

        if (isVariadic)
        {
            if (parameters.Length == 0)
                throw new ArgumentException("a variadic Go func needs at least one parameter", nameof(isVariadic));

            Type tail = parameters[^1];

            Type? elem = tail.IsGenericType && tail.GetGenericTypeDefinition() == typeof(slice<>)
                ? tail.GetGenericArguments()[0]
                : ElementType(tail);

            if (elem is null)
                throw new ArgumentException($"variadic tail '{tail.Name}' is not a slice", nameof(ins));

            parameters[^1] = typeof(variadic<>).MakeGenericType(elem);
        }

        return MakeDelegateType(parameters, makeGoResultType(outs));
    }

    // Go's result list as ONE managed return type: none is void, one is itself, and several are the
    // ValueTuple the converter already returns from a multi-result func.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredGenericJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    private static Type makeGoResultType(Type[] outs)
    {
        // Each definition is named by `typeof` AT its MakeGenericType call: the trim analyzer can
        // then see that no ValueTuple type parameter carries a member requirement, which it cannot
        // when the definition arrives through a helper's return value (IL2055).
        return outs.Length switch
        {
            0 => typeof(void),
            1 => outs[0],
            2 => typeof(ValueTuple<,>).MakeGenericType(outs),
            3 => typeof(ValueTuple<,,>).MakeGenericType(outs),
            4 => typeof(ValueTuple<,,,>).MakeGenericType(outs),
            5 => typeof(ValueTuple<,,,,>).MakeGenericType(outs),
            6 => typeof(ValueTuple<,,,,,>).MakeGenericType(outs),
            7 => typeof(ValueTuple<,,,,,,>).MakeGenericType(outs),

            // Past seven the eighth argument is TRest and holds the remainder — the chain
            // FlattenValueTuple walks, built here in the same shape.
            _ => typeof(ValueTuple<,,,,,,,>).MakeGenericType([.. outs[..7], makeGoResultType(outs[7..])])
        };
    }

    /// <summary>Whether <paramref name="type"/> is a <c>System.ValueTuple</c> instantiation.</summary>
    private static bool IsValueTuple(Type type)
    {
        return type.IsGenericType && type.FullName?.StartsWith("System.ValueTuple`", StringComparison.Ordinal) == true;
    }

    /// <summary>
    /// The Go RESULT list a multi-return delegate's tuple carries, flattened through any nesting.
    /// </summary>
    /// <remarks>
    /// A ValueTuple holds at most SEVEN values inline; an eighth generic argument is TRest, itself a
    /// ValueTuple carrying the remainder, and the nesting repeats. <c>GetGenericArguments</c> alone
    /// therefore answers the tuple's SHAPE, not Go's result list: for a nine-result func it returns
    /// eight entries whose last is <c>ValueTuple&lt;T8, T9&gt;</c> — one short, and with a type in the
    /// final slot that is not a Go result at all.
    ///
    /// That is a wrong ANSWER rather than a refusal, which is what made it costly: reflect's
    /// <c>NumOut</c>/<c>Out</c> read this list, and MakeFunc compares <c>len(results)</c> against it,
    /// so a Go func returning nine values met "reflect: wrong return count from function created by
    /// MakeFunc" — an error naming the caller's own return statement for a miscount this made.
    /// Measured on reflect's TestReflectMakeFuncCallABI, the suite's largest mismatch family.
    ///
    /// Walking TRest is the whole fix, and it is the exact mirror of the packing side in
    /// reflect/makefunc_impl.cs — one side reads the shape, the other builds it, and they have to
    /// agree about where the seam is.
    /// </remarks>
    private static Type[] FlattenValueTuple(Type tuple)
    {
        // Count first, then fill: two cheap walks over a chain that is at most a few links long,
        // and no collection type this file does not already import.
        int count = 0;
        Type level = tuple;

        while (true)
        {
            Type[] elements = level.GetGenericArguments();

            // Eight arguments means the last is TRest — but only when it is itself a tuple. A
            // legitimate eight-element shape whose final argument is an ordinary type is not a nest
            // and must be taken whole.
            if (elements.Length == 8 && IsValueTuple(elements[7]))
            {
                count += 7;
                level = elements[7];
                continue;
            }

            count += elements.Length;
            break;
        }

        Type[] flattened = new Type[count];
        int next = 0;
        level = tuple;

        while (true)
        {
            Type[] elements = level.GetGenericArguments();

            if (elements.Length == 8 && IsValueTuple(elements[7]))
            {
                for (int i = 0; i < 7; i++)
                    flattened[next++] = elements[i];

                level = elements[7];
                continue;
            }

            for (int i = 0; i < elements.Length; i++)
                flattened[next++] = elements[i];

            return flattened;
        }
    }

    // -------- variadic invocation (Value.Call over a `params variadic<T>` tail) --------

    /// <summary>
    /// The most fixed parameters a variadic func value can carry ahead of its tail — golib's
    /// <c>Actionꓸꓸꓸ</c>/<c>Funcꓸꓸꓸ</c> families stop there, mirroring the BCL Action/Func arities.
    /// </summary>
    public const int MaxVariadicFixedParameters = 8;

    // The two families, indexed BY FIXED-PARAMETER COUNT: entry `n` takes n fixed parameters plus
    // the tail (and, for Func, the result). See golib variadic.cs for the declarations.
    private static readonly Type[] s_variadicActionFamily =
    [
        typeof(Actionꓸꓸꓸ<>), typeof(Actionꓸꓸꓸ<,>), typeof(Actionꓸꓸꓸ<,,>), typeof(Actionꓸꓸꓸ<,,,>),
        typeof(Actionꓸꓸꓸ<,,,,>), typeof(Actionꓸꓸꓸ<,,,,,>), typeof(Actionꓸꓸꓸ<,,,,,,>),
        typeof(Actionꓸꓸꓸ<,,,,,,,>), typeof(Actionꓸꓸꓸ<,,,,,,,,>)
    ];

    private static readonly Type[] s_variadicFuncFamily =
    [
        typeof(Funcꓸꓸꓸ<,>), typeof(Funcꓸꓸꓸ<,,>), typeof(Funcꓸꓸꓸ<,,,>), typeof(Funcꓸꓸꓸ<,,,,>),
        typeof(Funcꓸꓸꓸ<,,,,,>), typeof(Funcꓸꓸꓸ<,,,,,,>), typeof(Funcꓸꓸꓸ<,,,,,,,>),
        typeof(Funcꓸꓸꓸ<,,,,,,,,>), typeof(Funcꓸꓸꓸ<,,,,,,,,,>)
    ];

    // One per delegate TYPE: the family type its instances rebind onto, and the closed trampoline
    // that performs the typed call. Both are functions of the type alone, so they cache together.
    private sealed record VariadicInvoker(Type FamilyType, Func<Delegate, object?[], object?, object?> Call);

    private static readonly ConcurrentDictionary<Type, VariadicInvoker> s_variadicInvokers = new();

    /// <summary>
    /// Calls a converted Go VARIADIC func value whose tail is already packed into
    /// <paramref name="tail"/> (a <c>TArg[]</c> of the tail's element type), and returns the raw
    /// delegate result — <c>null</c> for a no-result func, a <c>ValueTuple</c> for a Go
    /// multi-return, exactly the shape the non-variadic path receives.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This exists because NO reflective invoke path can call one. A converted Go variadic lowers
    /// its tail to <c>params variadic&lt;TArg&gt;</c> (see golib variadic.cs), <c>variadic&lt;T&gt;</c> is a
    /// ref struct, and both <see cref="Delegate.DynamicInvoke"/> and <see cref="MethodBase.Invoke"/>
    /// marshal their arguments through <c>object?[]</c> — which a ref struct cannot enter. Nor can
    /// an expression tree stand in: <c>System.Linq.Expressions</c> rejects a byref-like type
    /// outright, so the sibling method-value binder's <c>Expression.Lambda</c> approach
    /// (GoReflect.MethodSets.cs) does not generalize here.
    /// </para>
    /// <para>
    /// So the call is made in TYPED code — one small generic trampoline per family arity, closed
    /// over the delegate's own parameter types by <c>MakeGenericMethod</c> and cached as an ordinary
    /// delegate (the idiom FieldAliasBox's makeFieldBox uses in GoReflect.FieldAccess.cs). Inside a trampoline
    /// the tail is a <c>TArg[]</c> and its conversion to <c>variadic&lt;TArg&gt;</c> (a spread pack, see variadicTail) is an ordinary
    /// one, so nothing is ever boxed.
    /// </para>
    /// <para>
    /// The trampoline casts to the golib FAMILY delegate, and the value being called is not always
    /// one: a variadic func literal in an <c>any</c> slot, or a declared variadic used as a method
    /// group there, acquires C#'s NATURAL delegate type instead — the same shape difference
    /// <see cref="TryFuncShape"/> had to stop reading off the type NAME. Those rebind onto the
    /// family, which is exact rather than a best-effort match: the family's type arguments are
    /// constructed FROM this delegate's own <c>Invoke</c> signature, so the two agree by
    /// construction and only the nominal type differs. A delegate that already IS its family type
    /// skips the rebind.
    /// </para>
    /// <para>
    /// The rebind RETARGETS through <c>Invoke</c> — the family delegate closes over the original
    /// delegate as its receiver — rather than re-binding the original's own target and method. That
    /// is what makes it total. A delegate the BRIDGE ITSELF built is expression-compiled
    /// (<c>Value.Method</c> binds a receiver that way, and a variadic method value lands here), and
    /// a compiled lambda's <c>Method</c> is not a runtime <see cref="MethodInfo"/>, which
    /// <see cref="Delegate.CreateDelegate(Type, object, MethodInfo)"/> rejects outright
    /// ("MethodInfo must be a runtime MethodInfo object"). <c>Invoke</c> is always a real method on
    /// a real delegate type, so this form has no such blind spot — and it carries a multicast
    /// invocation list intact, which re-binding a single target and method silently would not.
    /// </para>
    /// <para>
    /// A direct typed call also means a panic inside the callee propagates natively, rather than
    /// arriving wrapped in a <see cref="TargetInvocationException"/> the caller must unwrap.
    /// </para>
    /// </remarks>
    public static object? InvokeVariadic(Delegate del, object?[] fixedArgs, Array tail) =>
        invokeVariadic(del, fixedArgs, tail);

    /// <summary>
    /// Calls a converted Go VARIADIC func value with its tail passed as ONE slice — reflect's
    /// <c>CallSlice</c>, Go's <c>f(fixed, s...)</c>. <paramref name="tailSlice"/> is a boxed
    /// <c>slice&lt;TArg&gt;</c> (or null for the nil slice), and the callee receives that slice itself, so
    /// its element writes are visible through the caller's slice exactly as in Go.
    /// </summary>
    public static object? InvokeVariadicSlice(Delegate del, object?[] fixedArgs, object? tailSlice) =>
        invokeVariadic(del, fixedArgs, tailSlice);

    private static object? invokeVariadic(Delegate del, object?[] fixedArgs, object? tail)
    {
        Type delegateType = del.GetType();
        VariadicInvoker invoker = s_variadicInvokers.GetOrAdd(delegateType, static t => buildVariadicInvoker(t));
        Delegate bound = delegateType == invoker.FamilyType ? del : rebindToVariadicFamily(del, invoker.FamilyType);

        return invoker.Call(bound, fixedArgs, tail);
    }

    private static VariadicInvoker buildVariadicInvoker(Type delegateType)
    {
        MethodInfo? invoke = DelegateInvoke(delegateType);
        ParameterInfo[] parameters = invoke?.GetParameters() ?? [];

        if (invoke is null || parameters.Length == 0 ||
            parameters[^1].ParameterType is not { IsGenericType: true } tailParameter ||
            tailParameter.GetGenericTypeDefinition() != typeof(variadic<>))
        {
            throw new NotImplementedException(
                $"reflect: '{GoTypeName(delegateType)}' is not a variadic func value (its Invoke has no variadic<T> tail)");
        }

        int fixedCount = parameters.Length - 1;
        bool hasResult = invoke.ReturnType != typeof(void);

        if (fixedCount > MaxVariadicFixedParameters)
        {
            throw new PanicException(
                $"go2cs: reflect: calling a variadic func value with {fixedCount} fixed parameters is not implemented — golib's " +
                $"Actionꓸꓸꓸ/Funcꓸꓸꓸ families stop at {MaxVariadicFixedParameters} (no demonstrated consumer beyond that)");
        }

        // <T1..Tn, TArg[, TResult]> — the family's type arguments ARE this delegate's own parameter
        // types, which is what makes the rebind above exact rather than a signature search.
        Type[] typeArguments = new Type[fixedCount + (hasResult ? 2 : 1)];

        for (int i = 0; i < fixedCount; i++)
            typeArguments[i] = parameters[i].ParameterType;

        typeArguments[fixedCount] = tailParameter.GetGenericArguments()[0];

        if (hasResult)
            typeArguments[^1] = invoke.ReturnType;

        Type familyDefinition = (hasResult ? s_variadicFuncFamily : s_variadicActionFamily)[fixedCount];
        Type familyType = variadicFamilyType(delegateType, familyDefinition, typeArguments);

        // A signature go2cs-gen registered is closed by compiled code (GoReflect.VariadicRegistry.cs).
        if (registeredVariadic(familyType) is { } registered)
            return new VariadicInvoker(familyType, registered.Call);

        return new VariadicInvoker(familyType, closeVariadicTrampoline<Func<Delegate, object?[], object?, object?>>(
            delegateType, familyDefinition, $"{(hasResult ? "callVariadicFunc" : "callVariadicAction")}{fixedCount}", typeArguments));
    }

    /// <summary>
    /// The <c>Invoke</c> method of a delegate type, or null when <paramref name="delegateType"/> is not one.
    /// </summary>
    /// <remarks>
    /// The one place golib reads a delegate's signature by reflection (trim stage 1, docs/PLAN-golib-full-trim.md). A
    /// delegate type's <c>Invoke</c> is the method the runtime itself calls through: a delegate type cannot be
    /// constructed without it, and every delegate golib is handed was constructed.
    /// </remarks>
    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Invoke is the method the runtime calls a delegate through; no constructed delegate type lacks it.")]
    internal static MethodInfo? DelegateInvoke(Type delegateType) => delegateType.GetMethod("Invoke");

    private static Delegate rebindToVariadicFamily(Delegate del, Type familyType)
    {
        try
        {
            return Delegate.CreateDelegate(familyType, del, DelegateInvoke(del.GetType())!);
        }
        catch (Exception ex) when (ex is ArgumentException or MethodAccessException or MissingMethodException)
        {
            throw new NotImplementedException(
                $"reflect: the variadic func value '{GoTypeName(del.GetType())}' could not be rebound onto golib's " +
                $"'{familyType.Name}' family delegate", ex);
        }
    }

    // The eighteen trampolines. Each makes the same three moves — cast to the family type, unbox the
    // fixed arguments, hand the tail over as a variadic pack — and differs only in arity, so they are
    // written out rather than generated: the closed set IS golib's variadic family (variadic.cs).

    // The tail as a SPREAD pack, so the callee receives a slice header exactly as Go's `f(s...)` hands
    // one over. A Call tail is a fresh TArg[] (Go builds a new slice for it too); a CallSlice tail is
    // the caller's own slice<TArg>, carried through so a callee's element writes reach the caller's
    // backing array, as Go's CallSlice does. Null is the nil slice.
    private static variadic<TArg> variadicTail<TArg>(object? t) => t switch
    {
        slice<TArg> spread => new variadic<TArg>(spread),
        // A named slice type (`type S []T`) is assignable to the tail's []T: its window, shared.
        ISlice<TArg> named => new variadic<TArg>(new slice<TArg>(named)),
        TArg[] fresh => new variadic<TArg>(new slice<TArg>(fresh)),
        null => new variadic<TArg>(default(slice<TArg>)),
        _ => throw new ArgumentException($"variadic tail '{t.GetType().Name}' is neither a slice nor an array of '{typeof(TArg).Name}'", nameof(t))
    };

    private static object? callVariadicAction0<TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<TArg>)d)(variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction1<T1, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, TArg>)d)((T1)a[0]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction2<T1, T2, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, TArg>)d)((T1)a[0]!, (T2)a[1]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction3<T1, T2, T3, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction4<T1, T2, T3, T4, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, T4, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction5<T1, T2, T3, T4, T5, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, T4, T5, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction6<T1, T2, T3, T4, T5, T6, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, T4, T5, T6, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction7<T1, T2, T3, T4, T5, T6, T7, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, (T7)a[6]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicAction8<T1, T2, T3, T4, T5, T6, T7, T8, TArg>(Delegate d, object?[] a, object? t)
    { ((Actionꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, T8, TArg>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, (T7)a[6]!, (T8)a[7]!, variadicTail<TArg>(t)); return null; }

    private static object? callVariadicFunc0<TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<TArg, TResult>)d)(variadicTail<TArg>(t)); }

    private static object? callVariadicFunc1<T1, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, TArg, TResult>)d)((T1)a[0]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc2<T1, T2, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc3<T1, T2, T3, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc4<T1, T2, T3, T4, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, T4, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc5<T1, T2, T3, T4, T5, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, T4, T5, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc6<T1, T2, T3, T4, T5, T6, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc7<T1, T2, T3, T4, T5, T6, T7, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, (T7)a[6]!, variadicTail<TArg>(t)); }

    private static object? callVariadicFunc8<T1, T2, T3, T4, T5, T6, T7, T8, TArg, TResult>(Delegate d, object?[] a, object? t)
    { return ((Funcꓸꓸꓸ<T1, T2, T3, T4, T5, T6, T7, T8, TArg, TResult>)d)((T1)a[0]!, (T2)a[1]!, (T3)a[2]!, (T4)a[3]!, (T5)a[4]!, (T6)a[5]!, (T7)a[6]!, (T8)a[7]!, variadicTail<TArg>(t)); }

    /// <summary>
    /// The per-parameter Go array dimensions of a converted func VALUE — one entry per parameter,
    /// null where that parameter is not a fixed-size array — or null when nothing is carried.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The dimension of a `[32]byte` parameter cannot be read from the delegate TYPE (see the file
    /// header), so the converter stamps it on the parameter as <see cref="GoArrayDimsAttribute"/>
    /// and this reads it back off the delegate's target method. <c>Delegate.Method</c> resolves to
    /// the real declaration for every shape go2cs emits — a declared func used as a method group, a
    /// non-capturing lambda, a capturing lambda's display-class method, and a natural-typed lambda —
    /// so one read covers them all.
    /// </para>
    /// <para>
    /// The arity guard is what keeps it honest. A delegate whose target method's parameter list does
    /// not line up one-for-one with <c>Invoke</c>'s — an OPEN instance delegate carries the receiver
    /// as an extra leading parameter, and the bridge's own method values are expression-compiled
    /// closures with no attributes at all — is answered <c>null</c> rather than mis-indexed. That is
    /// the r39d rule in its usual form: a descriptor field that cannot be read truthfully stays
    /// unpopulated, and a dims-less array descriptor is a state the bridge already handles.
    /// </para>
    /// </remarks>
    public static nint[]?[]? FuncParamDims(object? funcValue)
    {
        if (funcValue is not Delegate d || GoFuncPair.Underlying(d).Method is not { } method)
            return null;

        ParameterInfo[] declared = method.GetParameters();

        if (declared.Length == 0 || d.GetType().GetMethod("Invoke") is not { } invoke ||
            invoke.GetParameters().Length != declared.Length)
        {
            return null;
        }

        return recordedParamDims(method);
    }

    /// <summary>
    /// The per-parameter Go array dimensions of the <paramref name="index"/>'th method of
    /// <paramref name="t"/>'s method set — the same cargo <see cref="FuncParamDims"/> reads for a
    /// func value, for the func type <c>reflect.Type.Method(i).Type</c> reports.
    /// </summary>
    /// <remarks>
    /// A method needs its own reader because its func type is built from the method TABLE
    /// (<see cref="GoMethodFuncType"/> over the <c>MethodInfo</c>'s parameters) and never passes
    /// through a delegate instance, so the delegate route above has nothing to read. No arity guard
    /// is owed here for the same reason: the delegate type is synthesized FROM this parameter list,
    /// receiver included, so the indices line up with <c>In(i)</c> by construction — which is Go's
    /// own shape for a method type, receiver first.
    /// </remarks>
    public static nint[]?[]? MethodParamDims(Type? t, int index)
    {
        return recordedParamDims(MethodAt(t, index).Method);
    }

    private static nint[]?[]? recordedParamDims(MethodInfo method)
    {
        MethodInfo recorded = recordedMethod(method);
        nint[]?[]? dims = paramDims(recorded, recorded.GetParameters());

        return dims is null || recorded == method ? dims : alignToEnd(dims, method.GetParameters().Length);
    }

    private static GoSigDims? recordedParamSigs(MethodInfo method)
    {
        MethodInfo recorded = recordedMethod(method);
        GoSigDims? sig = paramSigs(recorded, recorded.GetParameters());

        return sig?.NestedIns is null || recorded == method
            ? sig
            : new GoSigDims(null, sig.Outs, alignToEnd(sig.NestedIns, method.GetParameters().Length), sig.NestedOuts);
    }

    private static readonly ConcurrentDictionary<MethodInfo, MethodInfo> s_recordedMethods = new();

    // The Go method whose records describe `method`: itself, except for a forwarder, which has none: go2cs-gen's of a
    // method an embedded field promotes, which the field's type declares, and the lambda the converter writes for a method
    // expression with no static form to name (`I.M`, `(*Svc).Grid` promoted from another package).
    private static MethodInfo recordedMethod(MethodInfo method) => s_recordedMethods.GetOrAdd(method, static method =>
    {
        ParameterInfo[] declared = method.GetParameters();

        if (declared is not [{ ParameterType: var receiver }, ..] || paramDims(method, declared) is not null || paramSigs(method, declared) is not null)
            return method;

        string name;

        if (method.GetCustomAttribute<GoWrapperAttribute>() is { } wrapper)
            name = wrapper.GoName[(wrapper.GoName.LastIndexOf('.') + 1)..];
        else if (method.IsStatic && method.IsDefined(typeof(ExtensionAttribute), false))
            name = golib.TypeExtensions.ProjectGoMethodName(method);
        else
            return method;

        golib.TypeExtensions.ResolveReceiverElement(receiver.IsByRef ? receiver.GetElementType()! : receiver, out Type element, out _);

        return declaredMethod(element, name) ?? method;
    });

    // The method a promoted method's forwarder stands for, or `method` itself. An instantiation keeps its own identity.
    internal static MethodInfo PromotedMethod(MethodInfo method) =>
        recordedMethod(method) is { ContainsGenericParameters: false } recorded ? recorded : method;

    // The method Go's selector rule finds for `name` on `element`: its own, else the shallowest of its embedded fields'.
    private static MethodInfo? declaredMethod(Type element, string name)
    {
        List<Type> level = [element];
        HashSet<Type> seen = [element];

        while (level.Count > 0)
        {
            List<Type> next = [];

            foreach (Type type in level)
            {
                if (ownMethod(type, name) is { } own)
                    return own;

                if (KindOf(type) != Struct)
                    continue;

                foreach (GoFieldInfo field in GoFields(type))
                {
                    if (!field.Embedded)
                        continue;

                    golib.TypeExtensions.ResolveReceiverElement(field.Type, out Type embedded, out _);

                    if (seen.Add(embedded))
                        next.Add(embedded);
                }
            }

            level = next;
        }

        return null;
    }

    // The method `type` declares itself under the Go name, or null where it has none or promotes it.
    private static MethodInfo? ownMethod(Type type, string name)
    {
        if (type.IsInterface)
            return golib.TypeExtensions.GetGoInterfaceMethodEntries(type).FirstOrDefault(entry => entry.GoName == name).Emitted;

        MethodInfo? own = null;

        foreach (MethodInfo candidate in golib.TypeExtensions.GetGoMethodSetCandidates(type, true))
        {
            if (golib.TypeExtensions.ProjectGoMethodName(candidate) != name)
                continue;

            // A method an embedded INTERFACE promotes has no mark: ImplementGenerator writes it in a class of its own.
            if (candidate.IsDefined(typeof(GoPromotedAttribute), false) || candidate.DeclaringType!.Name.EndsWith($"{TempVarMarker}promoted", StringComparison.Ordinal))
                return null;

            own ??= candidate;
        }

        return own;
    }

    // The entries of `slots`, one method's parameters, for a form of the method with `count` of them: an interface's
    // method has no receiver and its forwarder has one, whose entry is empty.
    private static T[] alignToEnd<T>(T[] slots, int count)
    {
        if (slots.Length == count)
            return slots;

        T[] aligned = new T[count];
        int common = Math.Min(slots.Length, count);
        System.Array.Copy(slots, slots.Length - common, aligned, count - common, common);
        return aligned;
    }

    // A parameter's dims: its own [GoArrayDims] (a lambda's or a local function's, and hand-written code), or
    // the [GoParamDims] record go2cs-gen wrote on the declaring type from the converter's `/*[N]*/` comment.
    private static nint[]?[]? paramDims(MethodInfo method, ParameterInfo[] declared)
    {
        nint[]?[]? dims = null;
        long[]?[]? recorded = method.DeclaringType is { } declaring && ParamDimsRecords(declaring).TryGetValue(RecordedMethod(method), out long[]?[]? found) ? found : null;

        for (int i = 0; i < declared.Length; i++)
        {
            long[]? stamped = declared[i].GetCustomAttributes(typeof(GoArrayDimsAttribute), false) is [GoArrayDimsAttribute { Dims.Length: > 0 } attribute]
                ? attribute.Dims
                : recorded?[i];

            if (stamped is null)
                continue;

            dims ??= new nint[]?[declared.Length];
            dims[i] = toNintDims(stamped);
        }

        return dims;
    }

    /// <summary>
    /// The signature dims of a converted func VALUE's func-typed parameters (<see cref="GoSigDims"/>, the nested half of
    /// its signature), or null when none is carried — read off the delegate's target method under the arity guard
    /// <see cref="FuncParamDims"/> applies.
    /// </summary>
    /// <remarks>
    /// <c>func(f func([2]uintptr, M) [2]uintptr)</c>: <see cref="FuncParamDims"/> answers nothing for <c>f</c>, whose
    /// type is a delegate, so <c>reflect.TypeOf(fn).In(0).In(0)</c> was a dims-less array. The converter states
    /// <c>f</c>'s signature on the parameter and this hands it to the descriptor.
    /// </remarks>
    public static GoSigDims? FuncSigDims(object? funcValue)
    {
        if (funcValue is not Delegate d || GoFuncPair.Underlying(d).Method is not { } method)
            return null;

        ParameterInfo[] declared = method.GetParameters();

        // No zero-parameter early-out here, unlike FuncParamDims: a func with no parameters can still have array results
        // (`func retArr() [4]int32`).
        if (d.GetType().GetMethod("Invoke") is not { } invoke || invoke.GetParameters().Length != declared.Length)
            return null;

        return recordedParamSigs(method);
    }

    /// <summary>
    /// The signature dims of the func-typed parameters of the <paramref name="index"/>'th method of
    /// <paramref name="t"/>'s method set: <see cref="FuncSigDims"/> for the func type <c>Method(i).Type</c> reports.
    /// </summary>
    public static GoSigDims? MethodSigDims(Type? t, int index)
    {
        return recordedParamSigs(MethodAt(t, index).Method);
    }

    // A method's signature dims, its parameters' and its own results', depend on the method alone, and abi.TypeOf asks on
    // every TypeOf of a func value (Method(i).Type on every call too), so the answer is cached per method: the walk below
    // runs once per key.
    private static readonly ConcurrentDictionary<MethodInfo, GoSigDims?> s_paramSigs = new();

    // A parameter's nested signature: its own [GoSigDims] (a lambda's or a local function's), or the
    // [GoParamSigDims] record go2cs-gen wrote on the declaring type from the converter's `/*func(...)*/` comment. The
    // method's own results the same way: [return: GoSigDims("func()(...)")] on a lambda or local function, or the record
    // at position -1 from a declaration's result comments; only the out half of that text is read.
    private static GoSigDims? paramSigs(MethodInfo method, ParameterInfo[] declared) =>
        s_paramSigs.GetOrAdd(method, static (method, declared) => readParamSigs(method, declared), declared);

    private static GoSigDims? readParamSigs(MethodInfo method, ParameterInfo[] declared)
    {
        GoSigDims?[]? nested = null;
        string?[]? recorded = method.DeclaringType is { } declaring && ParamSigDimsRecords(declaring).TryGetValue(RecordedMethod(method), out string?[]? found) ? found : null;
        string? resultText = method.ReturnParameter.GetCustomAttributes(typeof(GoSigDimsAttribute), false) is [GoSigDimsAttribute returned]
            ? returned.Signature
            : recorded is not null && recorded.Length > declared.Length ? recorded[declared.Length] : null;
        GoSigDims? results = resultText is null ? null : GoSigDims.Parse(resultText);

        for (int i = 0; i < declared.Length; i++)
        {
            string? text = declared[i].GetCustomAttributes(typeof(GoSigDimsAttribute), false) is [GoSigDimsAttribute attribute]
                ? attribute.Signature
                : recorded?[i];

            if (text is null)
                continue;

            nested ??= new GoSigDims?[declared.Length];
            nested[i] = GoSigDims.Parse(text);
        }

        return nested is null && results is null ? null : new GoSigDims(null, results?.Outs, nested, results?.NestedOuts);
    }

    // -------- func signature channel directions ([GoSigChanDir], NEW-1b) --------

    private static readonly ConcurrentDictionary<Type, GoSigChanDirAttribute[]> s_sigChanDirs = new();

    /// <summary>
    /// The channel direction of each Go parameter and result of a converted func VALUE, or nulls when
    /// nothing is carried — the direction twin of <see cref="FuncParamDims"/>, read off the delegate's
    /// target method under the same arity guard.
    /// </summary>
    /// <remarks>
    /// A delegate REBOUND over another delegate's <c>Invoke</c> (the named↔unnamed func marshalling,
    /// <c>Delegate.CreateDelegate(dst, src, src.Invoke)</c>) targets <c>Invoke</c>, which carries
    /// nothing; the chase follows it to the method the inner delegate wraps.
    /// </remarks>
    public static (GoChanDir[]? ins, GoChanDir[]? outs) FuncChanDirs(object? funcValue)
    {
        if (funcValue is not Delegate outer || outer.GetType().GetMethod("Invoke") is not { } invoke)
            return (null, null);

        Delegate current = GoFuncPair.Underlying(outer);

        MethodInfo method = current.Method;

        if (method.GetParameters().Length != invoke.GetParameters().Length)
            return (null, null);

        return MethodSigChanDirs(method);
    }

    /// <summary>
    /// The channel direction of each parameter the func value <paramref name="func"/> is called with, a method's that is
    /// bound to its receiver too: <see cref="GoChanDir.Both"/> for one that takes no direction. Null when they are not
    /// known, as of a func literal, which has no record.
    /// </summary>
    public static GoChanDir[]? CalleeChanDirs(Delegate func)
    {
        Delegate callee = GoFuncPair.Underlying(func);
        MethodInfo method = s_boundMethods.TryGetValue(callee, out MethodInfo? bound) ? bound : callee.Method;
        MethodInfo recorded = recordedMethod(method);
        GoChanDir[]? dirs = MethodSigChanDirs(method).ins ?? MethodSigChanDirs(recorded).ins;

        // A declared func or method, and an interface's, has a record when one of its channels has a direction. The class of
        // a package is static; a lambda's, and an adapter's, is not.
        if (dirs is null && recorded.DeclaringType is not ({ IsAbstract: true, IsSealed: true } or { IsInterface: true }) ||
            func.GetType().GetMethod("Invoke") is not { } invoke)
        {
            return null;
        }

        GoChanDir[] known = new GoChanDir[invoke.GetParameters().Length];

        if (dirs is not null)
            alignToEnd(dirs, known.Length).CopyTo(known, 0);

        for (int i = 0; i < known.Length; i++)
        {
            if (known[i] == GoChanDir.Unstamped)
                known[i] = GoChanDir.Both;
        }

        return known;
    }

    /// <summary>
    /// Whether the func <paramref name="funcValue"/> takes or gives channels by itself and is a declared one, whose record has each
    /// direction: a func without one has two-way channels. A func literal has no record.
    /// </summary>
    public static bool SaysItsChanDirs(object? funcValue)
    {
        if (funcValue is not Delegate func)
            return false;

        Delegate callee = GoFuncPair.Underlying(func);

        return SaysItsChanDirs(s_boundMethods.TryGetValue(callee, out MethodInfo? bound) ? bound : callee.Method);
    }

    /// <summary><see cref="SaysItsChanDirs(object)"/> of a method.</summary>
    public static bool SaysItsChanDirs(MethodInfo? method) => method is not null && s_saysChanDirs.GetOrAdd(method, static one =>
    {
        static bool isChannel(Type type) => type.IsGenericType && (type.GetGenericTypeDefinition() == typeof(channel<>) ||
            type.IsAssignableTo(typeof(ITuple)) && System.Array.Exists(type.GetGenericArguments(), isChannel));

        return recordedMethod(one).DeclaringType is { IsAbstract: true, IsSealed: true } or { IsInterface: true } &&
            (isChannel(one.ReturnType) || System.Array.Exists(one.GetParameters(), static parameter => isChannel(parameter.ParameterType)));
    });

    /// <summary><see cref="SaysItsChanDirs(object)"/> of the <paramref name="index"/>'th method of <paramref name="t"/>'s method set.</summary>
    public static bool MethodSaysItsChanDirs(Type? t, int index) => SaysItsChanDirs(MethodAt(t, index).Method);

    private static readonly ConcurrentDictionary<MethodInfo, bool> s_saysChanDirs = new();

    /// <summary>
    /// The channel directions of the <paramref name="index"/>'th method of <paramref name="t"/>'s method
    /// set — <see cref="FuncChanDirs"/> for the func type <c>reflect.Type.Method(i).Type</c> reports, which
    /// is built from the method table (receiver included, so indices are <c>In(i)</c>'s).
    /// </summary>
    public static (GoChanDir[]? ins, GoChanDir[]? outs) MethodChanDirs(Type? t, int index)
    {
        return MethodSigChanDirs(MethodAt(t, index).Method);
    }

    /// <summary>
    /// Reads the <see cref="GoSigChanDirAttribute"/> go2cs-gen generated for <paramref name="method"/> on
    /// its declaring type, matched by name and parameter types (a <c>ref</c> parameter by its element
    /// type). Nulls when there is none, or when it stamps no direction.
    /// </summary>
    /// <remarks>
    /// An entry that disagrees with the method it names — a parameter or result count that differs, or a
    /// direction stamped on a position that is not a <c>channel&lt;T&gt;</c> — is refused BY NAME: the
    /// stamp decides only when it can describe the signature it claims, and a mismatch means the marker
    /// the generator read and the signature the compiler built have drifted apart.
    /// </remarks>
    public static (GoChanDir[]? ins, GoChanDir[]? outs) MethodSigChanDirs(MethodInfo? method)
    {
        if (method?.DeclaringType is not { } declaring)
            return (null, null);

        GoSigChanDirAttribute[] entries = s_sigChanDirs.GetOrAdd(declaring,
            static type => (GoSigChanDirAttribute[])type.GetCustomAttributes(typeof(GoSigChanDirAttribute), false));

        if (entries.Length == 0)
            return (null, null);

        ParameterInfo[] parameters = method.GetParameters();

        foreach (GoSigChanDirAttribute entry in entries)
        {
            if (!SignatureMatches(method, entry.Method, entry.ParameterTypes, entry.Receiver))
                continue;

            Type returnType = method.ReturnType;
            Type[] results = returnType == typeof(void) ? Type.EmptyTypes : IsValueTuple(returnType) ? FlattenValueTuple(returnType) : [returnType];

            if (entry.ParameterDirs.Length != parameters.Length || entry.ResultDirs.Length != results.Length)
            {
                throw new InvalidOperationException(
                    $"go2cs: [GoSigChanDir] for {declaring.FullName}.{method.Name} stamps {entry.ParameterDirs.Length} parameter and " +
                    $"{entry.ResultDirs.Length} result directions for a signature with {parameters.Length} parameters and {results.Length} results");
            }

            for (int i = 0; i < parameters.Length; i++)
            {
                Type parameterType = parameters[i].ParameterType;

                if (parameterType.IsByRef)
                    parameterType = parameterType.GetElementType()!;

                refuseNonChannelStamp(declaring, method.Name, "parameter", i, entry.ParameterDirs[i], parameterType);
            }

            for (int i = 0; i < results.Length; i++)
                refuseNonChannelStamp(declaring, method.Name, "result", i, entry.ResultDirs[i], results[i]);

            return (anyStamped(entry.ParameterDirs) ? entry.ParameterDirs : null, anyStamped(entry.ResultDirs) ? entry.ResultDirs : null);
        }

        return (null, null);
    }

    /// <summary>
    /// Whether two methods of one C# signature can have one Go signature. C#'s <c>array&lt;T&gt;</c> has no length and its
    /// <c>channel&lt;T&gt;</c> no direction, which each method states in its records: <c>M([3]int)</c> is not
    /// <c>M([4]int)</c>, nor <c>M(chan int)</c> <c>M(chan&lt;- int)</c>. A length that one of the two does not state, as in
    /// the method of a generic interface, is no difference.
    /// </summary>
    internal static bool SignatureRecordsAgree(MethodInfo one, MethodInfo other)
    {
        ParameterInfo[] parameters = one.GetParameters(), others = other.GetParameters();

        if (paramDims(one, parameters) is { } dims && paramDims(other, others) is { } otherDims)
        {
            for (int i = 0; i < dims.Length; i++)
            {
                if (dims[i] is { } left && otherDims[i] is { } right && !left.SequenceEqual(right))
                    return false;
            }
        }

        if (paramSigs(one, parameters) is { } sig && paramSigs(other, others) is { } otherSig && sig.Text != otherSig.Text)
            return false;

        (GoChanDir[]? ins, GoChanDir[]? outs) = MethodSigChanDirs(one);
        (GoChanDir[]? otherIns, GoChanDir[]? otherOuts) = MethodSigChanDirs(other);

        return (ins ?? []).SequenceEqual(otherIns ?? []) && (outs ?? []).SequenceEqual(otherOuts ?? []);
    }

    private static void refuseNonChannelStamp(Type declaring, string method, string position, int index, GoChanDir dir, Type type)
    {
        if (dir == GoChanDir.Unstamped || type.IsGenericType && type.GetGenericTypeDefinition() == typeof(channel<>))
            return;

        throw new InvalidOperationException(
            $"go2cs: [GoSigChanDir] for {declaring.FullName}.{method} stamps {dir} on {position} {index}, whose type {type.FullName} is not a channel");
    }

    private static bool anyStamped(GoChanDir[] dirs)
    {
        foreach (GoChanDir dir in dirs)
        {
            if (dir != GoChanDir.Unstamped)
                return true;
        }

        return false;
    }
}
