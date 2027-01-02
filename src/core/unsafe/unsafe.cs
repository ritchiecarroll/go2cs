// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - the package and declaration doc comments: DERIVED FROM src/unsafe/unsafe.go, Go 1.26.11, funcs Sizeof, Offsetof,
//   Alignof, Add, Slice, SliceData, String, StringData. Go's doc comments verbatim.
// - Sizeof, Offsetof, Alignof, Add, Slice, SliceData, String, StringData: bodies for the bodyless Go declarations of
//   the same names in src/unsafe/unsafe.go. Original go2cs code.
// - the Pointer type and the rest of go2cs's unsafe surface: original go2cs code.

/*
Package unsafe contains operations that step around the type safety of Go programs.

Packages that import unsafe may be non-portable and are not protected by the
Go 1 compatibility guidelines.
*/

using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.InteropServices;
using System.Runtime.CompilerServices;
using go.golib;
using go;

[module: GoManualConversion]

#pragma warning disable CS8500 // This takes the address of, gets the size of, or declares a pointer to a managed type
#pragma warning disable IL2070
#pragma warning disable IL2072

namespace go;

/// <summary>
/// The unsafe package contains operations that step around the type safety of Go programs.
/// Note that the operations in this package are not type safe and can lead to undefined behavior.
/// In the case of C# operations, the return values will be in context of the C# type system,
/// not Go. Any Go code that has been converted to C# and is dependent on memory layout of Go
/// types will certainly not work as expected and could cause unexpected behavior.
/// </summary>
unsafe partial class unsafe_package  {

// ArbitraryType is here for the purposes of documentation only and is not actually
// part of the unsafe package. It represents the type of an arbitrary Go expression.
[GoType("num:nint")] partial struct ArbitraryType;

// IntegerType is here for the purposes of documentation only and is not actually
// part of the unsafe package. It represents any arbitrary integer type.
[GoType("num:nint")] partial struct IntegerType;

// Pointer represents a pointer to an arbitrary type. There are four special operations
// available for type Pointer that are not available for other types:
//   - A pointer value of any type can be converted to a Pointer.
//   - A Pointer can be converted to a pointer value of any type.
//   - A uintptr can be converted to a Pointer.
//   - A Pointer can be converted to a uintptr.
//
// Pointer therefore allows a program to defeat the type system and read and write
// arbitrary memory. It should be used with extreme care.
//
// The following patterns involving Pointer are valid.
// Code not using these patterns is likely to be invalid today
// or to become invalid in the future.
// Even the valid patterns below come with important caveats.
//
// Running "go vet" can help find uses of Pointer that do not conform to these patterns,
// but silence from "go vet" is not a guarantee that the code is valid.
//
// (1) Conversion of a *T1 to Pointer to *T2.
//
// Provided that T2 is no larger than T1 and that the two share an equivalent
// memory layout, this conversion allows reinterpreting data of one type as
// data of another type. An example is the implementation of
// math.Float64bits:
//
//	func Float64bits(f float64) uint64 {
//		return *(*uint64)(unsafe.Pointer(&f))
//	}
//
// (2) Conversion of a Pointer to a uintptr (but not back to Pointer).
//
// Converting a Pointer to a uintptr produces the memory address of the value
// pointed at, as an integer. The usual use for such a uintptr is to print it.
//
// Conversion of a uintptr back to Pointer is not valid in general.
//
// A uintptr is an integer, not a reference.
// Converting a Pointer to a uintptr creates an integer value
// with no pointer semantics.
// Even if a uintptr holds the address of some object,
// the garbage collector will not update that uintptr's value
// if the object moves, nor will that uintptr keep the object
// from being reclaimed.
//
// The remaining patterns enumerate the only valid conversions
// from uintptr to Pointer.
//
// (3) Conversion of a Pointer to a uintptr and back, with arithmetic.
//
// If p points into an allocated object, it can be advanced through the object
// by conversion to uintptr, addition of an offset, and conversion back to Pointer.
//
//	p = unsafe.Pointer(uintptr(p) + offset)
//
// The most common use of this pattern is to access fields in a struct
// or elements of an array:
//
//	// equivalent to f := unsafe.Pointer(&s.f)
//	f := unsafe.Pointer(uintptr(unsafe.Pointer(&s)) + unsafe.Offsetof(s.f))
//
//	// equivalent to e := unsafe.Pointer(&x[i])
//	e := unsafe.Pointer(uintptr(unsafe.Pointer(&x[0])) + i*unsafe.Sizeof(x[0]))
//
// It is valid both to add and to subtract offsets from a pointer in this way.
// It is also valid to use &^ to round pointers, usually for alignment.
// In all cases, the result must continue to point into the original allocated object.
//
// Unlike in C, it is not valid to advance a pointer just beyond the end of
// its original allocation:
//
//	// INVALID: end points outside allocated space.
//	var s thing
//	end = unsafe.Pointer(uintptr(unsafe.Pointer(&s)) + unsafe.Sizeof(s))
//
//	// INVALID: end points outside allocated space.
//	b := make([]byte, n)
//	end = unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(n))
//
// Note that both conversions must appear in the same expression, with only
// the intervening arithmetic between them:
//
//	// INVALID: uintptr cannot be stored in variable
//	// before conversion back to Pointer.
//	u := uintptr(p)
//	p = unsafe.Pointer(u + offset)
//
// Note that the pointer must point into an allocated object, so it may not be nil.
//
//	// INVALID: conversion of nil pointer
//	u := unsafe.Pointer(nil)
//	p := unsafe.Pointer(uintptr(u) + offset)
//
// (4) Conversion of a Pointer to a uintptr when calling functions like [syscall.Syscall].
//
// The Syscall functions in package syscall pass their uintptr arguments directly
// to the operating system, which then may, depending on the details of the call,
// reinterpret some of them as pointers.
// That is, the system call implementation is implicitly converting certain arguments
// back from uintptr to pointer.
//
// If a pointer argument must be converted to uintptr for use as an argument,
// that conversion must appear in the call expression itself:
//
//	syscall.Syscall(SYS_READ, uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(n))
//
// The compiler handles a Pointer converted to a uintptr in the argument list of
// a call to a function implemented in assembly by arranging that the referenced
// allocated object, if any, is retained and not moved until the call completes,
// even though from the types alone it would appear that the object is no longer
// needed during the call.
//
// For the compiler to recognize this pattern,
// the conversion must appear in the argument list:
//
//	// INVALID: uintptr cannot be stored in variable
//	// before implicit conversion back to Pointer during system call.
//	u := uintptr(unsafe.Pointer(p))
//	syscall.Syscall(SYS_READ, uintptr(fd), u, uintptr(n))
//
// (5) Conversion of the result of [reflect.Value.Pointer] or [reflect.Value.UnsafeAddr]
// from uintptr to Pointer.
//
// Package reflect's Value methods named Pointer and UnsafeAddr return type uintptr
// instead of unsafe.Pointer to keep callers from changing the result to an arbitrary
// type without first importing "unsafe". However, this means that the result is
// fragile and must be converted to Pointer immediately after making the call,
// in the same expression:
//
//	p := (*int)(unsafe.Pointer(reflect.ValueOf(new(int)).Pointer()))
//
// As in the cases above, it is invalid to store the result before the conversion:
//
//	// INVALID: uintptr cannot be stored in variable
//	// before conversion back to Pointer.
//	u := reflect.ValueOf(new(int)).Pointer()
//	p := (*int)(unsafe.Pointer(u))
//
// (6) Conversion of a [reflect.SliceHeader] or [reflect.StringHeader] Data field to or from Pointer.
//
// As in the previous case, the reflect data structures SliceHeader and StringHeader
// declare the field Data as a uintptr to keep callers from changing the result to
// an arbitrary type without first importing "unsafe". However, this means that
// SliceHeader and StringHeader are only valid when interpreting the content
// of an actual slice or string value.
//
//	var s string
//	hdr := (*reflect.StringHeader)(unsafe.Pointer(&s)) // case 1
//	hdr.Data = uintptr(unsafe.Pointer(p))              // case 6 (this case)
//	hdr.Len = n
//
// In this usage hdr.Data is really an alternate way to refer to the underlying
// pointer in the string header, not a uintptr variable itself.
//
// In general, [reflect.SliceHeader] and [reflect.StringHeader] should be used
// only as *reflect.SliceHeader and *reflect.StringHeader pointing at actual
// slices or strings, never as plain structs.
// A program should not declare or allocate variables of these struct types.
//
//	// INVALID: a directly-declared header will not hold Data as a reference.
//	var hdr reflect.StringHeader
//	hdr.Data = uintptr(unsafe.Pointer(p))
//	hdr.Len = n
//	s := *(*string)(unsafe.Pointer(&hdr)) // p possibly already lost
// Registers unsafe.Pointer's canonical nil with golib's type-parameter typed-nil boundary
// (TypedNilOfExtensions.OrTypedNilOf), which cannot name this package's type.
internal static class PointerTypedNilRegistration {
    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void Register() => TypedNilOfExtensions.UnsafePointerNil = Pointer.Nil;
}

// Registers the unsafe.Pointer over a C address that golib's value decode of a C struct mints for a word of C memory
// (CgoPointerWords.DecodeWord; docs/phase4/DESIGN-array-pointer-doors.md 23.8), as LoadWord mints it for the same word.
internal static class PointerOfWordRegistration {
    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void Register() => CgoPointerWords.UnsafePointerOfWord = static word => new Pointer((uintptr)word);
}

// Registers the one instantiation of golib's interface-words view that can apply, an interface variable read as
// [2]unsafe.Pointer (go-toml's MakeTypeID; ж.InterfaceWordsBox.cs), with this package's FromInterfaceWord as the factory of
// each word. golib cannot name array<Pointer>, and naming the box from its generic number conversion built it for every
// pointee type under Native AOT (COORD 20261212T174306Z).
internal static class InterfaceWordsRegistration {
    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void Register() => InterfaceWordsBox<array<Pointer>>.Register(static box => Pointer.FromInterfaceWord(box));
}

// The word of a pointer, for golib's view of a []*T as a slice of words (PointerWordViews.cs).
internal static class PointerWordsRegistration {
    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void Register() => PointerWords.Register(static pointer => Pointer.FromInterfaceWord(pointer));
}

public class Pointer : StandardBox<uintptr>, IUnsafePointer {
    // The ZERO address IS the nil pointer: Go's `unsafe.Pointer(uintptr(0)) == nil` holds, and
    // every uintptr round-trip of a nil pointer lands here (the converter bridges an
    // unsafe.Pointer-valued call through uintptr because unsafe lives in its own assembly and can
    // carry no implicit conversion on the core pointer class). Marking the box nil while still
    // holding the address keeps that round-trip EXACT in both directions. Without it a reloaded
    // nil pointer came back non-nil, and sync's poolDequeue read every empty ring slot as
    // occupied — pushHead returned false forever and TestPoolDequeue/TestPoolChain spun.
    // `in`: for a non-`in` argument C# prefers a by-value candidate over an `in` one, which is what
    // lets a BOX argument bind the retaining constructor below while an explicit uintptr still binds
    // here -- a plain by-value pair is ambiguous (CS0121), a reference conversion to the interface
    // and a user-defined conversion to uintptr ranking as equal targets.
    public Pointer(in uintptr value) : base(value, value == 0)
    {
    }

    public Pointer(NilType _) : base(nil)
    {
    }

    /// <summary>
    /// The canonical TYPED nil unsafe.Pointer -- what <c>any(unsafe.Pointer(nil))</c> holds.
    /// </summary>
    /// <remarks>
    /// Go's nil unsafe.Pointer inside an interface is a VALUE with a dynamic type: the interface is
    /// non-nil, <c>%T</c> prints <c>unsafe.Pointer</c> and <c>reflect.ValueOf</c> answers a valid
    /// UnsafePointer-kind Value. This class renders its nil as a C# <c>null</c> reference, which boxes
    /// as nothing, so the converter substitutes this instance at the empty-interface boundary through
    /// <see cref="OrTypedNil"/> (the typed-nil boundary's third arm, beside the pointer and func arms).
    /// ONE instance, so two typed nils compare reference-equal wherever the comparison is an untyped
    /// object compare -- the same doctrine as <c>ж&lt;T&gt;.NilBox</c>.
    /// </remarks>
    public static readonly Pointer Nil = new(nil);

    /// <summary>
    /// The pointer itself, or <see cref="Nil"/> for a null reference -- the converter's
    /// <c>TypedNilUnsafePointerAccessor</c>. A STATIC method rather than an extension: golib's
    /// <c>OrTypedNil</c> extension binds <c>ж&lt;uintptr&gt;</c> and would answer that type's nil box,
    /// a different dynamic type.
    /// </summary>
    public static Pointer OrTypedNil(Pointer? pointer) => pointer ?? Nil;

    // The mint the converter emits for `unsafe.Pointer(p)` over a managed Go pointer (`new
    // @unsafe.Pointer(p)`): the number is the box's stable address exactly as the uintptr overload
    // minted it. Identity (Equals/GetHashCode) holds for every pointee -- including one that carries
    // managed references and so has no pinnable storage, whose registered address can never validate
    // on read (the *bytes.Buffer of reflect's TestImplicitMapConversion) -- through the ORDER TOKEN
    // captured here, which two mints from one box share; it does NOT need the box retained, and the
    // paragraph below says what happened when this constructor briefly kept one. Overload resolution
    // prefers this constructor for any box argument (a reference conversion to the interface beats
    // the user-defined uintptr one); an explicit uintptr or void* argument still takes its own path,
    // numbers unchanged.
    // This constructor takes the ADDRESS from the box and RETAINS NOTHING, and the second half is as
    // load-bearing as the first. It is an exact match for `new @unsafe.Pointer(box)`, so it captures
    // every bare mint that previously bound the implicit `ж<T> -> uintptr` conversion -- and the bare
    // mint's contract is that it retains nothing (PointerMintRetentionTests' positive control; the
    // RETAINING door is `FromPinnedBox`, which the converter emits and which the syscall pin fix
    // depends on). Increment E3 root 4 passed the box here to give referent identity something to
    // compare for a pointee nothing pins; the root-4 AMENDMENT made identity the ORDER TOKEN instead,
    // which two mints from one box share whether or not either retains it, so the reason expired with
    // that commit and the argument is `null`. Measured one-axis, both directions: with the box the
    // control fails and with null it passes, while the ReflectValueSingles identity rows are
    // byte-identical to `go run` either way.
    //
    // What the constructor still earns its place for: a WRAPPER box reaches its address through
    // StableAddress (the plain `(uintptr)` conversion is not defined on a generated named-pointer
    // wrapper), and a structurally nil box mints the zero address rather than pinning anything.
    //
    // ⚠ EXCEPT A TOKEN (COORD ruling 2026-09-22). When the number minted is an ORDER TOKEN -- a pointee
    // with no address at all, which since that ruling includes an element of a reference-bearing
    // array ([]*int, []string) -- the number cannot recover its box except through the WEAK token
    // registry, so a bare mint whose box the minting frame drops leaves a token that resolves to
    // nothing. Go's unsafe.Pointer keeps its referent alive; for a token the only faithful way is to
    // carry the box. A real address (pinned or native) still retains nothing, so the positive
    // control above (a pinnable StandardBox<long>) is unmoved: its number is an address, not a token.
    public Pointer(INilPointer box) : this(box, box is null || box.IsNilPointer ? 0 : box.StableAddress())
    {
    }

    private Pointer(INilPointer? box, nuint number) : this((uintptr)number, ManagedPointerTokens.IsTaggedToken(number) ? box : null)
    {
    }

    // ---- referent retention (I5: the bare-unsafe.Pointer store/load-through seam) ----
    //
    // The mint for `unsafe.Pointer(&x)` flattens a managed pointer to its numeric address, and for
    // storage the collector may move, that number alone can neither keep the alias nor recover it —
    // which is how StorepNoWB lost its writes (the I5 ruling: the store landed in the argument
    // box's own uintptr slot, never the memory it names). The NativeBox §4 retention pattern
    // applied here closes that: a Pointer minted FROM a managed box CARRIES the box, so the
    // bare-unsafe.Pointer atomic primitives — the only surface that must WRITE or READ through a
    // bare Pointer — recover the referent and reach the very slot the pointer names. Retention
    // pins nothing and roots only what the minting frame already rooted, exactly
    // NativeBox.m_retainedSource's contract.
    private readonly object? m_retainedSource;

    private Pointer(uintptr value, object? retainedSource) : this(value)
    {
        m_retainedSource = retainedSource;
    }

    /// <summary>
    /// The managed box this pointer was minted from, when there is one — the recovery surface for
    /// the bare-<c>unsafe.Pointer</c> primitives (<see cref="StoreThrough"/>/<see cref="LoadThrough"/>).
    /// Null for numeric and native mints.
    /// </summary>
    public object? RetainedSource => m_retainedSource;

    nuint IUnsafePointer.WordNumber => ((uintptr)this).Value;

    // An unsafe.Pointer's VALUE is the address itself (a real pinned/native address), so its
    // pointer-order token is that address — Go's Value.Pointer() ordering (internal/fmtsort's
    // unsafe.Pointer map-key ordering) reads through unchanged: same-array element addresses
    // ascend by element exactly as in Go.
    //
    // Every IsNull in this class is the STRUCTURAL nil question despite its name: the pointee type
    // is `uintptr`, a value type, so ж<uintptr>'s value-peeking arm can never fire and IsNull is
    // exactly IsNilPointer here (see ж<T>.IsNull). Marking the box nil while it still HOLDS the zero
    // address is what makes the uintptr round-trip of a nil pointer exact — the ctor above.
    public override nuint PointerOrderToken => IsNull ? 0 : Value.Value;

    // ...and because the VALUE is the address, IDENTITY is the address too. That is Go's rule for
    // this one type and it is the reason both members below exist: `ж<T>` compares and hashes a
    // heap box BY REFERENCE (the box IS the storage it names, so two boxes are two addresses),
    // which is right for every other pointer and wrong for exactly this one — an unsafe.Pointer
    // CARRIES an address rather than being one, and the converter mints a fresh box on every
    // `uintptr → unsafe.Pointer` conversion (875 emitted call sites). Two boxes over one address
    // are therefore ONE Go pointer, and reference identity called them different.
    //
    // The measured consumer is any unsafe.Pointer used as a MAP KEY, which is how Go's own
    // cycle detectors are written: encoding/json's encoder stores `e.ptrSeen[v.UnsafePointer()]`
    // and looks it up again on the next level down, so with per-box identity it never found the
    // entry it had just written, no cycle was ever detected, and marshalling a self-referential
    // map or slice recursed until the process died of stack exhaustion instead of returning Go's
    // `UnsupportedValueError: encountered a cycle`. Both members answer through
    // PointerOrderToken, so equality, hashing and ordering are one fact about the address rather
    // than three that can drift apart — and a nil pointer, whichever of its two representations,
    // tokens 0 and so equals and hashes with the other.
    // Overriding the VIRTUAL ж<T>.Equals rather than adding an operator or an object-Equals arm is
    // what makes all four question forms answer once: `p1 == p2` (the base `==` calls it),
    // `p1.Equals(p2)`, `((object)p1).Equals(p2)`, and a Dictionary/golib-map lookup keyed on the
    // boxed pointer. An `operator ==(Pointer, Pointer)` would additionally have made every existing
    // `uintptr == unsafe.Pointer` comparison AMBIGUOUS (both operands convert to both sides —
    // measured as CS0034 in runtime's map.cs and mfinal.cs), so the operator route is not merely
    // redundant, it is unavailable.
    // IDENTITY IS THE REFERENT (increment E3 root 4, 2026-09-05). Two Pointers over ONE box can carry
    // two different NUMBERS: reflect's Value.UnsafePointer() mints the box's stable identity token
    // (what %p prints, what Value.Pointer() orders by, what ManagedPointerTokens resolves back to the
    // box for the (*T)(unsafe.Pointer(v.UnsafePointer())) round trip), while the converter's mint for
    // `unsafe.Pointer(p)` is FromBox -- the transient address of the box's value slot, the box retained.
    // Comparing the numbers made `mv.MapIndex(k).Elem().UnsafePointer() != unsafe.Pointer(b2)` true for
    // the very box the map returned (reflect's TestImplicitMapConversion #5/#7). So when BOTH sides
    // resolve a referent -- the retained box, or the box a registered token or pinned base address
    // names -- equality is ReferenceEquals of the referents; otherwise it is the number, exactly as
    // before. An interior address (unsafe.Add, the indexers) is never registered and never resolves,
    // so it keeps the numeric rule. Two FromBox mints of one box are now equal even across a GC move;
    // two different boxes whose transient addresses ever coincide are now unequal. The probes run
    // only while reflect has registered a token (ManagedPointerTokens' fast path is unchanged for
    // every program that never projected a pointer), and never for the nil operators above.
    //
    // THE HASH CONTRACT, and the hole it accepts (COORD's condition on the cut). A pointer hashes by
    // its OWN referent when it resolves one, by the number otherwise. Both-resolve and neither-resolve
    // pairs therefore hash alike whenever they are equal. The ASYMMETRIC pair -- exactly one side
    // resolves and the two numbers are equal -- is equal by the number while the hashes come from
    // different sources, and is accepted deliberately: it needs a wild number that coincides with a
    // live box's token or pinned address, which is the shape the resolution seam exists to refuse,
    // and it shrinks further once every reference-bearing box registers (Q44's token). A map keyed
    // on such a pair is the population the corpus census posted with this cut measures.
    public override bool Equals(ж<uintptr>? other)
    {
        if (other is not Pointer pointer)
            return base.Equals(other);
        nuint number = PointerOrderToken, theirNumber = pointer.PointerOrderToken;
        bool tagged = ManagedPointerTokens.IsTaggedToken(number);

        // What one look at the two tells, in a program that compares in a loop. A token is a place, and its upper half the
        // allocation. A number that is an address says nothing here: what the pointer carries says where it is.
        if (tagged == ManagedPointerTokens.IsTaggedToken(theirNumber))
        {
            bool same = false;

            if (tagged ? ManagedPointerTokens.IsOnePlace(number, theirNumber, out same) :
                m_retainedSource is { } carried && pointer.m_retainedSource is { } named && ManagedPointerTokens.IsOnePlace(carried, named, out same))
            {
                return same;
            }
        }

        if (Identified is { } mine && pointer.Identified is { } theirs)
            return IdentityOf(mine) == pointer.IdentityOf(theirs) || IsMovedTo(mine, pointer, theirs);
        return PointerOrderToken == pointer.PointerOrderToken;
    }

    // Whether two pointers of two identities are one place all the same: one of them was moved out of an array that is reached
    // through a slice, and only the other knows the variable the array is in (DerivedPlaces.MeetInVariable).
    private bool IsMovedTo(object mine, Pointer other, object theirs) =>
        (MayBeMoved(mine) || other.MayBeMoved(theirs)) && TryOrigin(mine, out INilPointer pointer, out nuint moved) && other.TryOrigin(theirs, out INilPointer origin, out nuint otherMoved) &&
        moved != otherMoved && DerivedPlaces.MeetInVariable(pointer, moved, origin, otherMoved);

    // A pointer that carries a Go value's own pointer, under that one's address, was not moved.
    private bool MayBeMoved(object referent) =>
        referent is not INativeIdentity { NativeIdentityOrZero: 0 } || ManagedPointerTokens.IsTaggedToken(Value.Value);

    // The Go pointer this one was made from, and the bytes it was moved from there.
    private bool TryOrigin(object referent, out INilPointer origin, out nuint moved)
    {
        nuint number = Value.Value;

        if (!NativeDerivation.TryOrigin(referent, out origin, out moved))
            return false;

        // The number of a pointer whose variable has no address counts Go's bytes, whatever the pointer carries.
        if (ManagedPointerTokens.IsTaggedToken(number) && !ManagedPointerTokens.IsElementWord(referent, number) && moved == 0)
            moved = unchecked(number - GoReflect.OrderPlace(origin));

        return true;
    }

    // ONE IDENTITY FOR A POINTER AND WHAT IS DERIVED FROM IT (2026-11-14). A pointer whose referent resolved is
    // identified by ONE number, which Equals compares and GetHashCode hashes, so two equal pointers cannot hash
    // apart (a Go map keyed on unsafe.Pointer would miss a key it holds). Two rules give that number.
    //
    //   A DERIVED POINTER. A pointer moved by unsafe.Add, or converted to a typed pointer and back, carries a native
    //   box AT the new address (it keeps what the pointer carried), while a pointer made over a Go variable carries
    //   the variable's own box. Identified by what they carry, the two were always different:
    //   `unsafe.Add(p, 0) == p` answered false, and so did
    //   `unsafe.Add(unsafe.Pointer(&a[0]), 8) == unsafe.Pointer(&a[1])`, where Go answers true. A native box derived
    //   from a managed one now answers its place in that box's token space (NativeDerivation.Token: the source's
    //   token plus the distance moved), which is the token a managed pointer to the same place answers. No address
    //   is asked of a pointer that was never moved, so equality and hashing pin nothing they did not pin before.
    //
    //   TOKEN ARITHMETIC. A struct that holds a reference has no address; its pointer's number is its order token,
    //   and unsafe.Add over it answers the token plus the offset, carrying the root. Such a pointer's identity is its
    //   own NUMBER. It was the root's before, so `unsafe.Add(p, 8) == p` answered true over such a struct. Every
    //   other mint of a token-numbered pointer stores the token of what it carries, so its number and its
    //   referent's token are one value.
    //
    // The asymmetric pair of the hash contract above (exactly one side resolves a referent) is as it was.
    private nuint IdentityOf(object referent)
    {
        nuint number = Value.Value;

        // A func's word is its cookie, whichever box carries it: one func read from two interfaces is one pointer.
        if (GoFuncCookie.IsCookie(number))
            return number;

        return ManagedPointerTokens.IsTaggedToken(number) && !ManagedPointerTokens.IsElementWord(referent, number)
            ? GoReflect.ArrayPlaceOfNumber(referent, number)
            : ReferentToken(referent);
    }

    public override int GetHashCode()
    {
        return Identified is { } referent ? IdentityOf(referent).GetHashCode() : PointerOrderToken.GetHashCode();
    }

    // A referent's identity is its ORDER TOKEN, never the box OBJECT: a field or element reference is
    // minted afresh at every `&l.p` / `&a[i]`, so two boxes over ONE field are two objects with one
    // token (allocation base + Go field offset -- "equal pointers always produce equal tokens", the
    // contract PointerOrderToken documents), while a heap box's token is its own allocation base.
    // Comparing the objects said `unsafe.Pointer(&l.p) != unsafe.Pointer(&l.p)` where Go and the
    // numeric rule both say equal (the ManagedAtomicPointer behavioral guard, full-suite run of the
    // referent cut). Hashing by the same token keeps Equals and GetHashCode one fact.
    //
    // A NON-BOX referent (a channel, or an object reflect registered) keys on the SAME token the
    // registry projects for it -- ManagedPointerTokens.CurrentToken's shape -- so that equality and
    // uintptr agree, as Go requires: p1 == p2 exactly when uintptr(p1) == uintptr(p2). It keyed on the
    // identity HASH before, which collides between live objects (G's review of the hash-token cut).
    private static nuint ReferentToken(object referent)
    {
        return referent switch
        {
            INativeRooted { NativeRootAddress: not 0 } derived => NativeDerivation.Token(derived),
            IArrayPointer { RowsIn: { } rows } => ReferentToken(rows),
            INativeIdentity { NativeIdentityOrZero: var at and not 0 } when DerivedPlaces.TryToken(referent, at, out nuint place) => place,
            INilPointer box => GoReflect.ArrayPlaceToken(box, 0),
            IChannel channel => channel.PointerOrderToken,
            _ => ManagedPointerTokens.IdentityToken(referent)
        };
    }

    /// <summary>
    /// The managed box this pointer names, when one can be recovered: the retained source of a
    /// <see cref="FromBox"/> mint, else the box a registered identity token or pinned base address
    /// resolves to (validate-on-read, so a stale or reused number never answers). Null for a purely
    /// numeric or native pointer and for every interior address.
    /// </summary>
    public object? Referent => IsNull ? null : ResolveReferent();

    public Pointer this[int index] => Value + (uintptr)index;

    public Pointer this[nint index] => Value + (uintptr)index;

    public Pointer this[Range range]
    {
        get
        {
            if (range.End.Value >= 0)
                throw new IndexOutOfRangeException($"End of range not supported for '{nameof(Pointer)}' indexing -- length is not known");

            return Value + (uintptr)range.Start.Value;
        }
    }

    // Enable comparisons between nil and ж<T> instance
    public static bool operator ==(Pointer? value, NilType _)
    {
        return value?.IsNull ?? true;
    }

    public static bool operator !=(Pointer? value, NilType nil)
    {
        return !(value == nil);
    }

    public static bool operator ==(NilType nil, Pointer? value)
    {
        return value == nil;
    }

    public static bool operator !=(NilType nil, Pointer? value)
    {
        return value != nil;
    }
    
    public static implicit operator Pointer(NilType _)
    {
        return new Pointer(nil);
    }

    public static implicit operator Pointer(uintptr value) {
        return OfElementNumber((nuint)value.Value) ?? new Pointer(value);
    }

    // The pointer of a number that reflect's Value.Pointer gave for a slice or a string, or of one stepped from it: Go allows
    // `unsafe.Pointer(v.Pointer())` and `unsafe.Pointer(v.Pointer() + off)` in one expression. The storage is found by its
    // number, so the slice or the string has to be in use still, as in Go. Null for every other number.
    private static Pointer? OfElementNumber(nuint number)
    {
        if (!ManagedPointerTokens.IsIdentityToken(number) || ManagedPointerTokens.ElementOfWord(number, out nuint inside) is not { } element)
            return null;

        Pointer start = new((uintptr)(number - inside), element);

        return inside == 0 ? start : Add(start, (nint)inside);
    }

    public static implicit operator uintptr(Pointer value) {
        // A nil unsafe.Pointer can be modeled EITHER as a C# null reference or as a nil-constructed
        // box (the ==/!= operators above treat both as nil); its uintptr value is 0 in both cases.
        // Reading .Value off a nil-constructed box would instead panic with a nil dereference —
        // which is what `atomic.StorePointer(&slot.typ, nil)` followed by a reload used to do.
        if (value is null || value.IsNull)
            return (uintptr)0;

        uintptr number = value.Value;

        // The place of a number field, or the token of a value that holds references, whichever way the pointer was made.
        if (NamesAManagedSourceByAddress(value, out IGoReflectBox? box) && FieldPlaces.NumberOf(box, (nuint)number.Value) is var place and not 0)
            return (uintptr)place;

        if (value.m_retainedSource is NativeBox<byte> and IFieldHolder { NumberIsItsPlace: true } and INilPointer moved)
            return (uintptr)moved.Number();

        // An array held inline in such an element, or an element of one: the pointer to it is a native one.
        if (value.m_retainedSource is IFieldHolder { NumberIsItsPlace: true } and INativeIdentity { NativeIdentityOrZero: var held and not 0 } and INilPointer window && held == (nuint)number.Value)
            return (uintptr)window.Number();

        // A pointer that is no pin (FromBox over a uintptr or an unsafe.Pointer) says where its storage is only now.
        if (box is not null)
            PinnedRuns.Remember(box);

        return (uintptr)value.AddressNumber();
    }

    // The address the pointer holds, or its token. The number may come back as a pointer to a word, and the word may be a .NET
    // reference (GoHeapNumbers).
    private nuint AddressNumber() {
        nuint number = Value.Value;

        if (m_retainedSource is { } source)
        {
            GoHeapNumbers.NoteNumber(number, source);
            PinnedRuns.RememberSource(source);
        }

        return number;
    }

    public static implicit operator Pointer(void* value) {
        return new Pointer((uintptr)value);
    }

    public static implicit operator void*(Pointer value) {
        // Same nil tolerance as the uintptr bridge above: a nil-constructed box has no value to
        // read (.Value panics), and a nil pointer's native form is the null address.
        // It is the memory's address: a caller that reads or writes there asks for this and not for the number.
        return (void*)(value is null || value.IsNull ? 0 : value.AddressNumber());
    }

    public static Pointer FromRef<T>(ref T type)
    {
        fixed (T* ptr = &type)
            return new Pointer((uintptr)ptr);
    }

    // The converter's mint for `unsafe.Pointer(p)` where p is a managed Go pointer (`ж<T>`): the
    // numeric value is byte-compatible with the FromRef form it replaces (the transient address of
    // the storage the box names — still not GC-stable, the same caveat as every
    // unsafe.Pointer-as-number use), and the BOX rides along so the bare-Pointer primitives can
    // recover the alias the number cannot carry. Nil is the 0 address rather than FromRef's
    // nil-deref panic — Go's `unsafe.Pointer(nil)` — the same fix the pointer-parameter emission
    // took for the syscall wrappers' idiomatic nil out-pointers.
    public static Pointer FromBox<T>(ж<T> box)
    {
        if (box is null || box.IsNilPointer)
            return new Pointer(nil);

        // A zerobase pointer's number is the zerobase's one address (GoZeroBase), the number every
        // other conversion of it answers; the box still rides along as the referent.
        if (box.NamesZeroBase)
            return new Pointer(GoZeroBase.Address, box);

        // A native alias's number IS its meaning — carry it exactly; the retained box still rides
        // along so a store through it reaches the aliased memory via the box's own slot access.
        if (box.NativeAddress != 0)
            return new Pointer((uintptr)box.NativeAddress, box);

        // A view with no storage of its own (golib's view of a field's bytes over a Go value that has no address)
        // has no slot to take the address of. Its number is the field's, through the box's untyped face, and the
        // view rides along as the referent: its identity is the field's, so `unsafe.Pointer(p)` and
        // `unsafe.Pointer(&x.f)` are one pointer, as in Go.
        if (box is IPointerNumberForwarder)
            return new Pointer((uintptr)((IGoReflectBox)box).TransientSlotAddress(), box);

        fixed (T* ptr = &box.ValueSlot)
        {
            // The number may be taken out of the pointer and converted back, when nothing says any more what it was.
            if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                GoHeapNumbers.Note((nuint)ptr);

            return new Pointer((uintptr)ptr, box);
        }
    }

    // FromBox for a box known only as an object (trim stage 3c-2a): golib's slice-header box mints the pointer of a header
    // over a slice whose element type it knows only at run time, and closing FromBox<T> over it needed MakeGenericMethod,
    // which Native AOT cannot. The same four answers through the box's untyped face; the typed FromBox above keeps its own
    // body because converted code calls it on hot paths. GolibTests' SliceHeaderReinterpretTests holds the two equal for a
    // nil, a zerobase, a native and a managed box.
    public static Pointer FromBoxObject(object? box)
    {
        if (box is null)
            return new Pointer(nil);

        IGoReflectBox face = box as IGoReflectBox ?? throw new global::System.ArgumentException($"unsafe.Pointer.FromBoxObject: {box.GetType()} is not a pointer box", nameof(box));

        if (face.IsNilPointer)
            return new Pointer(nil);

        if (face.NamesZeroBase)
            return new Pointer(GoZeroBase.Address, box);

        if (face.NativeAddress != 0)
            return new Pointer((uintptr)face.NativeAddress, box);

        return new Pointer((uintptr)face.TransientSlotAddress(), box);
    }

    // A word of an interface value (golib's InterfaceHeaders.WordSourcesOf names its source). A program may keep the number
    // alone (reflect2 and go-json key a cache on uintptr(type word)), so a pointer or a type descriptor answers the number
    // `unsafe.Pointer(p)` has, a map, channel or func the number of its one word, and an unsafe.Pointer is its own word. Only
    // the copy of any other value keeps FromBoxObject's transient slot address, which changes after a collection.
    public static Pointer FromInterfaceWord(object? source)
    {
        switch (source)
        {
            case Pointer held:
                return held;
            case null or INilPointer { IsNilPointer: true }:
                return new Pointer(nil);
            case InterfaceWordCopy { Number: { } number } word:
                return new Pointer((uintptr)number, word.Box);
            case InterfaceWordCopy copy:
                return FromBoxObject(copy.Box);
            case INilPointer pointer:
                return new Pointer((uintptr)pointer.StableAddress(), source);
            default:
                throw new global::System.ArgumentException($"unsafe.Pointer.FromInterfaceWord: {source.GetType()} is not a pointer box", nameof(source));
        }
    }

    // The pointer that reflect's Value.UnsafePointer answers for a slice or a string: `element`, the box of the element it
    // starts at, under the number of the whole value (ManagedPointerTokens.ElementWord), which is Value.Pointer's. The box is
    // what keeps the storage alive while the pointer is in use, as it does for `unsafe.Pointer(&s[0])`; the number alone keeps
    // nothing. New in 1.26.12.2: before it, the pointer carried its number only, so NewAt read zero through it.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer FromFirstElement(object element)
    {
        if (element is not IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false })
            return FromBoxObject(element);

        nuint number = ManagedPointerTokens.ElementWord((INilPointer)element);
        ManagedPointerTokens.Register(number, element);

        return new Pointer((uintptr)number, element);
    }

    // The pointer that reflect's Value.UnsafePointer answers for a pointer value: `box` under `number`, Value.Pointer's, which is
    // what `unsafe.Pointer(p)` has. New in 1.26.12.3, for reflect alone: before it the pointer carried its number only.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer FromReflectPointer(object box, uintptr number) =>
        box is IGoReflectBox { IsNilPointer: false } and not IUnsafePointer ? new Pointer(number, box) : new Pointer(number);

    // The converter's mint for `unsafe.Pointer(&x)` — an address TAKEN, as opposed to FromBox's
    // pointer VALUE carried across. The difference is the pin, and it is the whole reason this door
    // exists beside FromBox: `fixed` holds storage still for its own statement, while an address
    // handed to a native callee outlives that statement by definition — a blocking `read(2)` is the
    // extreme case, microseconds to seconds wide with the kernel writing the whole time.
    //
    // So the address comes from the box's own uintptr conversion, which is the PIN MOMENT
    // (`ж<T>.EnsureStableAddress` stores a GCHandle in the box's own field, and the conversion
    // registers the provenance record every resolve leans on) — and the box is RETAINED, because a
    // pin whose holder is unreachable is a pin the finalizer releases while the address is still in
    // flight. That was the defect this door was cut for (2026-09-04): `new Pointer(box)` binds the
    // implicit ж→uintptr conversion into `Pointer(uintptr)`, which pins and then retains nothing, so
    // the buffer of every converted `read`/`write` was relocatable under the kernel's own write —
    // SIGSEGV in five seconds under sixteen concurrent TLS connections, gone when the box is held.
    //
    // Nil, native aliases and fixed-array data addresses are all the conversion's own answers rather
    // than a second policy here; that is the point of routing through it.
    public static Pointer FromPinnedBox<T>(ж<T> box)
    {
        if (box is null)
            return new Pointer(nil);

        return new Pointer((uintptr)ж<T>.MemoryAddress(box), box);
    }

    // The converter's emission for Go's unsafe rule 6 on a reflect header's Data field: `unsafe.Pointer(h.Data)` in ONE
    // expression, with h a *reflect.StringHeader or *reflect.SliceHeader (docs/phase4/DESIGN-sqlite-ccgo-ts.md, QW-8
    // and section 10.3). Go's pointer keeps what the header describes alive; the number the field holds keeps nothing,
    // and a pointer re-formed from it after its element box died read moved memory (measured: 199 of 200 wrong, 10.1).
    //
    // So the converter hands over the header's BOX, and the answer is decided at RUN TIME, because the converter sees
    // only the static type: a HEADER box (golib's string and slice header boxes) answers its Data word together with
    // the element box it minted the word from, and the pointer CARRIES that box, so the pin and the bytes live while
    // the pointer does; any other box (a header built field by field, `&reflect.StringHeader{Data: n}`) answers
    // exactly today's number pointer, from the Data word Go's layout puts first.
    public static Pointer FromHeaderData<T>(ж<T> header)
    {
        // A nil header is Go's nil dereference at `h.Data`, never a .NET NullReferenceException (P3's code read, nit 5).
        if (header is null || header.IsNilPointer)
            throw RuntimeErrorPanic.ErrorString("invalid memory address or nil pointer dereference");

        if (header is IHeaderDataCarrier source)
        {
            nuint word = source.HeaderDataWord(out object? carried);
            return new Pointer((uintptr)word, carried);
        }

        return new Pointer(Unsafe.As<T, uintptr>(ref header.Value));
    }

    // Go's `(*T)(p)` for an unsafe.Pointer VALUE p (docs/phase4/DESIGN-interior-pointer-root.md 4.1 and 10.1). The
    // converter's earlier spelling was `(ж<T>)(uintptr)(p)`: the cast to a number dropped what p carried before
    // golib saw it, so an interior address of Go memory came back as a native box that kept nothing and pinned
    // nothing, and the storage moved or was collected under a pointer still in use.
    //
    // The answer is the number conversion's own (ж<T>.FromNumber: one body, one box minted), with two differences.
    //
    //   THE BASE. A pointer straight from a mint names its source at offset 0, and its stored number may be an
    //   address read before anything held the storage still (FromBox reads it under `fixed` for one statement). So
    //   the number converted is the source's OWN, asked now (BaseOf), never the stored one.
    //
    //   THE ROOT. Where the conversion would mint a native box that keeps nothing, it keeps what p carried.
    //
    // A pointer whose source is itself a pointer to T is that pointer: it names its source at offset 0, which is
    // what the registry answered for a pinned source and what nothing answered for one that was never pinned. That
    // holds by the source's current order token as by its address: a view of the same storage pinned since (reflect's
    // rtype over an abi.Type, pinned by W11's receiver mint) became the root's current box, and the registry then
    // answered a view of the storage, not the box p carries (ReflectOffsetResolutionTests, 2026-12-07).
    //
    // A pointer whose source is a STRUCT whose first Go field is T BY DEFINITION is Go's prefix upcast through a
    // defined type, protobuf's MessageStateOf: `(*messageState)(unsafe.Pointer(p))`, p a protoimpl.Pointer to a
    // message whose first field is a MessageState, and `type messageState MessageState`. It answers the view
    // Reinterpret<S, T> answers for the same pair (PointerExtensions.FirstFieldDefinitionOf), so the two forms are one
    // pointer and a write through either is seen through the other. The number conversion had no such answer: a
    // message holds a reference, so p's number is its order token, and a native box over a token reads nothing.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<T> To<T>(Pointer? p)
    {
        if (p is null || p.IsNull)
            return ж<T>.FromNumber(default, carried: null);

        if (p.m_retainedSource is InterfaceTypeWord)
            throw RuntimeErrorPanic.RuntimeRaised(InterfaceWordReadText);

        // A pointer that carries nothing is its number.
        if (p.m_retainedSource is null)
            return To<T>(p.Value);

        // A moved pointer names no managed box, which is all that the arms before the number ask.
        if (p.m_retainedSource is NativeBox<byte> { NativeAddress: var at and not 0 } && at == (nuint)p.Value.Value)
        {
            // Moved by nothing, `unsafe.Add(unsafe.Pointer(&t.n), 0)`, from a field that only its hold keeps still: the field's pointer.
            if (typeof(T).IsValueType && PointerExtensions.IsHolder(Pointee<T>.Instance) && NativeDerivation.HeldFieldOf(p.m_retainedSource) is { } hold && hold.Address == at)
                return To<T>(FromBoxObject(hold.Pointer));

            return PointerVariableView<T>(at) ?? ж<T>.FromNumber(p.Value, p.m_retainedSource);
        }

        bool atOffsetZero = NamesAManagedSourceAtOffsetZero(p, out IGoReflectBox? source);

        if (p.m_retainedSource is ж<T> itself && (atOffsetZero || NamesAManagedSourceByAddress(p, out _)))
            return itself;

        if (atOffsetZero && PointerExtensions.FirstFieldDefinitionOf<T>(source!) is { } definitionView)
            return definitionView;

        // A pointer to what a struct begins with, a field or an array's first element, is the pointer to the struct.
        if (atOffsetZero && PointerExtensions.HolderOf<T>(source!) is { } holder)
            return holder;

        // The pointer to the slice or string a header names (HeaderValueBox, below), converted back, is the pointer to the header.
        if (atOffsetZero && source is IPointerNumberForwarder and IReinterpretView { ReinterpretRoot: ж<T> header })
            return header;

        // A pointer to an array read as a pointer to a DEFINED array of the same elements and no more of them,
        // `(*G)(unsafe.Pointer(&k))` with G a [16]byte and k a [32]byte. G's C# type says its length.
        if (atOffsetZero && ArrayLengths.DefinedView<T>(source!) is { } defined)
            return defined;

        // A pointer to a slice read as a pointer to a slice header, the pointer carried across rather than converted from
        // the slice variable's address: reflect2's `(*sliceHeader)(ptr)` over an interface's data word, which names the
        // slice's box by address. The header box the direct conversion builds answers it (SliceHeaderViews), where the
        // number conversion below read the managed slice struct as native memory. A pointer to an interface variable is read
        // as an interface's header the same way: reflect2's `(*iface)(ptr)`, or a cast to a defined pointer type.
        if (atOffsetZero && SliceHeaderViews.TryMint(typeof(T), source) is ж<T> sliceHeader)
            return sliceHeader;

        // The other way: a pointer to a header read as a pointer to the interface, or the slice or string, its words name.
        if (!typeof(T).IsValueType && atOffsetZero && (typeof(T) == typeof(object) || typeof(T).IsInterface) && SliceHeaderViews.TryMintInterface<T>(source) is { } headerFace)
            return headerFace;

        if (typeof(T).IsValueType && atOffsetZero && HeaderValueBox<T>.IsTarget && HeaderValueBox<T>.TryMint(source, SliceHeaderViews.PointeeOf(source!.GetType())) is { } headerValue)
            return headerValue;

        // A pointer to a slice read as a pointer to a slice of elements of another size, `*(*[]rune)(p)` (SliceElementViewBox).
        if (typeof(T).IsValueType && atOffsetZero && SliceElementViewBox<T>.IsTarget && SliceElementViewBox<T>.TryMint(source) is { } elements)
            return elements;

        // A pointer to a func variable read as a pointer to a func of another type (FuncViewBox).
        if (!typeof(T).IsValueType && atOffsetZero && FuncViewBox<T>.IsTarget && FuncViewBox<T>.TryMint(source) is { } func)
            return func;

        // A pointer to a []byte variable read as a pointer to a string, `*(*string)(p)`, as the direct conversion reads it
        // (SliceAsStringBox): the slice's data and length.
        if (typeof(T) == typeof(@string) && atOffsetZero && BytesVariable(source!) is { } bytes)
            return (ж<T>)(object)SliceAsStringBox<slice<byte>>.Mint(bytes);

        // A pointer to a variable that holds the word of a map, a channel, a func or a one-pointer struct, read as that type:
        // `*(*map[K]V)(unsafe.Pointer(&word))`, the word an interface's data word (GoReflect.BoxOfWordSlot).
        if (atOffsetZero && source is ж<Pointer> && GoReflect.BoxOfWordSlot(source, typeof(T)) is ж<T> held)
            return held;

        // Any other struct out of its first field, after the header forms above: `(*event)(p)`, p the pointer to e.kind from a function.
        if (typeof(T).IsValueType && atOffsetZero && PointerExtensions.HolderByNumber(source!, Pointee<T>.Instance) is { } whole)
            return (ж<T>)whole;

        // A number field of a value that holds references: nothing holds the value still for a pointer to its bytes, which a collection moves.
        // What the direct conversion answers does not move with them: the field read as a T, or what the field's place names.
        bool isPlace = atOffsetZero && FieldRefBox.NumbersItsPlace(source!);

        if (isPlace && PointerNumbers.ViewOfRoot(source!, Pointee<T>.Instance) is { } read)
            return (ж<T>)read;

        uintptr number = isPlace ? (uintptr)((INilPointer)source!).Number() : BaseOf(p);

        if (PointerVariableView<T>((nuint)number.Value, p.m_retainedSource) is { } view)
            return view;

        return ж<T>.FromNumber(number, p.m_retainedSource);
    }

    // The variable source is, as a []byte, where it is one or is of a type defined over it (json.RawMessage).
    private static ж<slice<byte>>? BytesVariable(IGoReflectBox source)
    {
        if (source is ж<slice<byte>> bytes)
            return bytes;

        return SliceHeaderViews.PointeeOf(source.GetType()) is { } type && go.GoReflect.SliceTypeUnder(type) == typeof(slice<byte>) &&
               go.GoReflect.TryConvertPointer(source, typeof(ж<slice<byte>>), out object? view) ? view as ж<slice<byte>> : null;
    }

    // The same conversion for an operand that is already a number: the number conversion, unchanged.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<T> To<T>(uintptr number)
    {
        return PointerVariableView<T>((nuint)number.Value) ?? ж<T>.FromNumber(number, carried: null, bare: true);
    }

    /// <summary>
    /// The variable at the address <paramref name="number"/>: Go's <c>*(*T)(unsafe.Pointer(number))</c>, number a uintptr, to read or to store in.
    /// </summary>
    /// <remarks>
    /// A converted C library reads and writes all its memory in this form, and the two conversions written out made an object
    /// each, for one read. This makes none when the number is no address that the program took of a Go value
    /// (<c>ManagedPointerTokens.IsNeverRegistered</c>) and a T there is what Go has there: no reference, each field at Go's
    /// offset. The pointer that the conversions made would answer the same reference then: it asks for these two, refuses
    /// nothing else of such a T, and has nothing to keep. Every other number, nil and an order token among them, takes the conversions.
    /// </remarks>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static unsafe ref T At<T>(uintptr number)
    {
        if (GoLayout<T>.IsPlain && ManagedPointerTokens.IsNeverRegistered((nuint)number.Value))
            return ref global::System.Runtime.CompilerServices.Unsafe.AsRef<T>((void*)number.Value);

        return ref To<T>((Pointer)number).Value;
    }

    // Whether a T in memory is what Go has there. Asked once for each T.
    private static class GoLayout<T>
    {
        internal static readonly bool IsPlain =
            !global::System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() && go.GoReflect.ClrLayoutMismatch(typeof(T)) is null;
    }

    // ---- Go's `(*A)(p)[lo:hi]`, A an array type and p an unsafe.Pointer: the VIEW doors (door A) ----
    //
    // docs/phase4/DESIGN-array-pointer-doors.md, 4.1 to 4.4 and section 10. The converter emitted these forms as a
    // span over the pointer cast to a number, which COPIES: a write through the slice never reached the memory, and
    // a named array (`type RawMem [1<<50 - 1]byte`, modernc.org/libc) was read as a managed wrapper out of C
    // memory. A door takes the pointer itself and the array's length N as a constant. Nothing of length N is
    // allocated or spanned: N is a bound.
    //
    //     (*A)(p)[lo:hi]              View<E>(p, lo, hi, N)
    //     (*A)(p)[lo:hi:max]          View<E>(p, lo, hi, max, N)
    //     (*A)(p)[lo:]                View<E>(p, lo, N)
    //     copy((*A)(p)[lo:], src)     CopyInto<E>(p, lo, N, src)
    //     copy(dst, (*A)(p)[lo:])     CopyFrom<E>(dst, p, lo, N)
    //
    // Go's order: the nil check, then the bounds against N with Go's slice panics for an array, then the view.
    // WHAT THE VIEW IS depends on what p points to (Window):
    //
    //   V1  an element of a Go array or slice of E, or a Go array of E named by its own address: a managed window
    //       on that array. Writes reach it and nothing needs to be held still. Its capacity, and what a copy door
    //       may copy, end where the Go array ends; a view that would pass that end is refused by name, because the
    //       managed array is all the storage there is.
    //   V3  an address the pointer registry does not know (C memory, or an interior address of Go memory): a native
    //       window over the address, with Go's capacity. It keeps what the pointer carried, which is nothing for C
    //       memory alone.
    //   V2  any other Go value that its box holds still (a scalar, a struct of scalars, an array of another element
    //       type, a named array by its own address): a native window over the value's own bytes, ANCHORED on the
    //       box. The box owns the pin, so the storage stays where it is for as long as any slice cut from the view
    //       lives, and writes reach the value. The window ends where the pinned storage ends; a view that would
    //       pass that end is refused by name.
    //   V4  a Go value nothing can hold still (it holds references): a COPY of the elements read at the pointer, as
    //       before the doors. A read is exact and a write does not reach the value, so a copy door refuses such a
    //       destination by name.
    //
    // The length is taken at full width and refused by name past what a span can hold, as unsafe.Slice refuses it:
    // the cast to int it replaces wrapped (2^32 + 5 would have read five elements).
    private enum ViewUse
    {
        Slice,
        CopyDestination,
        CopySource,
        Element,
        ArrayLoad,
        ArrayStore,
        FieldView
    }

    // `(*A)(p)[lo:hi]`: length hi-lo, capacity N-lo.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, long lo, long hi, long length)
    {
        RequireArrayPointer(p);

        if ((ulong)hi > (ulong)length || (ulong)lo > (ulong)hi)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(lo, hi, length);

        return Window<E>(p!, lo, hi - lo, length - lo, length, ViewUse.Slice);
    }

    // `(*A)(p)[lo:hi:max]`: length hi-lo, capacity max-lo.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, long lo, long hi, long max, long length)
    {
        RequireArrayPointer(p);

        if ((ulong)max > (ulong)length || (ulong)hi > (ulong)max || (ulong)lo > (ulong)hi)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(lo, hi, max, length);

        return Window<E>(p!, lo, hi - lo, max - lo, length, ViewUse.Slice);
    }

    // `(*A)(p)[lo:]` anywhere but directly under copy: the whole array from lo. For an array longer than a span
    // can hold (RawMem) this is refused by name: a slice of that length has no representation here, and a
    // shortened one would answer a wrong len.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, long lo, long length)
    {
        return View<E>(p, lo, length, length);
    }

    // `copy((*A)(p)[lo:], src)`. Go copies min(N-lo, len(src)) elements, so the view cut is exactly that long,
    // whatever N is. p is evaluated before src, as Go evaluates copy's arguments.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyInto<E>(Pointer? p, long lo, long length, in slice<E> src)
    {
        long count = OpenFormCount(p, lo, length, src.Length);

        if (count == 0)
            return 0;

        // p is held until the elements are copied: the window is over memory p keeps.
        nint copied = copy(Window<E>(p!, lo, count, count, length, ViewUse.CopyDestination), src);

        GC.KeepAlive(p);

        return copied;
    }

    // The same with a string source, which Go allows into a byte destination.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyInto(Pointer? p, long lo, long length, in @string src)
    {
        long count = OpenFormCount(p, lo, length, src.Length);

        if (count == 0)
            return 0;

        nint copied = copy(Window<byte>(p!, lo, count, count, length, ViewUse.CopyDestination), src);

        GC.KeepAlive(p);

        return copied;
    }

    // `copy(dst, (*A)(p)[lo:])`: min(len(dst), N-lo) elements.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyFrom<E>(in slice<E> dst, Pointer? p, long lo, long length)
    {
        long count = OpenFormCount(p, lo, length, dst.Length);

        if (count == 0)
            return 0;

        nint copied = copy(dst, Window<E>(p!, lo, count, count, length, ViewUse.CopySource));

        GC.KeepAlive(p);

        return copied;
    }

    // ---- Go's `(*A)(p)[i]`, `&(*A)(p)[i]`, `*(*A)(p)` and `*(*A)(p) = v`: the ELEMENT and ARRAY doors (door B) ----
    //
    // docs/phase4/DESIGN-array-pointer-doors.md, 4.5 and 10.5. These forms went through the pointer conversion to
    // the array type, which has no answer over memory that is no Go array of that type: C memory was refused by
    // name (`cannot view native memory as array<...>`), and a named array was read as a managed wrapper out of it.
    // No box of the whole array is made here. N is a bound, as it is for the view doors.
    //
    //     (*A)(p)[i]          ElementRef<E>(p, i, N)        read, store, compound assignment, ++ and --
    //     &(*A)(p)[i]         Element<E>(p, i, N)
    //     v := *(*A)(p)       LoadArray<E>(p, N)            a Go array value: a copy
    //     *(*A)(p) = v        StoreArray<E>(p, N, v)
    //
    // Go's order: the nil check, then the index against N with Go's index panic, then the element. WHAT THE ELEMENT
    // IS follows the view doors' four answers (Aliased), for a window of one element at i:
    //
    //   V1  the Go array's own element box. An index past the end of the Go array is refused by name.
    //   V3  a native box at the element's address, which keeps what the pointer carried.
    //   V2  a native box at the element's address inside the Go value, anchored on the box that holds the value
    //       still. An index past the end of the value is refused by name.
    //   V4  Go's own definition of the form, `(*E)(unsafe.Add(p, i*size))`, which the pointer conversion answers.

    // `&(*A)(p)[i]`: the pointer to element i.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<E> Element<E>(Pointer? p, long i, long length)
    {
        RequireArrayPointer(p);

        if ((ulong)i >= (ulong)length)
            throw RuntimeErrorPanic.IndexOutOfRange(i, length);

        slice<E> window = Aliased<E>(p!, i, 1, 1, length, ViewUse.Element, out ж<E>? unaliased);

        if (unaliased is not null)
            return i == 0 ? unaliased : To<E>(Moved(p, (nuint)i * (nuint)Unsafe.SizeOf<E>()));

        return ElementAddressUnchecked(window, 0);
    }

    // `(*A)(p)[i]` as a location: read, stored, compounded or stepped in the one expression that names it.
    //
    // THE V3 FAST PATH (10.5). The index form is in hot generated code (sqlite's chacha block, its b-tree balance),
    // nearly always over C memory. A pointer that keeps nothing, whose number the registry does not know and that
    // names user memory, is C memory: the element is at p + i*size and nothing has a lifetime, so no box is made.
    // Every other pointer takes the element door, whose box is what keeps the root until the reference is used: a
    // reference into Go storage is one the collector follows by itself.
    //
    // A `ref` result cannot live across an await (CS8178): a site that cannot keep it in one expression takes
    // Element(...).Value.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ref E ElementRef<E>(Pointer? p, long i, long length)
    {
        RequireArrayPointer(p);

        if ((ulong)i >= (ulong)length)
            throw RuntimeErrorPanic.IndexOutOfRange(i, length);

        if (!RuntimeHelpers.IsReferenceOrContainsReferences<E>() && NativeDerivation.Kept(p!.m_retainedSource) is null)
        {
            nuint number = (nuint)p.Value.Value;

            if (!ManagedPointerTokens.NamesNoUserMemory(number) && ManagedPointerTokens.Resolve(number) is null)
                return ref Unsafe.AsRef<E>((void*)(number + (nuint)i * (nuint)Unsafe.SizeOf<E>()));
        }

        return ref Element<E>(p, i, length).Value;
    }

    // `(*[2]uintptr)(p)[i]` read for its value, the one array type and the one position the converter emits this door for.
    // It is ElementRef's value for every p but an interface variable's: `(*[2]uintptr)(unsafe.Pointer(&i))[1] == 0` is how
    // zerolog asks whether an interface holds a nil. An interface here is one reference, so there is no word to refer to,
    // and the number of Go's word is answered. A store there keeps ElementRef, which refuses it by name.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static uintptr ElementValue(Pointer? p, long i, long length)
    {
        if ((ulong)i < (ulong)length && TryInterfaceWordNumber(p, i, out uintptr number))
            return number;

        return ElementRef<uintptr>(p, i, length);
    }

    // The doors for an unsigned bound or index. At or above 2^63 it is out of range over every array, and Go's panic
    // names it as the number it is (golib's SliceBound).
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, SliceBound lo, SliceBound hi, long length)
    {
        RequireArrayBounds(p, lo, hi, length);

        return View<E>(p, (long)lo.Value, (long)hi.Value, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, SliceBound lo, SliceBound hi, SliceBound max, long length)
    {
        if (lo.PastInt | hi.PastInt | max.PastInt)
        {
            RequireArrayPointer(p);
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(lo, hi, max, length);
        }

        return View<E>(p, (long)lo.Value, (long)hi.Value, (long)max.Value, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<E> View<E>(Pointer? p, SliceBound lo, long length)
    {
        RequireArrayBounds(p, lo, length, length);

        return View<E>(p, (long)lo.Value, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyInto<E>(Pointer? p, SliceBound lo, long length, in slice<E> src)
    {
        RequireArrayBounds(p, lo, length, length);

        return CopyInto(p, (long)lo.Value, length, src);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyInto(Pointer? p, SliceBound lo, long length, in @string src)
    {
        RequireArrayBounds(p, lo, length, length);

        return CopyInto(p, (long)lo.Value, length, src);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static nint CopyFrom<E>(in slice<E> dst, Pointer? p, SliceBound lo, long length)
    {
        RequireArrayBounds(p, lo, length, length);

        return CopyFrom(dst, p, (long)lo.Value, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<E> Element<E>(Pointer? p, ulong i, long length)
    {
        RequireArrayIndex(p, i, length);

        return Element<E>(p, (long)i, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ref E ElementRef<E>(Pointer? p, ulong i, long length)
    {
        RequireArrayIndex(p, i, length);

        return ref ElementRef<E>(p, (long)i, length);
    }

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static uintptr ElementValue(Pointer? p, ulong i, long length)
    {
        RequireArrayIndex(p, i, length);

        return ElementValue(p, (long)i, length);
    }

    private static void RequireArrayBounds(Pointer? p, SliceBound lo, SliceBound hi, long length)
    {
        if (!(lo.PastInt | hi.PastInt))
            return;

        RequireArrayPointer(p);
        throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(lo, hi, length);
    }

    private static void RequireArrayIndex(Pointer? p, ulong i, long length)
    {
        if (i < (ulong)length)
            return;

        RequireArrayPointer(p);
        throw RuntimeErrorPanic.IndexOutOfRange(i, length);
    }

    // The number of word i of the interface variable p points to.
    private static bool TryInterfaceWordNumber(Pointer? p, long i, out uintptr number)
    {
        number = 0;

        if (p?.m_retainedSource is null || !NamesAManagedSourceAtOffsetZero(p, out IGoReflectBox? box) || !InterfaceHeaders.TryNumberSourceOf(box, i, out object? source))
            return false;

        if (source is InterfaceWordCopy { Number: null } copy)
            number = (uintptr)((INilPointer)copy.Box).StableAddress();
        else if (FromInterfaceWord(source) is { IsNull: false } word)
            number = word.Value;

        GC.KeepAlive(p);
        return true;
    }

    // `v := *(*A)(p)`: the array's N elements, copied, as a Go array value is. Over a Go value nothing can alias
    // (V4) the read is still exact.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static array<E> LoadArray<E>(Pointer? p, long length)
    {
        RequireArrayPointer(p);

        // `*(*[2]uintptr)(unsafe.Pointer(&i))`, i an interface: the numbers of its two words (ElementValue).
        if (typeof(E) == typeof(uintptr) && length == 2 && TryInterfaceWordNumber(p, 0, out uintptr type) && TryInterfaceWordNumber(p, 1, out uintptr data))
            return (array<E>)(object)new array<uintptr>([type, data]);

        slice<E> view = Window<E>(p!, 0, length, length, length, ViewUse.ArrayLoad);
        array<E> value = new array<E>((nint)length);

        copy(value[..], view);
        GC.KeepAlive(p);

        return value;
    }

    // `*(*A)(p) = v`: N elements copied to where p points. A Go value nothing can alias (V4) is refused by name: the
    // write would land in a copy. A value shorter than N (the zero value of an array that was never given storage)
    // is zeros from where it ends, as Go's is.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static void StoreArray<E>(Pointer? p, long length, in array<E> value)
    {
        RequireArrayPointer(p);

        if (length == 0)
            return;

        slice<E> view = Window<E>(p!, 0, length, length, length, ViewUse.ArrayStore);

        for (nint i = copy(view, value[..]); i < view.Length; i++)
            view[i] = default!;

        GC.KeepAlive(p);
    }

    // ---- Go's `(*[N]E)(p)` kept, passed or returned, E an unnamed array's element: door C, the unnamed form ----
    //
    // docs/phase4/DESIGN-array-pointer-doors.md, section 20 (decision D5, taken for the unnamed form only). The
    // conversion bound to a local, passed or returned was the pointer conversion `To<array<E>>(p)`, which has no N:
    // array<E> does not carry it, so over an address no Go value owns the conversion can build no window and refuses
    // by name (ж<T>.FromNumber; DESIGN-native-array-view.md 1.1 is why it must). The converter hands N here from the
    // type, so that case has an answer.
    //
    // This is To<array<E>>(p) with a length, and nothing else decides: the same preamble (nil, and a pointer whose
    // source is itself the array pointer), then the number conversion's own arm order (ж<T>.FromNumber's length
    // variant). Its arms answer as they do for To: the same-type alias, the order token through the interior-alias
    // step, the reinterpret, and token arithmetic, which still refuses by name. Only what stood at arm 5 changes: a
    // number no Go value owns (C memory), and a pinned real address of another pointee, open a native array pointer
    // of N elements (builtin.NativeArrayPointer). Its Value refuses by name as before; its elements are read and
    // written in place through ElementRef, which the converter emits for an index through a local bound by this door,
    // and `*p = v` stores through it (array<T>.Assign).
    //
    // A window over Go storage is cut by the view doors' own rule (V2, ArrayView above): only over bytes a box holds
    // still, anchored on that box, and only when all N elements lie inside them. Where nothing holds the storage still
    // (an address derived from a field of a struct that holds a reference, which cannot be pinned) or the window would
    // pass its end, the opener declines and the conversion answers what To answers: arm 5's refusal by name, or the
    // fall-through box. A window over storage the collector may move would read and write whatever lies at the old
    // address once it moves (measured 2026-11-20: a write through such a window after a collection was lost).
    //
    // An E holding a reference passes no opener (it answers as To<array<E>>(p)); the converter keeps it, a named array and
    // a FromRef operand off this door, and hands it to ToArrayOf, below, instead. A nil p is Go's nil of N.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<array<E>> ToArray<E>(Pointer? p, long length)
    {
        if (p is null || p.IsNull)
            return ж<array<E>>.NilBoxOfDims(length);

        ж<array<E>> array = ConvertedFrom<E>(p) ?? (ManagedPointerTokens.IsTaggedToken((nuint)p.Value.Value) ? ArrayOnElement<E>(p, (nint)length) : ArrayOnMovedElement<E>(p, (nint)length)) ?? (p.m_retainedSource is ж<array<E>> source && NamesAManagedSourceByAddress(p, out _)
            ? source
            : ж<array<E>>.FromNumber(NamesAPlace(p) ? (uintptr)((INilPointer)p.m_retainedSource!).Number() : BaseOf(p), p.m_retainedSource, (nint)length, KeptArrayOpener<E>.Open, bare: p.m_retainedSource is null));

        // The source may be a pointer to an array of another length, which is the same C# type.
        return array<E>.PointerOfLength(array, (nint)length, source: p.m_retainedSource);
    }

    // The pointer to an array of E that p's source was converted from, or null: `(*[32]byte)(unsafe.Pointer(v))`, v the
    // `*[2][16]byte` a *[32]byte was converted to, is that *[32]byte.
    private static ж<array<E>>? ConvertedFrom<E>(Pointer p) =>
        p.m_retainedSource is IReinterpretView && NamesAManagedSourceAtOffsetZero(p, out IGoReflectBox? source)
            ? ReinterpretAliasing.UltimateRoot(source) as ж<array<E>>
            : null;

    // Go's `(*[N]E)(p)`, E an element that holds a reference in this model: a string, a pointer, an interface, a struct
    // holding one, or an unnamed array. It is the pointer conversion `To<array<E>>(p)`, with the lengths the C# type
    // does not carry: N, then those of the arrays inside, outermost first. They give a nil its type's lengths and a
    // pointer to a longer array a window of N elements; arrays inside of another length cannot be viewed, and the
    // pointer refuses by name at its first read or write (array<E>.PointerOfLength).
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<array<E>> ToArrayOf<E>(Pointer? p, params ReadOnlySpan<long> lengths)
    {
        if (p is null || p.IsNull)
            return ж<array<E>>.NilBoxOfDims(lengths.ToArray());

        // The converter names this door for a struct that holds an array. Where its arrays are held inline (go.arrays) it is
        // plain bytes, and its array is opened as a number's is.
        if (!RuntimeHelpers.IsReferenceOrContainsReferences<E>())
            return ToArray<E>(p, lengths[0]);

        ж<array<E>> array = ConvertedFrom<E>(p) ?? ArrayOnElement<E>(p, (nint)lengths[0]) ?? InlineRowsOf<E>(p) ?? RowsOverMemory<E>(p, lengths) ?? To<array<E>>(p);

        // A native box over pinned Go storage of another type. An order token refuses its reads itself.
        if (array.NativeAddress is var address and not 0 && !ManagedPointerTokens.IsTaggedToken(address))
            return new RefusedArrayBox<array<E>>(array, lengths);

        return array<E>.PointerOfLength(array, (nint)lengths[0], lengths[1..]);
    }

    // The pointer to an array of arrays that a struct holds inline, where p names one.
    private static ж<array<E>>? InlineRowsOf<E>(Pointer p) =>
        typeof(E).IsValueType && default(E) is IArray ? InlineRows.At(p.m_retainedSource, (nuint)p.Value.Value, typeof(array<E>)) as ж<array<E>> : null;

    // The pointer to an array of arrays of bytes that lies in memory no Go array has (InlineRows.OverMemory).
    private static ж<array<E>>? RowsOverMemory<E>(Pointer p, ReadOnlySpan<long> lengths) =>
        typeof(E).IsValueType && default(E) is IArray ? InlineRows.OverMemory<array<E>>((nuint)p.Value.Value, p.m_retainedSource, lengths) : null;

    // The pointer to an array of length E that starts at the element p names, the element being one of a slice's or an array's
    // own: `(*[2]string)(reflect.ValueOf(s).UnsafePointer())`, s a []string, whose pointer carries &s[0]. Null for any other p.
    private static ж<array<E>>? ArrayOnElement<E>(Pointer p, nint length)
    {
        if (p.m_retainedSource is not ж<E> element || !element.TryGetElementStorage(out _, out _))
            return null;

        // Moved from the element it carries, by the size of an element or several: the conversion finds the other element.
        if (!NamesAManagedSourceAtOffsetZero(p, out _))
            element = To<E>(p);

        return element.TryGetElementStorage(out _, out _) ? array<E>.AliasPointer(element, length) : null;
    }

    // ArrayOnElement for a pointer moved by bytes, whose number is an address in the storage of the element it was moved from,
    // which that element holds still. Null where it does not land on an element.
    private static ж<array<E>>? ArrayOnMovedElement<E>(Pointer p, nint length)
    {
        if (p.m_retainedSource is not ж<byte> { IsNative: true } || NativeDerivation.HeldSource(p.m_retainedSource) is not ж<E> from || !from.TryGetElementStorage(out E[]? backing, out nint index))
            return null;

        nint moved = (nint)((nuint)p.Value.Value - ж<E>.MemoryAddress(from));
        nint start = index + moved / Unsafe.SizeOf<E>();

        return moved % Unsafe.SizeOf<E>() == 0 && start >= 0 && start < backing.Length
            ? builtin.Ꮡ(array<E>.Alias(new slice<E>(backing)[(int)start..], Math.Min(length, backing.Length - start)))
            : null;
    }

    /// <summary>
    /// Go's <c>(*[N]E)(p)</c> for reflect.NewAt, which knows the array type only at run time: the pointer to the array that
    /// starts at the slice's or array's element p names, or null where p names none. A pointer <paramref name="stepped"/> from
    /// another is converted as a program's own <c>(*[N]E)(p)</c> is. New in 1.26.12.3; for reflect alone.
    /// </summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ж<array<E>>? ReflectArrayOnElement<E>(Pointer? p, bool stepped, params ReadOnlySpan<long> lengths)
    {
        if (p is null || p.IsNull)
            return null;

        if (stepped)
            return RuntimeHelpers.IsReferenceOrContainsReferences<E>() ? ToArrayOf<E>(p, lengths) : ToArray<E>(p, lengths[0]);

        return ArrayOnElement<E>(p, (nint)lengths[0]) is { } array ? array<E>.PointerOfLength(array, (nint)lengths[0], lengths[1..]) : null;
    }

    /// <summary>
    /// The pointer reflect.NewAt found, <paramref name="box"/>, where the array type it was asked for has other lengths than the
    /// array it points to: a window of N elements, as <c>(*[N]E)(p)</c> has. New in 1.26.12.3; for reflect alone.
    /// </summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static object ReflectArrayOfLength<E>(object box, params ReadOnlySpan<long> lengths) =>
        box is ж<array<E>> array ? array<E>.PointerOfLength(array, (nint)lengths[0], lengths[1..]) : box;

    // The window door for E, or null for an E that holds a reference (whose window is not this door's to open).
    private static class KeptArrayOpener<E>
    {
        // A marked C struct (GoCgoStructAttribute) is the one E that holds a reference with an opener: over C memory
        // alone it opens the native struct window (OpenStructWindow).
        internal static readonly global::System.Func<nuint, nint, object?, object?, ж<array<E>>?>? Open =
            !RuntimeHelpers.IsReferenceOrContainsReferences<E>() ? static (address, length, resolved, carried) => OpenWindow(address, length, resolved, carried) :
            NativeStructMarshal.IsCgoStruct(typeof(E)) ? static (address, length, resolved, carried) => OpenStructWindow(address, length, resolved, carried) :
            null;

        // A marked C struct over C memory: an address no Go value owns, derived from no Go value, that names no Go
        // memory (StructWindow's test, at door C). Anything else declines, and the conversion answers what To answers.
        private static ж<array<E>>? OpenStructWindow(nuint address, nint length, object? resolved, object? carried)
        {
            object? kept = NativeDerivation.Kept(carried);

            if (resolved is not null || NativeDerivation.HeldSource(kept) is not null || GoPointerWords.NamesGoMemory(address) ||
                NativeStructMarshal.CgoValueDecodeRefusal(typeof(E)) is not null)
            {
                return null;
            }

            return builtin.NativeArrayPointer<E>(address, length, kept);
        }

        // `resolved` is the live Go box the number names, or null; `carried` is what the pointer carried.
        private static ж<array<E>>? OpenWindow(nuint address, nint length, object? resolved, object? carried)
        {
            nuint bytes = (nuint)length * (nuint)Unsafe.SizeOf<E>();

            if (resolved is not null)
            {
                // Arm 2b. A resolved box that names native memory (an element or field over a native window) holds
                // nothing here: the address is native memory, and the window keeps what the pointer carried.
                if (NativeDerivation.KeptResolved(resolved, aliasesAnOrderToken: false) is not { } holder)
                    return builtin.NativeArrayPointer<E>(address, length, NativeDerivation.Kept(carried));

                // A Go value of another type: a window only over the bytes it holds still from this address, or, for a
                // number the program made, over as many as the program names, as unsafe.Slice does.
                if (holder is IHeldStorage storage && storage.HeldBytesFrom(address) is var room and not 0)
                    return room >= bytes || storage.NamedByNumber ? builtin.NativeArrayPointer<E>(address, length, holder) : null;

                // A place in a struct laid over other memory, `&x.M[1]`: that pointer holds nothing itself, and the value it was cut over does.
                carried ??= holder;

                if (NativeDerivation.HeldSource(NativeDerivation.Kept(carried)) is null)
                    return null;
            }

            object? kept = NativeDerivation.Kept(carried);

            // C memory, or a number that carries nothing: nothing here knows where it ends, as in Go.
            if (NativeDerivation.HeldSource(kept) is not { } origin)
                return builtin.NativeArrayPointer<E>(address, length, kept);

            // An address derived from a Go value (an offset into it, a field of it) that the registry does not know:
            // a window only when the value holds its storage still and all N elements lie inside it.
            return origin.TryHeldExtent(out nuint start, out nuint end) && address >= start && address <= end && end - address >= bytes
                ? builtin.NativeArrayPointer<E>(address, length, kept)
                : null;
        }
    }

    // ---- Go's `(*[N]E)(unsafe.Pointer(&p.f))`, f not an E, over a root that is not native: the FIELD VIEW ----
    //
    // docs/phase4/DESIGN-array-pointer-doors.md, section 18. ArrayPointer<E>.Of answers this where golib's native
    // field door declines. p is the pinned pointer to the field. The route was the pointer conversion to the array
    // type, which answered a native box of array<E> over the field: its Value read the field's bytes as the three
    // fields of array<E> itself, a managed reference made out of content.
    //
    // The answer is the view doors' own (Aliased), for a window of N elements at the field:
    //
    //   V2  a native array pointer over the bytes the field's root holds still. It is anchored on the box that
    //       holds them, so the view keeps the root, and it ends where the root's storage ends: a view longer than
    //       its field reads the fields after it, as Go does, and one that would pass the end of the root is
    //       refused by name.
    //   V3  the same over a field whose own box is native.
    //   V1  a field that is an element of managed E storage: a window on that array.
    //   V4  a root with no address (a struct that holds references): nothing holds the field's bytes still, so no
    //       native array pointer can be made over them, and an array pointer over a copy would lose every write.
    //       The answer is golib's view of the FIELD's own bytes through the field's pointer, read again at every
    //       access (ReinterpretedArrayBox, section 19). It is made when the field holds no reference and the view
    //       fits inside it; a longer view, or a field whose converted form holds a reference, is refused by name.
    internal static ж<array<E>> FieldView<E>(Pointer p, nint length, object? field)
    {
        if (p.IsNull)
            return To<array<E>>(p);

        slice<E> window = Aliased<E>(p, 0, length, length, length, ViewUse.FieldView, out ж<E>? unaliased);

        if (unaliased is not null)
            return ReinterpretedArrayBox<E>.TryOver(field, length, out string? refusal) ?? throw new PanicException((@string)$"go2cs: {ViewForm<E>(0, length, length, ViewUse.FieldView)}: {refusal}");

        if (window.IsNativeBacked)
            return builtin.NativeArrayPointer<E>(window.NativeElementAddressUnchecked(0), length, NativeSliceAnchors<E>.Of(window));

        return array<E>.AliasPointer(ElementAddressUnchecked(window, 0), length);
    }

    // Slicing through a nil array pointer is Go's nil dereference, before any bound is read.
    private static void RequireArrayPointer(Pointer? p)
    {
        if (p is null || p.IsNull)
            throw RuntimeErrorPanic.NilPointerDereference();
    }

    // The open form's checks and the count copy uses of it.
    private static long OpenFormCount(Pointer? p, long lo, long length, nint other)
    {
        RequireArrayPointer(p);

        if ((ulong)lo > (ulong)length)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(lo, length, length);

        return Math.Min(length - lo, other);
    }

    // The Go form a refusal names: N and E are the array's, the bounds the site's.
    private static string ViewForm<E>(long lo, long count, long length, ViewUse use) =>
        use switch
        {
            ViewUse.Slice => $"(*[{length}]{GoReflect.GoTypeName(typeof(E))})(p)[{lo}:{lo + count}]",
            ViewUse.Element => $"(*[{length}]{GoReflect.GoTypeName(typeof(E))})(p)[{lo}]",
            ViewUse.ArrayLoad => $"*(*[{length}]{GoReflect.GoTypeName(typeof(E))})(p)",
            ViewUse.ArrayStore => $"*(*[{length}]{GoReflect.GoTypeName(typeof(E))})(p) = v",
            ViewUse.FieldView => $"(*[{length}]{GoReflect.GoTypeName(typeof(E))})(unsafe.Pointer(&p.f))",
            _ => $"copy through (*[{length}]{GoReflect.GoTypeName(typeof(E))})(p)[{lo}:]"
        };

    // The view of `count` elements starting `lo` elements after p, with room for `capacity`. The bounds are checked
    // by the caller. p is resolved where it points and the view starts lo elements on, so a number the registry
    // knows keeps its answer for every lo.
    private static slice<E> Window<E>(Pointer p, long lo, long count, long capacity, long length, ViewUse use)
    {
        slice<E> window = Aliased<E>(p, lo, count, capacity, length, use, out ж<E>? unaliased);

        if (unaliased is null)
            return window;

        // V4. A write would land in the copy, so a destination is refused instead of written and lost.
        if (use is ViewUse.CopyDestination or ViewUse.ArrayStore)
            throw new PanicException((@string)$"go2cs: {ViewForm<E>(lo, count, length, use)} cannot write the Go value p points to: it is not an array of {GoReflect.GoTypeName(typeof(E))}, and a view of it is a copy");

        if (count == 0)
            return new slice<E>(Array.Empty<E>());

        if (GoSliceLimit.LongerThanAnySpan(count))
            throw RuntimeErrorPanic.RuntimeRaised($"go2cs: {ViewForm<E>(lo, count, length, use)}: length {count} exceeds the maximum slice length of this runtime");

        fixed (E* source = &unaliased.Value)
            return new slice<E>(new ReadOnlySpan<E>(source + lo, (int)count));
    }

    // The window that ALIASES what p points to (V1, V2, V3), or `unaliased`: the pointer to the first element where
    // nothing can be aliased (V4), for the caller to answer as its form requires.
    private static slice<E> Aliased<E>(Pointer p, long lo, long count, long capacity, long length, ViewUse use, out ж<E>? unaliased)
    {
        unaliased = null;

        // An element that holds references has no image at an address, with one exception: a C struct the converter
        // marked, over C memory (StructWindow, below). The converter refuses every other such element at the site; the
        // doors are public, so they refuse it too.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<E>())
            return StructWindow<E>(p, lo, count, capacity, length, use);

        // A zero-size element has no storage to view, so a length past any span is still a valid Go slice
        // (unsafe.Slice's exemption). Its capacity is its length.
        if (GoSliceLimit.IsZeroSize<E>() && GoSliceLimit.LongerThanAnySpan(count))
            return new slice<E>((nint)count);

        // V3 at once, and with no box: a number that carries nothing and that no Go value was ever registered at.
        if (p.m_retainedSource is null && ManagedPointerTokens.IsNeverRegistered((nuint)p.Value.Value) && !Q44RegistryCensus.Enabled)
            return slice<E>.OverNativeMemory((nuint)p.Value.Value + (nuint)lo * (nuint)Unsafe.SizeOf<E>(), (nint)count, (nint)capacity, null);

        ж<E> ptr = To<E>(p);

        // V1, an element of managed E storage: the pointer's own box, or the box a number resolved to.
        if (ptr.TryGetElementStorage(out E[]? elements, out nint first))
        {
            // `(*[4]int)(unsafe.Pointer(t))[:]`, t's first field that array: the window knows the storage alone, and this pointer knows t.
            if (use is ViewUse.Slice)
                HeldArrays.SettleAround(ptr);

            return ManagedWindow(elements, first, elements.Length - first, lo, count, capacity, length, use);
        }

        // What holds the storage still, for V2: the box a number resolved to, or the pointer's own box.
        object? holder = null;
        nuint held = 0;

        // An order token is a number that is no address: it is never viewed as memory (the copy below reads through
        // the box, which refuses a token by name).
        if (ptr.IsNative && !ManagedPointerTokens.IsTaggedToken(ptr.NativeAddress))
        {
            object? resolved = ManagedPointerTokens.Resolve(ptr.NativeAddress);

            if (resolved is null)
            {
                object? kept = NativeDerivation.Kept(ptr);

                // An address the registry does not know that was DERIVED from a Go value (unsafe.Add over a pointer
                // to it, an element of a view of it) is inside that value's storage, or was meant to be. Go's
                // capacity N-lo is no bound on it: `(*[1<<30]byte)(unsafe.Add(unsafe.Pointer(&v), 4))[:n]` would
                // read and write the heap past v. So the Go value answers for where its storage ends (V2 at an
                // interior address), and an address outside it is refused by name.
                if (NativeDerivation.HeldSource(kept) is not { } origin)
                {
                    // V3: C memory, or a number that carries nothing. Kept answers null for C memory alone, so no
                    // anchor is allocated for it. Nothing here knows where such memory ends, as in Go.
                    nuint address = ptr.NativeAddress + (nuint)lo * (nuint)Unsafe.SizeOf<E>();

                    return slice<E>.OverNativeMemory(address, (nint)count, (nint)capacity, NativeSliceAnchors<E>.For(kept));
                }

                if (origin.TryHeldExtent(out nuint start, out nuint end))
                {
                    if (ptr.NativeAddress < start || ptr.NativeAddress > end)
                        throw new PanicException((@string)$"go2cs: {ViewForm<E>(lo, count, length, use)}: p is outside the Go value it was derived from");

                    return HeldWindow<E>(kept!, ptr.NativeAddress, end - ptr.NativeAddress, lo, count, capacity, length, use);
                }

                // The Go value holds nothing still at this address (it cannot be pinned, or it has other storage
                // now): no window is cut over it, and the copy arm below answers.
            }
            else if (resolved is ж<array<E>> { IsNilPointer: false } arrayBox && arrayBox.ValueSlot is { IsMemoryWindow: false, Source: { } source } whole)
            {
                // V1, a Go array of E named by its own address (`unsafe.Pointer(&a)`, or that number): the address
                // is the array's element 0, so the view is a window on the array.
                return ManagedWindow(source, whole.Low, whole.Length, lo, count, capacity, length, use);
            }
            else
            {
                holder = resolved;
                held = ptr.NativeAddress;
            }
        }
        else if (!ptr.IsNative && !ptr.IsNilPointer && ptr.StorageKind is PointerStorage.Pinnable)
        {
            // A pointer to one E that is no element of an array (`unsafe.Pointer(&x)`, x an E): its number is the
            // pin moment, and the box is its own holder.
            holder = ptr;
            held = ж<E>.MemoryAddress(ptr);
        }

        // V2. The holder answers for the bytes it holds still from the address; nothing else is viewed.
        if (holder is IHeldStorage storage && storage.HeldBytesFrom(held) is var room and not 0)
            return HeldWindow<E>(holder, held, room, lo, count, capacity, length, use);

        // V2 over a Go slice's own array, through a pointer to another type: `(*page)(unsafe.Pointer(&buf[0]))`, or a pointer
        // moved from it by unsafe.Add. That cast pins the ARRAY (TryPinnedReinterpret), and no box above holds the bytes: the
        // element's own box pinned nothing. The view ends where the array ends, as unsafe.Slice's does (HeldObjectOf). As a
        // copy it lost every write without a panic, which left bbolt's pages without their keys and values.
        if (ptr.IsNative && !ManagedPointerTokens.IsTaggedToken(ptr.NativeAddress))
        {
            object? kept = NativeDerivation.Kept(ptr);

            if (HeldObjectOf(ptr, kept, out nuint origin, out nuint last) && ptr.NativeAddress >= origin && ptr.NativeAddress <= last)
                return HeldWindow<E>(kept ?? ptr, ptr.NativeAddress, last - ptr.NativeAddress, lo, count, capacity, length, use);
        }

        // An element or a field of an array held inline (`unsafe.Pointer(&x.f[i])`), and any place in a struct read over a Go
        // slice's bytes: the pointer names an address, but it is a box of its own that holds nothing. What holds the bytes is
        // the first box it was derived from that has a pin (V2), and over C memory alone there is none to ask (V3).
        nuint place = ptr.IsNative ? ptr.NativeAddress : ptr is INativeIdentity { NativeIdentityOrZero: var identity } ? identity : 0;
        object? anchored = ptr;

        // A field of an element of such an array, `&x.f[i].g`, has no address of its own to tell: the element's array has.
        if (place == 0 && ptr.StorageKind is PointerStorage.Pinnable && NativeDerivation.ViewUnder(ptr) is { } under)
            (place, anchored) = (ж<E>.MemoryAddress(ptr), under);

        if (place != 0 && !ManagedPointerTokens.IsTaggedToken(place))
        {
            object? root = ptr.IsNative ? NativeDerivation.Kept(ptr) : (anchored as INativeViewAnchor)?.AnchoredRoot;

            if (root is null)
                return slice<E>.OverNativeMemory(place + (nuint)lo * (nuint)Unsafe.SizeOf<E>(), (nint)count, (nint)capacity, null);

            if (HeldAround(root, place, out nuint end))
                return HeldWindow<E>(root, place, end - place, lo, count, capacity, length, use);
        }

        // A field of a struct that holds references, and those behind it that lie there as in Go: held still, as for unsafe.Slice
        // (FieldSlice). A longer view would show bytes that are not Go's and lose what is written to it. It was made as a copy,
        // with nothing said, over `struct{ Kind uint8; Tag [3]uint8; Name string }`: [1 0 0 0] for [1 2 3 4].
        // Another element type than the first field's makes the conversion above an order token, which names no box; p has the box it came from. A view that is
        // kept (FieldView) stays the field's own pointer, whose number is the field's (ReinterpretedArrayBox).
        object? holds = use is ViewUse.FieldView ? null : !ptr.IsNative ? ptr : NamesAManagedSourceAtOffsetZero(p, out IGoReflectBox? variable) ? FieldPlaces.FirstHeldField(variable!) : null;

        if (holds is not null && count > 0 && ReinterpretAliasing.UltimateRoot(holds) is IFieldHolder field)
        {
            nuint wanted = (nuint)(lo + count) * (nuint)Unsafe.SizeOf<E>();

            if (field.HoldField(holds, wanted) is { } hold)
            {
                if (hold.End - hold.Address >= wanted)
                    return HeldWindow<E>(hold, hold.Address, hold.End - hold.Address, lo, count, capacity, length, use);

                if (use is ViewUse.Slice or ViewUse.CopySource or ViewUse.ArrayLoad)
                    throw new PanicException((@string)$"go2cs: {ViewForm<E>(lo, count, length, use)} passes the end of the field p points to: its struct holds references or keeps an array apart, and what Go has behind the field is not there");
            }
        }

        unaliased = ptr;

        return default;
    }

    // ---- door B's reference elements: the native struct window (docs/phase4/DESIGN-array-pointer-doors.md 23.4, 23.8) ----
    //
    // `(*[N]E)(p)[lo:hi]`, `(*[N]E)(p)[i]` and `*(*[N]E)(p)`, E a C struct the converter marked (GoCgoStructAttribute:
    // cmd/cgo's struct for a C struct with a pointer field), p C memory. This is V3 alone, at E's GO stride: the
    // window is golib's native struct window (slice<E>.OverNativeStructMemory), whose elements are read by value and
    // reached through their pointers, never by a ref or a span. Nothing else is viewed:
    //
    //   - an E outside the class (unmarked, or marked and holding a shape with no image in memory), by name;
    //   - a p that names Go memory (a Go value of such an E holds managed references, so no Go storage has its C
    //     image), by name;
    //   - the field view (`(*[N]E)(unsafe.Pointer(&p.f))`), which reaches no C memory here, by the old text.
    //
    // The other forms answer through the window: an element's box is a native box at p + i*size (ElementAddressUnchecked),
    // a load copies out of the window (copy decodes), and a store, a copy into it and ElementRef's whole-element ref are
    // refused by golib's window, by name.
    private static slice<E> StructWindow<E>(Pointer p, long lo, long count, long capacity, long length, ViewUse use)
    {
        string form = ViewForm<E>(lo, count, length, use);

        if (use is ViewUse.FieldView || !NativeStructMarshal.IsCgoStruct(typeof(E)))
            throw new PanicException((@string)$"go2cs: {form}: an element that holds references cannot be viewed at an address");

        if (NativeStructMarshal.CgoValueDecodeRefusal(typeof(E)) is { } reason)
            throw new PanicException((@string)$"go2cs: {form}: {GoReflect.GoTypeName(typeof(E))} cannot be viewed in C memory: {reason}");

        nuint number = (nuint)p.Value.Value;
        object? kept = NativeDerivation.Kept(p.m_retainedSource);

        // C memory: a number the registry does not know, that names user memory and no Go memory, derived from no Go
        // value. The same test as ElementRef's fast path, and V3's (HeldSource null).
        if (ManagedPointerTokens.IsTaggedToken(number) || ManagedPointerTokens.NamesNoUserMemory(number) || ManagedPointerTokens.Resolve(number) is not null ||
            GoPointerWords.NamesGoMemory(number) || NativeDerivation.HeldSource(kept) is not null)
        {
            throw new PanicException((@string)$"go2cs: {form}: p does not point to C memory, and a C struct that holds a pointer word is viewed only there (a Go value of it holds managed references, not C's words)");
        }

        nuint address = number + (nuint)lo * (nuint)GoReflect.GoSizeOf(typeof(E));

        return slice<E>.OverNativeStructMemory(address, (nint)count, (nint)capacity, NativeSliceAnchors<E>.For(kept));
    }

    // A window on the bytes of a Go value its box holds still (V2): `room` bytes exist from `address` to the end of
    // the storage the holder pinned. The window is anchored on the holder, whose pin keeps the bytes where they are.
    private static slice<E> HeldWindow<E>(object holder, nuint address, nuint room, long lo, long count, long capacity, long length, ViewUse use)
    {
        nuint size = (nuint)Unsafe.SizeOf<E>();
        long remain = (long)(room / size) - lo;

        if (count > remain)
            throw new PanicException((@string)$"go2cs: {ViewForm<E>(lo, count, length, use)} would pass the end of the Go value p points to ({Math.Max(remain, 0)} elements of it remain)");

        return slice<E>.OverNativeMemory(address + (nuint)lo * size, (nint)count, (nint)Math.Min(capacity, remain), NativeSliceAnchors<E>.For(holder));
    }

    // A window on a Go array of E: `available` elements exist from the pointer's element to the array's end.
    private static slice<E> ManagedWindow<E>(E[] elements, nint first, nint available, long lo, long count, long capacity, long length, ViewUse use)
    {
        long remain = available - lo;

        if (count > remain)
            throw new PanicException((@string)$"go2cs: {ViewForm<E>(lo, count, length, use)} would pass the end of the Go array p points into ({Math.Max(remain, 0)} elements remain)");

        nint low = first + (nint)lo;

        return new slice<E>(elements, low, low + (nint)count, low + (nint)Math.Min(capacity, remain));
    }

    // Whether p came straight from a mint over a MANAGED box and holds an address for it: FromBox, FromBoxObject or
    // FromPinnedBox over storage that has one. Such a pointer names its source at offset 0 by construction, because
    // every derivation replaces the source (Add carries the native box NativeDerivation.Moved made). A zerobase
    // pointer, a native alias, a func's word and a token (tagged; its arithmetic keeps the source, see Add) are not this case.
    private static bool NamesAManagedSourceByAddress(Pointer p, [NotNullWhen(true)] out IGoReflectBox? source)
    {
        source = p.m_retainedSource as IGoReflectBox;

        return source is { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false } && !ManagedPointerTokens.IsTaggedToken((nuint)p.Value.Value) && !GoFuncCookie.IsCookie((nuint)p.Value.Value);
    }

    // Whether p names its MANAGED source at offset 0, by address (NamesAManagedSourceByAddress) or by the source's own
    // ORDER TOKEN: a pointee that holds a reference has no address, so its mint is the token, and token arithmetic keeps
    // the source (see Add), so only the token itself, never a sum on it, is offset 0. The same test FromNumber's
    // reinterpret step makes of a resolved token.
    private static bool NamesAManagedSourceAtOffsetZero(Pointer p, [NotNullWhen(true)] out IGoReflectBox? source) =>
        NamesAtOffsetZero(p.m_retainedSource, (nuint)p.Value.Value, out source);

    private static bool NamesAtOffsetZero(object? carried, nuint number, [NotNullWhen(true)] out IGoReflectBox? source)
    {
        source = carried as IGoReflectBox;

        if (source is not { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false })
            return false;

        return !ManagedPointerTokens.IsTaggedToken(number) || ManagedPointerTokens.CurrentToken(source) == number || ManagedPointerTokens.IsHeldWord(source, number);
    }

    // Whether p names a number field of a value that holds references, whose number is its place there (FieldPlaces.cs).
    private static bool NamesAPlace(Pointer p) => NamesAManagedSourceAtOffsetZero(p, out IGoReflectBox? source) && FieldRefBox.NumbersItsPlace(source);

    // The number a derivation from p starts at (design 10.1): for a pointer that names a managed box by address, the
    // box's OWN number, asked now. The box's number conversion is the pin moment: it holds pinnable storage still
    // for the box's lifetime, records it, and answers the address that now holds (or the order token, for a pointee
    // that holds a reference and so has no address). The stored number is used as it is when the box is already
    // pinned there, which is every FromPinnedBox mint, and for every other pointer but reflect's to a slice's first element
    // (FromFirstElement), whose number is the slice's.
    private static uintptr BaseOf(Pointer p)
    {
        if (!NamesAManagedSourceByAddress(p, out IGoReflectBox? source))
            return ManagedPointerTokens.IsElementWord(p.m_retainedSource, (nuint)p.Value.Value) ? (uintptr)((IGoReflectBox)p.m_retainedSource!).NativeArgumentAddress() : p.Value;

        if (source is INilPointer pinned && pinned.IsPinnedAt((nuint)p.Value.Value))
            return p.Value;

        return (uintptr)source.NativeArgumentAddress();
    }

    // unsafe.Add's body. Three rules beyond the sum:
    //
    //   over NIL it answers the offset as a number, as Go does (`unsafe.Add(nil, n)` is the address n; it answered
    //   nil here until 2026-11-14). Offset 0 over nil is still nil: the zero address is the nil pointer;
    //
    //   the BASE is BaseOf(ptr), so a pointer minted by FromBox is derived from where its storage is held, not from
    //   a number read before anything held it;
    //
    //   the SOURCE is kept. For an address, the moved pointer carries a native box at the new value that retains
    //   what ptr carried (NativeDerivation.Moved). For a TOKEN (a source that holds a reference has no address) the
    //   sum is token arithmetic, which the conversion answers by the alias walk over the token's own box; that box
    //   is found through a weak record, so the moved pointer keeps it, or the struct could be collected while the
    //   pointer that Go says keeps it alive is still in use.
    internal static Pointer Moved(Pointer? ptr, nuint offset)
    {
        if (ptr is null || ptr.IsNull)
            return new Pointer((uintptr)offset);

        // Elements that are themselves arrays do not follow one another here, so the sum would read past element i's own
        // backing: a step that leaves the element goes to its sibling, and the rest of the offset is taken from there.
        IArrayElementStep? element = NamesAManagedSourceAtOffsetZero(ptr, out _) ? ptr.m_retainedSource as IArrayElementStep : null;

        if (element?.StepToSibling(offset, out nuint remainder) is { } sibling)
        {
            Pointer stepped = FromBoxObject(sibling);
            return remainder == 0 ? stepped : Moved(stepped, remainder);
        }

        // A pointer already moved, the step of a walk: it knows its source and the source's memory.
        if (ptr.m_retainedSource is NativeBox<byte> before && before.NativeAddress == (nuint)ptr.Value.Value &&
            NativeDerivation.HeldFieldOf(before.RetainedSource) is { } field && !field.Extent.Covers(before.NativeAddress + offset, 1) &&
            PlaceMoved((INilPointer)before, offset, field.Pointer, field.Extent.Covers(before.NativeAddress + offset, 0)) is { } beyond)
            return beyond;

        if (ptr.m_retainedSource is NativeBox<byte> step && step.NativeAddress == (nuint)ptr.Value.Value && step.Onward(step.NativeAddress + offset, Pointee<byte>.Instance) is NativeBox<byte> next)
            return new Pointer((uintptr)next.NativeAddress, next);

        // A number field of a struct that holds references, `unsafe.Add(unsafe.Pointer(&t.n), -8)`: no box can pin the struct,
        // so the moved pointer named an address nothing held, and the bytes there were in the CLR's order and not Go's. The
        // hold that unsafe.Slice takes on such a field (FieldHold.cs) keeps it still and knows where its bytes end.
        // Past them the pointer names another field, by its place in Go's layout, as a pointer moved from the struct does.
        if (HeldField(ptr) is { } hold)
            return (hold.Extent.Covers(hold.Address + offset, 1) ? null : PlaceMoved((INilPointer)hold.Pointer, offset, hold.Pointer, hold.Extent.Covers(hold.Address + offset, 0))) ??
                   FromBox(new NativeBox<byte>(hold.Address + offset, retainedSource: hold));

        nuint value = (nuint)BaseOf(ptr).Value + offset;

        // An array that holds references has no address, and its token counts the outer slice's elements, not bytes, so a sum
        // names nothing past element 0: a step inside it goes to its own element.
        if (offset != 0 && ManagedPointerTokens.IsTaggedToken(value) && element?.StepInto(offset, out nuint inside) is { } inner)
        {
            Pointer stepped = FromBoxObject(inner);
            return inside == 0 ? stepped : Moved(stepped, inside);
        }

        if (NativeDerivation.Moved(ptr.m_retainedSource, value) is { } moved)
            return FromBox(moved);

        if (ManagedPointerTokens.IsTaggedToken(value) && NativeDerivation.Kept(ptr.m_retainedSource) is { } kept)
            return new Pointer((uintptr)value, kept);

        return new Pointer((uintptr)value);
    }

    // The pointer `offset` bytes from a number field's place. Null where the field has no place, since its struct's layout in Go
    // is not known here: its number is an address then, and the moved pointer keeps the field, whose hold refuses the read. A
    // pointer `atEnd` of the field is the next number field where there is one, and else the end, which a program may compare with.
    private static Pointer? PlaceMoved(INilPointer from, nuint offset, object field, bool atEnd) =>
        from.Number() is var place && ManagedPointerTokens.IsTaggedToken(place) && (!atEnd || FieldPlaces.HoldAt(unchecked(place + offset), out _) is not null)
            ? new Pointer((uintptr)unchecked(place + offset), field) : null;

    // The hold on the number field ptr points at, or null for every pointer whose own box can hold its storage.
    private static FieldHold? HeldField(Pointer ptr) =>
        ptr.m_retainedSource is IFieldHolder source && (source.FieldSource is not null || source is IHeldElement { HeldStorage: not null }) && NamesAManagedSourceByAddress(ptr, out _) &&
        ReinterpretAliasing.UltimateRoot(source) is IFieldHolder field
            ? field.HoldField(source)
            : null;

    // The number Moved measures a move from: P's own, where its storage is held.
    internal static nuint NumberOf(Pointer? ptr) => ptr is null || ptr.IsNull ? 0 : (nuint)BaseOf(ptr).Value;

    // P itself, or, for a field that only a hold keeps still, the pointer to it that carries the hold: a number read from the
    // one it answers stays the field's.
    internal static Pointer Held(Pointer ptr) => ptr is not null && !ptr.IsNull && HeldField(ptr) is not null ? Moved(ptr, 0) : ptr!;

    // The word a Go FUNC value answers when it is read AS a word -- `*(*unsafe.Pointer)(unsafe.Pointer(&f))`,
    // emitted for a func-typed f. Go's func value is one pointer (to a funcval); a managed one is a
    // delegate with no address, so the word is its GoFuncCookie: carried by native code as an lParam and
    // resolved back to the same delegate by the `*(*func())(unsafe.Pointer(&word))` read (golib's
    // Reinterpret). A nil func is Go's zero word. It carries no retained source on purpose: a cookie is a
    // NUMBER in Go's sense, and like a uintptr it does not keep the func alive.
    public static Pointer OfFunc(Delegate? fn)
    {
        return fn is null ? Nil : new Pointer(GoFuncCookie.Of(fn));
    }

    // Go's `*(*unsafe.Pointer)(unsafe.Pointer(&f)) = p` for a func variable f of type F (funcWordOperations.go, w4;
    // TC-13, 2026-11-20): f's word becomes p. A managed func value is a delegate, and the word it answers is its
    // GoFuncCookie (OfFunc above), so a p that IS a func word -- one func value's word copied into another -- is that
    // func, and 0 is the nil func. Any other word is Go's funcval pointer, whose fn names code by a PC, or C memory.
    // go2cs has no func a PC names before cgo callbacks (Phase 5), so that store is refused by name. It is never stored
    // as a nil func: the emission this replaces wrote p into a fresh box and left f nil, silently.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static F FuncOfWord<F>(Pointer? p) where F : Delegate
    {
        nuint word = p is null ? 0 : (nuint)(uintptr)p;

        if (word == 0)
            return null!;

        if (GoFuncCookie.IsCookie(word))
            return GoFuncCookie.Func<F>(word);

        throw RuntimeErrorPanic.RuntimeRaised(FuncOfWordText);
    }

    private const string FuncOfWordText = "func word store: the pointer stored as a func value's word is not a func value's word (a funcval whose fn is a code PC, or C memory), and go2cs binds no func to such a word before cgo callbacks, so the store is refused";

    // Go's `*(*F)(e) = fn` for a func type F and an unsafe.Pointer VALUE e (docs/phase4/DESIGN-interior-pointer-root.md
    // 4.8 B1 and 10.4). The store's own type says the VALUE is a func. It does not say what e names, and a managed
    // func is a reference while Go's is one word, so what is stored is decided here, at run time, by what e names:
    //
    //   a WORD: C memory, or Go memory that holds no reference (a `uintptr` variable, a field of a struct of
    //   numbers, an element of a word array). The func's word is stored (GoFuncCookie), through the same conversion
    //   `*(*uintptr)(e) = word` takes. This is ccgo's function-pointer table (modernc.org/sqlite, vfs/patches64.go);
    //
    //   a FUNC: a func variable, or a func field or element inside a value that holds references. The func itself is
    //   stored, as the slot's own delegate type (a named func type's variable takes a func stored as the unnamed
    //   type, as it does in Go);
    //
    //   a `uintptr` field or element inside a value that holds references: the word, through its alias.
    //
    // Anything else is refused by name, and no arm writes 8 bytes over a reference. The emission this replaces,
    // `To<F>(e).Value = fn`, was a native box over a delegate: a managed reference written into raw memory.
    //
    // LIFETIME. A word does not keep its func alive, as a uintptr does not in Go. A static function's word is good
    // for the life of the process. A closure's word is good while something else holds the closure; after that it
    // names no live func and a call through it is refused by name (GoFuncCookie.ResolveAs).
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static void StoreFunc(Pointer? e, Delegate? fn)
    {
        if (e is null || e.IsNull)
            throw go.golib.RuntimeErrorPanic.NilPointerDereference();

        nuint number = (nuint)BaseOf(e).Value;

        // An address: memory with no reference in it. The word store.
        if (!ManagedPointerTokens.IsTaggedToken(number))
        {
            To<uintptr>(e).Value = (uintptr)GoFuncCookie.Of(fn);
            return;
        }

        // A token: a value that holds a reference has no address, and the number names its box (and, moved, an
        // offset into it). The slot is the one Go's layout puts there.
        nuint offset = 0;
        object? root = ManagedPointerTokens.Resolve(number);

        if (root is null && ManagedPointerTokens.IsTokenArithmetic(number))
            root = ManagedPointerTokens.ResolveArithmeticBase(number, out offset);

        if (root is null)
            throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer func store: the pointer names no live Go value");

        object? slot = GoReflect.ResolveInteriorFuncSlot(root, offset, out Type? slotType, out string shape);

        if (slot is ж<uintptr> word)
        {
            word.Value = (uintptr)GoFuncCookie.Of(fn);
            return;
        }

        if (slot is IUntypedSlotAccess func && slotType is not null)
        {
            // The slot's own delegate type: a func of another type is stored as Go's word calls it (GoFuncViews), and
            // one that cannot be called so is refused by name there.
            if (func.TryStoreThrough(GoFuncViews.As(fn, slotType)))
                return;
        }

        throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer func store: the pointer names neither a func nor a word (" + root.GetType().Name + " +" + offset + ":" + shape + ")");
    }

    // ---- the bare-unsafe.Pointer primitives' recovery and through-ops (I5) ----

    // The referent this pointer can store/load through: the retained box first; else whatever the
    // provenance/token registry can recover for the number (a pointer-parameter mint's pinned
    // registration, a reflect projection's token) — validate-on-read protected, so a stale entry
    // never answers.
    private object? ResolveReferent()
    {
        if (m_retainedSource is not null)
            return m_retainedSource;

        return IsNull ? null : ManagedPointerTokens.Resolve(Value.Value);
    }

    // What this pointer is compared and hashed by: the referent, or for a number computed from a Go value's address the place in
    // that value, so that `unsafe.Pointer(uintptr(unsafe.Pointer(&s[0])) + 8) == unsafe.Pointer(&s[1])`.
    private object? Identified => Referent ?? (IsNull ? null : PinnedRuns.PlaceOf(Value.Value));

    // ---- W1 / W2 / W3: a *unsafe.Pointer load and store over a WORD (docs/phase4/DESIGN-cgo-phase3-marshaling.md,
    //      18.3 to 18.7, cure S-B1) ----
    //
    // The converter emits `*p` as LoadWord(p) and `*p = v` as StoreWord(p, v) when p's static type is *unsafe.Pointer, and
    // the hand-owned atomic doors take SwapWord and CompareAndSwapWord over a native slot. Over a box that holds a CLR
    // Pointer slot (a variable, a field or an element typed unsafe.Pointer) the slot is the value, as before. Over a native
    // box, the slot is a WORD:
    //
    //   GO MEMORY (a word of a Go value a pin holds still: the reinterpret `(*unsafe.Pointer)(unsafe.Pointer(&w))`): the
    //   store writes the referent's number, taken through the PINNING projection (BaseOf: a pinned address, or an order
    //   token), never a FromBox mint's transient number; golib's word table records the referent for the slot, which
    //   keeps it alive and pinned while the word is published (GoPointerWords). The load answers the referent whose
    //   entry matches the word, and a number where none does.
    //
    //   C MEMORY alone: the word is a number. A Go pointer stored there is refused by name (C memory must not hold a Go
    //   pointer), and a word read there that names Go memory is refused by name (its storage may have moved).
    //
    // Before this, `p.Value` went through the reference floor's exemption and stored a CLR REFERENCE in the word, which
    // the collector does not trace (found 2026-11-16); the exemption is deleted with this door (W4).

    private const string InterfaceWordReadText = "unsafe.Pointer conversion: the pointer is the type word of an interface, which can be compared and not read";
    private const string StoreUnheldText = "unsafe.Pointer store: the stored pointer's storage can be neither pinned nor tokened";
    private const string StoreIntoCText = "unsafe.Pointer store: storing a Go pointer into C memory is refused (C memory must not hold a Go pointer)";
    private const string LoadFromCText = "unsafe.Pointer load: a Go pointer read out of C memory is refused (C memory must not hold a Go pointer)";

    // The projection: the number a store writes for v, and the referent the word's entry keeps. A pointer with no referent
    // is a number and keeps nothing. With `check`, a referent whose number names nothing held still is refused by name.
    private static nuint ProjectWord(Pointer? v, out object? referent, bool check)
    {
        referent = null;

        if (v is null || v.IsNull)
            return 0;

        nuint word = (nuint)BaseOf(v).Value;
        referent = v.ResolveReferent();

        if (referent is null || word == 0)
        {
            referent = null;
            return word;
        }

        if (!GoPointerWords.NamesHeldStorage(referent, word))
        {
            if (check)
                throw RuntimeErrorPanic.RuntimeRaised(StoreUnheldText);

            referent = null;
        }

        return word;
    }

    // Whether v names Go memory, for a store into C memory: a referent other than C memory alone, or a number the
    // registry, a live pin or the tag calls Go memory.
    private static bool NamesGoMemory(object? referent, nuint word) =>
        (referent is not null && !GoPointerWords.IsCMemoryAlone(referent)) || GoPointerWords.NamesGoMemory(word);

    // The LOADED word (interiorPointerMintCensus's FromWord row): the number is what StoreWord stored in the slot, the
    // BaseOf projection of the stored pointer: a pinned address (pinned by the slot's bag entry for as long as the word is
    // stored) or an order token (the referent is the entry's), never FromBox's transient number. A number with no referent
    // is read from a slot of C memory, and from a word of Go memory with NO entry: a raw uintptr store, or entries cleared
    // by a copy from untabled storage.
    private static Pointer FromWord(nuint word, object? referent) =>
        word == 0 ? Nil : referent is null ? new Pointer((uintptr)word) : new Pointer((uintptr)word, referent);

    private static void RequireSlot(ж<Pointer>? p)
    {
        if (p is null || p.IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();
    }

    // ---- G1: a word that IS a Go pointer-shaped variable ----
    //
    // `*(*unsafe.Pointer)(p)` where p names a variable whose type is a pointer, a map, a channel or a func: Go reads and
    // writes the variable's one machine word. A managed variable of those types holds a CLR reference, so it has no
    // address and no word of bytes; its pointer is an order token, and the word conversion over that token is a native
    // box that holds nothing still (Unheld). The converter folds the form when it can see `&x` (FromPinnedBox); reflect
    // hides it (`reflect.New(t).UnsafePointer()`, `Value.Addr().UnsafePointer()`), and json-iterator's OptionalEncoder
    // and sortKeysMapEncoder take exactly that route.
    //
    // The answer is a view of the VARIABLE, minted by `(*unsafe.Pointer)(p)` (To) when p's number is the order token of a
    // live box of such a type (a registry entry at that very number, so offset 0 by construction) and read by the word
    // doors where they would otherwise refuse the slot as Unheld. A load reads
    // the held value and projects it as the fold does: a held pointer is FromPinnedBox of that pointer, a held map,
    // channel or func is nil or not, and carries the value. A store writes back the live Go object the stored pointer
    // names whose type the variable accepts (To<X>(v) at offset 0: its retained source, or a live registrant at its
    // number), and is refused by name otherwise. A pointer-shaped FIELD or ELEMENT is the same variable reached through
    // the interior walk, at offset 0 of a live registrant or at a token plus an offset (json-iterator's OptionalEncoder,
    // OptionalDecoder and its map encoders and decoders over `ptr + field.Offset`). Not changed: the word's NUMBER for a
    // held map, channel or func, which is an identity of the boxed value rather than Go's header address.
    //
    // Amended 2026-12-14 (P5 step 2, claude/p5-field-word-view; COORD 20261214T122302Z): the FIELD and ELEMENT reach
    // replaces "Not changed: a pointer variable reached at an offset", and IsPointerShapedVariable admits a NAMED map or
    // channel type by its Go kind. Guarded by ReflectPointerWordView (fieldWords) and AtlasNamedRefusals.

    private const string VariableStoreText = "unsafe.Pointer store: the stored pointer names no live Go object the pointer-shaped variable can hold";

    private const string InterfaceWordStoreText = "unsafe.Pointer store: the type word of an interface cannot be stored alone; store the interface";
    private const string HeaderWordStoreText = "unsafe.Pointer store: the data word of a slice or a string cannot be stored alone; store the slice or the string";

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<Type, bool> s_pointerShaped = new();

    // Whether box is a live ж<X> with X a pointer, map, channel or func type: a variable whose Go value is one word.
    private static bool IsPointerShapedVariable(object box) =>
        box is IUntypedSlotAccess and INilPointer { IsNilPointer: false } && s_pointerShaped.GetOrAdd(box.GetType(), static type =>
        {
            for (Type? t = type; t is not null; t = t.BaseType)
            {
                if (!t.IsGenericType || t.GetGenericTypeDefinition() != typeof(ж<>))
                    continue;

                Type x = t.GetGenericArguments()[0];

                if (typeof(Delegate).IsAssignableFrom(x))
                    return true;

                // An interface's FIRST word says which type it holds (2026-12-22, protobuf's `p.Apply(f).Elem().IsNil()` over a
                // oneof field): it is read, to be tested for nil and compared (InterfaceTypeWord), and never stored.
                if (IsInterfaceVariable(x))
                    return true;

                // A NAMED map or channel type (`type Labels map[string]int`) converts to a struct over the map or channel,
                // so its Go kind, not its C# shape, says it is one word, served as the map's or channel's is: its nil test and
                // the reflect map pulls json-iterator hands it to. Read back as the map through a variable, it stops as an unnamed
                // map's does. A named POINTER type (`type P *T`) is a struct over the pointer in the same way.
                int kind = go.GoReflect.KindOf(x);

                // A slice's or a string's FIRST word is its data pointer (2026-12-22, protobuf's `p.Apply(f).Elem().IsNil()`,
                // asked of every repeated field): it is read, and a store that would change it is refused (StoreVariable).
                if (kind is go.GoReflect.Map or go.GoReflect.Chan or go.GoReflect.Slice or go.GoReflect.String)
                    return true;

                if (go.GoReflect.TryNamedPointerWrapper(x, out _, out _))
                    return true;

                if (!x.IsGenericType)
                    return false;

                Type d = x.GetGenericTypeDefinition();
                return d == typeof(ж<>) || d == typeof(map<,>) || d == typeof(channel<>);
            }

            return false;
        });

    // `(*unsafe.Pointer)(p)` over the order token of a live pointer-shaped variable: the view, a native box over the token
    // that keeps the variable. Null for any other T or number, and where a live unsafe.Pointer variable is registered at
    // the number, which is the conversion's own exact alias. Minted here, ahead of the number conversion, because a
    // variable at element or field 0 shares its number with the container, whose interior walk refuses the conversion.
    private static ж<T>? PointerVariableView<T>(nuint number, object? carried = null)
    {
        if (typeof(T) != typeof(Pointer))
            return null;

        return PointerVariableAt(number, carried) is { } view ? (ж<T>)(object)view : null;
    }

    // The view's resolution, kept out of the generic door so Native AOT compiles it once rather than per T. A number a
    // live box is registered at names that box or, through the interior walk at offset 0, its first field or element; a
    // token plus an offset (json-iterator's `unsafe.Pointer(uintptr(ptr) + field.Offset)`) names the node the walk lands
    // on at that offset, the resolution reflect.NewAt makes (GoReflect.ResolveNewAtPointee). Either answers only where
    // the node is a pointer-shaped variable: a node typed unsafe.Pointer is the conversion's own exact alias and is
    // served by the number conversion, and every other node is refused there as before.
    private static NativeBox<Pointer>? PointerVariableAt(nuint number, object? carried)
    {
        if (!ManagedPointerTokens.IsTaggedToken(number))
            return null;

        object? variable = null;

        if (ManagedPointerTokens.Resolve(number) is not null)
        {
            if (ManagedPointerTokens.ResolveWhere(number, static box => box as ж<Pointer>) is not null)
                return null;

            variable = ManagedPointerTokens.ResolveWhere(number, static box => IsPointerShapedVariable(box) ? box : null) ??
                       ManagedPointerTokens.ResolveWhere(number, static box => PointerShapedNodeAt(box, 0));
        }

        // A number can be both a registrant and its block's token plus an offset: a box registered for a field the walk
        // from that box cannot leave (a zero-size field just before the pointer) must not hide the field the block's own
        // walk reaches, so the arithmetic resolution is asked whenever the registrants answered nothing.
        if (variable is null && ManagedPointerTokens.IsTokenArithmetic(number) &&
            ManagedPointerTokens.ResolveArithmeticBase(number, out nuint offset) is not null)
        {
            variable = ManagedPointerTokens.ResolveWhere(number - offset, box => PointerShapedNodeAt(box, offset));
        }

        // Element i of a slice, `&s[0]` plus i strides: json-iterator reads `*(*unsafe.Pointer)(ptr)` at each element of a
        // []*T or a []map[K]V. The walks above go down from a registered box and never across to its sibling.
        if (variable is null && ElementStorages.Element(number, out nuint remainder) is { } element)
            variable = remainder == 0 && IsPointerShapedVariable(element) ? element : PointerShapedNodeAt(element, remainder);

        // The object the pointer itself keeps, where the table has none.
        if (variable is null && ManagedPointerTokens.CarriedAt(carried, number, out nuint within) is { } own)
            variable = PointerShapedNodeAt(own, within);

        // A number further on in one of these: the view keeps the box and the place, and a load reads the number there.
        if (variable is null && ManagedPointerTokens.IsTokenArithmetic(number))
            variable = NumberHolderAt(number, carried);

        return variable is null ? null : new NativeBox<Pointer>(number, retainedSource: variable, aliasesAnOrderToken: true);
    }

    private static NumberPlace? NumberHolderAt(nuint number, object? carried)
    {
        if (ManagedPointerTokens.CarriedAt(carried, number, out nuint within) is { } own && go.GoReflect.TryReadNumberWord(own, within, out _))
            return new NumberPlace(own, within);

        if (ManagedPointerTokens.ResolveArithmeticBase(number, out nuint offset) is not null &&
            ManagedPointerTokens.ResolveWhere(number - offset, box => go.GoReflect.TryReadNumberWord(box, offset, out _) ? box : null) is { } holder)
            return new NumberPlace(holder, offset);

        return ElementStorages.Element(number, out nuint remainder) is { } element && go.GoReflect.TryReadNumberWord(element, remainder, out _) ? new NumberPlace(element, remainder) : null;
    }

    // What the view of a number inside a variable keeps: not the variable alone, whose own first word may be a pointer.
    private sealed record NumberPlace(object Box, nuint Offset);

    // The alias box of the pointer-shaped node Go's layout puts exactly at base + offset, or null.
    private static object? PointerShapedNodeAt(object box, nuint offset) =>
        go.GoReflect.ResolveInteriorAlias(box, offset, typeof(Pointer), out _, out object? terminal) is null &&
        terminal is not null && IsPointerShapedVariable(terminal) ? terminal : null;

    // The variable a word slot is a view of, for a slot the word doors would refuse as Unheld.
    private static bool TryPointerVariable(ж<Pointer> p, [NotNullWhen(true)] out IUntypedSlotAccess? variable)
    {
        variable = p is NativeBox<Pointer> { RetainedSource: { } source } && IsPointerShapedVariable(source) ? (IUntypedSlotAccess)source : null;
        return variable is not null;
    }

    // The word of a slot that nothing holds still, where the variable there holds a number and no pointer: an int field of a
    // struct that holds a reference elsewhere, or such a struct that begins with one. Read from the variable, never at the address.
    private static bool TryNumberWord(ж<Pointer> p, out nuint word)
    {
        word = 0;

        if (p is not NativeBox<Pointer> { RetainedSource: { } carried } slot)
            return false;

        if (carried is NumberPlace place)
            return go.GoReflect.TryReadNumberWord(place.Box, place.Offset, out word);

        return NamesAtOffsetZero(carried, slot.NativeAddress, out IGoReflectBox? variable) &&
               go.GoReflect.TryReadNumberWord(variable, 0, out word);
    }

    private static Pointer LoadVariable(IUntypedSlotAccess variable)
    {
        if (!variable.TryLoadThrough(out object? held))
            return Nil;

        Type type = ((IReinterpretSource)variable).PointeeType;

        return !IsInterfaceVariable(type) ? OfWordValue(held) : held is null ? Nil : OfTypeWord(InterfaceTypeWord.Of(type, go.GoReflect.GoDynamicTypeOf(held)));
    }

    /// <summary>The first word of a variable of the interface type <typeparamref name="T"/>, <c>*(*unsafe.Pointer)(unsafe.Pointer(&amp;i))</c>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer OfInterface<T>(T value) =>
        value is null ? Nil : OfTypeWord(InterfaceTypeWord.Of(typeof(T), go.GoReflect.GoDynamicTypeOf(value)));

    private static bool IsInterfaceVariable(Type type) => type == typeof(object) || type.IsInterface;

    private static Pointer OfTypeWord(InterfaceTypeWord word) => new((uintptr)ManagedPointerTokens.IdentityToken(word), word);

    // The first word of an interface that is not nil: Go's *itab, or the *_type of an `any`. go2cs keeps neither, so this names
    // the pair of the interface's type and the type of the value in it, one object for each pair, as Go has one itab. It is not
    // nil, equals the word of another such interface, and names no memory. Two array types that differ in length alone are one.
    private sealed class InterfaceTypeWord
    {
        private static readonly System.Collections.Concurrent.ConcurrentDictionary<(Type Interface, Type Held), InterfaceTypeWord> s_words = new();

        internal static InterfaceTypeWord Of(Type type, Type held) => s_words.GetOrAdd((type, held), static _ => new InterfaceTypeWord());
    }

    /// <summary>
    /// The word a pointer-shaped Go VALUE answers -- a pointer, a map, a channel or a func, whose Go value is one machine
    /// word: what <c>*(*unsafe.Pointer)(unsafe.Pointer(&amp;x))</c> reads from a variable holding it (G1, LoadVariable). A nil
    /// value is Go's zero word. A held pointer is FromPinnedBox of that pointer; a held map, channel or func carries the
    /// value, which a store through a variable's word writes back (StoreVariable). reflect's linkname bridges mint a new
    /// map's word here (GoLinknameMakemap), so the word a store then writes is the one a load reads.
    /// </summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer OfWordValue(object? held)
    {
        if (go.GoReflect.IsNilGoValue(held))
            return Nil;

        // The first word of a slice or a string: &s[0] (the zerobase where s has no capacity), and the first byte.
        if (held is IGoReflectSlice elements)
            return FromInterfaceWord(elements.ReflectElementZero());

        if (IsGoString(held!))
        {
            @string text = held is @string plain ? plain : go.GoReflect.TryConvertTo(held, typeof(@string), out object? converted) ? (@string)converted! : default;
            return text.Length == 0 ? Nil : FromInterfaceWord(StringData(text));
        }

        // The fold's projection of `*(*unsafe.Pointer)(unsafe.Pointer(&pp))`: FromPinnedBox(pp).
        if (held is INilPointer pointer)
        {
            // Of a named pointer type, `type P *T`, the pointer it wraps: the wrapper is a new object each time it is boxed.
            if (go.GoReflect.TryNamedPointerWrapper(held.GetType(), out _, out _) && go.GoReflect.TryUnwrapWrapperValue(held, out object? wrapped))
                return OfWordValue(wrapped);

            return new Pointer((uintptr)pointer.StableAddress(), held);
        }

        return new Pointer((uintptr)(ManagedPointerTokens.OneWordNumber(held) ?? ManagedPointerTokens.IdentityToken(held!)), held);
    }

    private static bool IsGoString(object held) => held is @string || go.GoReflect.KindOf(held.GetType()) == go.GoReflect.String;

    private static void StoreVariable(IUntypedSlotAccess variable, Pointer? v)
    {
        nuint word = v is null || v.IsNull ? 0 : (nuint)BaseOf(v).Value;

        // An interface's type word alone names no new value. Asked first: the variable's slot would take any object.
        if (IsInterfaceVariable(((IReinterpretSource)variable).PointeeType))
        {
            if ((nuint)BaseOf(LoadVariable(variable)).Value == word)
                return;

            throw RuntimeErrorPanic.RuntimeRaised(InterfaceWordStoreText);
        }

        // A slice's or a string's data word alone names no new slice or string: its length would stay.
        if (variable.TryLoadThrough(out object? held) && (held is ISlice || held is not null && IsGoString(held)))
        {
            if ((nuint)BaseOf(OfWordValue(held)).Value == word)
                return;

            throw RuntimeErrorPanic.RuntimeRaised(HeaderWordStoreText);
        }

        if (word != 0 && (v!.RetainedSource is { } referent && TryStorePointer(variable, referent) ||
                          ManagedPointerTokens.ResolveWhere(word, box => TryStorePointer(variable, box) ? box : null) is not null))
        {
            return;
        }

        // Nil, the word of a map, chan or func variable of another type, or such a value's Data word.
        if (variable.TryStoreOneWord(v?.RetainedSource, word))
            return;

        // A pointer to a value of another type, read as the variable's own pointer type.
        if (word != 0 && ((IReinterpretSource)variable).PointeeType is { IsGenericType: true } type && type.GetGenericTypeDefinition() == typeof(ж<>) &&
            PointerWords.To(v, type) is { } converted && variable.TryStoreThrough(converted))
        {
            return;
        }

        throw RuntimeErrorPanic.RuntimeRaised(VariableStoreText);
    }

    // Stores a pointer into a pointer variable, whose type may be a named one over it (`type P *T`).
    private static bool TryStorePointer(IUntypedSlotAccess variable, object box) =>
        variable.TryStoreThrough(box) ||
        go.GoReflect.TryNamedPointerWrapper(((IReinterpretSource)variable).PointeeType, out Type? held, out global::System.Reflection.ConstructorInfo? wrap) &&
        held.IsInstanceOfType(box) && variable.TryStoreThrough(wrap.Invoke([box]));

    /// <summary>W1: Go's <c>*p</c> for <c>p</c> a <c>*unsafe.Pointer</c>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer LoadWord(ж<Pointer>? p)
    {
        RequireSlot(p);

        switch (GoPointerWords.Classify(p!))
        {
            case GoPointerWords.SlotKind.GoMemory:
            {
                nuint word = GoPointerWords.Load(p!, out object? referent);
                return FromWord(word, referent);
            }

            case GoPointerWords.SlotKind.CMemory:
            {
                nuint word = p!.ReadPointerWord();

                if (GoPointerWords.NamesGoMemory(word))
                    throw RuntimeErrorPanic.RuntimeRaised(LoadFromCText);

                return FromWord(word, null);
            }

            case GoPointerWords.SlotKind.Unheld:
                if (TryPointerVariable(p!, out IUntypedSlotAccess? variable))
                    return LoadVariable(variable);

                if (TryNumberWord(p!, out nuint plain))
                    return FromWord(plain, null);

                throw RuntimeErrorPanic.RuntimeRaised(GoPointerWords.UnheldText(p));

            default:
                // A managed slot: its slot itself, never Value, which throws on a box whose held unsafe.Pointer is nil (a nil
                // unsafe.Pointer is that held null). RequireSlot has already refused a nil POINTER, structurally.
                //
                // The Data word of an interface holding a `struct{ P *T }` or `[1]*T` is that P in Go, and the address of a copy
                // of the value here. A load through the ADDRESS of a variable that keeps such a word reads the value there, so
                // it is the P: json-iterator's onePtrEncoder, wherever reflect2's LikePtr answers true.
                Pointer held = p!.ValueSlot;

                return held?.m_retainedSource is { } copy && InterfaceHeaders.OnePointerIn(copy) is { } pointer && NamesAManagedSourceAtOffsetZero(held, out _)
                    ? OfWordValue(pointer)
                    : held!;
        }
    }

    /// <summary>W2: Go's <c>*p = v</c> for <c>p</c> a <c>*unsafe.Pointer</c>.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static void StoreWord(ж<Pointer>? p, Pointer? v)
    {
        RequireSlot(p);

        switch (GoPointerWords.Classify(p!))
        {
            case GoPointerWords.SlotKind.GoMemory:
            {
                nuint word = ProjectWord(v, out object? referent, check: true);
                GoPointerWords.Store(p!, word, referent);
                return;
            }

            case GoPointerWords.SlotKind.CMemory:
            {
                nuint word = ProjectWord(v, out object? referent, check: false);

                if (NamesGoMemory(referent, word))
                    throw RuntimeErrorPanic.RuntimeRaised(StoreIntoCText);

                p!.ExchangePointerWord(word);
                return;
            }

            case GoPointerWords.SlotKind.Unheld:
                if (TryPointerVariable(p!, out IUntypedSlotAccess? variable))
                {
                    StoreVariable(variable, v);
                    return;
                }

                throw RuntimeErrorPanic.RuntimeRaised(GoPointerWords.UnheldText(p));

            default:
                // A managed slot: written through its slot, as LoadWord reads it (Value would read the held nil first).
                p!.ValueSlot = v!;
                return;
        }
    }

    /// <summary>W3's swap over a NATIVE slot: the store, answering the word it displaced as a pointer.</summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static Pointer SwapWord(ж<Pointer> p, Pointer? v)
    {
        RequireSlot(p);

        switch (GoPointerWords.Classify(p))
        {
            case GoPointerWords.SlotKind.GoMemory:
            {
                nuint word = ProjectWord(v, out object? referent, check: true);
                nuint displaced = GoPointerWords.Swap(p, word, referent, out object? previous);
                return FromWord(displaced, previous);
            }

            case GoPointerWords.SlotKind.CMemory:
            {
                nuint word = ProjectWord(v, out object? referent, check: false);

                if (NamesGoMemory(referent, word))
                    throw RuntimeErrorPanic.RuntimeRaised(StoreIntoCText);

                return FromWord(p.ExchangePointerWord(word), null);
            }

            case GoPointerWords.SlotKind.Unheld:
                if (TryPointerVariable(p, out IUntypedSlotAccess? variable))
                {
                    lock (variable)
                    {
                        Pointer previous = LoadVariable(variable);
                        StoreVariable(variable, v);
                        return previous;
                    }
                }

                throw RuntimeErrorPanic.RuntimeRaised(GoPointerWords.UnheldText(p));

            default:
                // A native kind the table does not classify: the word is a number, as the atomics always read it.
                return FromWord(p.ExchangePointerWord(ProjectWord(v, out _, check: false)), null);
        }
    }

    /// <summary>
    /// W3's compare-and-swap over a NATIVE slot. <paramref name="old"/> is taken through the same projection as a store,
    /// so two FromBox mints whose transient numbers coincide never match each other's word.
    /// </summary>
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static bool CompareAndSwapWord(ж<Pointer> p, Pointer? old, Pointer? @new)
    {
        RequireSlot(p);

        switch (GoPointerWords.Classify(p))
        {
            case GoPointerWords.SlotKind.GoMemory:
            {
                nuint oldWord = ProjectWord(old, out object? oldReferent, check: false);
                nuint newWord = ProjectWord(@new, out object? newReferent, check: true);
                return GoPointerWords.CompareAndSwap(p, oldWord, oldReferent, newWord, newReferent);
            }

            case GoPointerWords.SlotKind.CMemory:
            {
                nuint newWord = ProjectWord(@new, out object? newReferent, check: false);

                if (NamesGoMemory(newReferent, newWord))
                    throw RuntimeErrorPanic.RuntimeRaised(StoreIntoCText);

                return p.CompareExchangePointerWord(ProjectWord(old, out _, check: false), newWord);
            }

            case GoPointerWords.SlotKind.Unheld:
                if (TryPointerVariable(p, out IUntypedSlotAccess? variable))
                {
                    lock (variable)
                    {
                        // The words compared are the projections a load and a store take: the held pointer's and old's.
                        // A NIL held pointer is the zero word, as a nil old is: BaseOf answers the number a pointer
                        // names, and Nil names none (its Value is a nil dereference). protobuf's opaque-API
                        // AtomicInitializePointer swaps into an empty lazy field exactly this way, `CAS(&x.f, nil, v)`.
                        Pointer held = LoadVariable(variable);

                        if ((held.IsNull ? 0 : (nuint)BaseOf(held).Value) != ((old is null || old.IsNull) ? 0 : (nuint)BaseOf(old).Value))
                            return false;

                        StoreVariable(variable, @new);
                        return true;
                    }
                }

                throw RuntimeErrorPanic.RuntimeRaised(GoPointerWords.UnheldText(p));

            default:
                return p.CompareExchangePointerWord(ProjectWord(old, out _, check: false), ProjectWord(@new, out _, check: false));
        }
    }

    /// <summary>
    /// Performs Go's <c>*(*unsafe.Pointer)(ptr) = val</c> — the store the bare-Pointer atomic
    /// primitives (<c>StorepNoWB</c>) are defined as. Panics, loudly and by name, when this
    /// pointer carries no recoverable managed referent or the named slot cannot hold the value:
    /// the silent alternative is a lost write into a fresh box's own slot (the I5 probe), which
    /// is exactly what this member exists to end.
    /// </summary>
    public void StoreThrough(Pointer? val)
    {
        if (ResolveReferent() is not IUntypedSlotAccess slot)
            throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer store-through: the pointer carries no recoverable managed referent (raw-address stores are not part of the managed model)");

        // A WORD of Go memory (a slot that holds a uintptr): the W2 door, so the word is the projected number and its
        // entry keeps the referent (cure S-B1). Before, the raw number arm below wrote a FromBox mint's transient number.
        if (WordSlotForThrough(slot) is { } word)
        {
            StoreWord(word, val);
            return;
        }

        if (val is null || val.IsNull)
        {
            // The nil store: a pointer-typed slot takes the null form; a uintptr-shaped slot
            // (reached through reinterpret games) takes the zero address.
            if (slot.TryStoreThrough(null) || slot.TryStoreThrough((uintptr)0))
                return;
        }
        else
        {
            // The slot's own type selects from the candidates: the retained referent serves a
            // `*T` location, the Pointer itself a `*unsafe.Pointer` location, a registry recovery
            // the pointer-parameter mints, and the raw number a `*uintptr` location.
            if (val.RetainedSource is { } referent && slot.TryStoreThrough(referent))
                return;

            if (slot.TryStoreThrough(val))
                return;

            if (ManagedPointerTokens.Resolve(val.Value.Value) is { } resolved && slot.TryStoreThrough(resolved))
                return;

            if (slot.TryStoreThrough(val.Value))
                return;
        }

        throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer store-through: the named slot cannot hold the stored pointer value");
    }

    // The store-through and load-through doors' WORD case: the slot this pointer names holds a uintptr, and the
    // reinterpret over it is a word of Go memory a pin holds still. Any other slot keeps its own arms.
    private ж<Pointer>? WordSlotForThrough(IUntypedSlotAccess slot)
    {
        if (!slot.TryLoadThrough(out object? current) || current is not uintptr)
            return null;

        ж<Pointer> word = To<Pointer>(this);
        return GoPointerWords.Classify(word) == GoPointerWords.SlotKind.GoMemory ? word : null;
    }

    /// <summary>
    /// Performs Go's <c>*(*unsafe.Pointer)(ptr)</c> — the load the bare-Pointer atomic primitives
    /// (<c>Loadp</c>) are defined as. Same recovery, same loud residual, as
    /// <see cref="StoreThrough"/>.
    /// </summary>
    public Pointer LoadThrough()
    {
        if (ResolveReferent() is not IUntypedSlotAccess slot)
            throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer load-through: the pointer carries no recoverable managed referent (raw-address loads are not part of the managed model)");

        // A WORD of Go memory: the W1 door (cure S-B1).
        if (WordSlotForThrough(slot) is { } word)
            return LoadWord(word);

        if (!slot.TryLoadThrough(out object? value))
            throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer load-through: nil pointer dereference");

        return value switch
        {
            null => new Pointer(nil),
            Pointer p => p,
            uintptr u => new Pointer(u),
            INilPointer referent => FromReferent(referent),
            _ => throw go.golib.RuntimeErrorPanic.RuntimeRaised("unsafe.Pointer load-through: the named slot does not hold a pointer-shaped value"),
        };
    }

    // Wraps a loaded managed pointer as an unsafe.Pointer without knowing its T: the scalar is the
    // referent's own order token, REGISTERED so the numeric round-trip a typed cast takes —
    // `(*T)(loaded)` emits `(ж<T>)(uintptr)(…)` — resolves back to the very box (MintOpaque's
    // pattern, the fourth minter); the retention slot carries the recovery for the primitives
    // themselves.
    private static Pointer FromReferent(INilPointer referent)
    {
        if (referent.IsNilPointer)
            return new Pointer(nil);

        nuint token = referent.PointerOrderToken;

        if (token == 0)
            return new Pointer(nil);

        ManagedPointerTokens.Register(token, referent);
        return new Pointer((uintptr)token, referent);
    }
}

// Sizeof takes an expression x of any type and returns the size in bytes
// of a hypothetical variable v as if v was declared via var v = x.
// The size does not include any memory possibly referenced by x.
// For instance, if x is a slice, Sizeof returns the size of the slice
// descriptor, not the size of the memory referenced by the slice;
// if x is an interface, Sizeof returns the size of the interface value itself,
// not the size of the value stored in the interface.
// For a struct, the size includes any padding introduced by field alignment.
// The return value of Sizeof is a Go constant if the type of the argument x
// does not have variable size.
// (A type has variable size if it is a type parameter or if it is an array
// or struct type with elements of variable size).
//
// The converter FOLDS this call to a Go constant wherever go/types can compute one — which is
// every operand Go itself calls fixed-size, 283 corpus sites emitted as `/* unsafe.Sizeof(x) */ 8`.
// What actually reaches this body is the residue Go's own spec calls VARIABLE size: an operand
// whose type is a type parameter. So T here is almost always bound to something managed —
// `ж<Section>`, an interface, a struct holding a reference — and `Marshal.SizeOf<T>` answers
// none of them: it computes an unmanaged MARSHALLING size, which is unrelated to Go's number
// (Go's bool is 1 byte where marshalling says 4), and for a generic type or a type with no
// unmanaged form it does not answer at all, it THROWS. Three packages reached this body through
// internal/saferio.SliceCap[E] and died on that exception (debug/macho, internal/xcoff, and
// go/internal/gccgoimporter through debug/elf).
//
// GoReflect.GoSizeOf is the one Go layout rule the reflection bridge already computes descriptor
// Size_ from, so answering here through it makes unsafe.Sizeof and reflect.Type.Size() the same
// rule rather than two — the unification GoReflect.TypeLayout.cs recorded as deferred pending a
// named consumer. Dims come from the live value because array<T> carries its Go length in the
// INSTANCE. A shape TryGoSizeOf declines (a type past the address space, an array length nothing
// carries, the depth bound) is REFUSED BY NAME. Marshal.SizeOf<T>() was the fallback here, and it
// answered a MARSHALLING size, which is not Go's: dnsmessage's SVCParam marshals as 48 where Go says
// 32, and a struct holding a [1<<62]int64 field (2^65 bytes in Go) marshals as 16. And because the
// call was generic, ILC compiled a Marshal struct thunk for every T that reaches this method: for a T
// holding a slice, string or array value field (SVCParam, string, debug/macho.Symbol,
// debug/pe.COFFSymbol) that thunk is a "will always throw" stub in every Native AOT image reaching
// it, though no T in the corpus ever took the branch (each answers through TryGoSizeOf).
public static uintptr Sizeof<T>(T x) {
    // TryGoSizeOf answers derivability separately from the size, which matters here: the old
    // signed form reported a type of 2^63 bytes and up as -1, indistinguishable from "unknown".
    nint[]? dims = GoReflect.ArrayDimsOfValue(x);

    return GoReflect.TryGoSizeOf(typeof(T), dims, out nuint size)
        ? (uintptr)size
        : throw new PanicException($"runtime error: unsafe.Sizeof: the Go size of {GoReflect.GoTypeName(typeof(T), dims)} cannot be derived (GoReflect.TryGoSizeOf declined it)");
}

// Offsetof returns the offset within the struct of the field represented by x,
// which must be of the form structValue.field. In other words, it returns the
// number of bytes between the start of the struct and the start of the field.
// The return value of Offsetof is a Go constant if the type of the argument x
// does not have variable size.
// (See the description of [Sizeof] for a definition of variable sized types.)
// go2cs conversion resolves the operand through go/types and converts:
// `unsafe.Offsetof(structValue.field)` to
// `@unsafe.Offsetof(typeof(StructType), "field")`
// A promoted field is measured against the struct that DECLARES it, per Go's
// rule that the offset is relative to the immediately enclosing struct.
public static uintptr Offsetof(Type structType, string fieldName) {
    // A field stored as a layout twin keeps its Go name on its [GoTwinField], not as its C# name; the twin has the
    // generic struct's layout, so its offset is the Go field's.
    //
    // Go's own offset, from the layout Sizeof and reflect use. The CLR's places a type argument that holds a reference
    // first, so in a generic struct over a string the two differ, and Marshal refuses some generic structs outright.
    if (GoReflect.GoFieldOffsets(structType) is { } offsets) {
        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(structType);

        for (int i = 0; i < fields.Length; i++) {
            if (fields[i].Name == fieldName)
                return (uintptr)(nuint)offsets[i];
        }
    }

    string storageName = GoReflect.GoFieldNamed(structType, fieldName)?.Name ?? fieldName;
    return (uintptr)Marshal.OffsetOf(structType, storageName);
}

// Alignof takes an expression x of any type and returns the required alignment
// of a hypothetical variable v as if v was declared via var v = x.
// It is the largest value m such that the address of v is always zero mod m.
// It is the same as the value returned by [reflect.TypeOf](x).Align().
// As a special case, if a variable s is of struct type and f is a field
// within that struct, then Alignof(s.f) will return the required alignment
// of a field of that type within a struct. This case is the same as the
// value returned by [reflect.TypeOf](s.f).FieldAlign().
// The return value of Alignof is a Go constant if the type of the argument
// does not have variable size.
// (See the description of [Sizeof] for a definition of variable sized types.)
// go2cs conversion resolves the operand's STATIC type through go/types and converts
// `unsafe.Alignof(x)` to `@unsafe.Alignof(typeof(T))` for every operand shape —
// including `unsafe.Alignof(s.f)`, whose answer is the alignment of the field's own
// type, which is exactly what the fieldName overload below resolves to. That overload
// is retained for hand-written callers.
//
// The alignment is GoReflect's, the rule Sizeof and Offsetof read, so the three describe one layout: an array field aligns
// as its element does, which a walk over the CLR fields of golib's array<T> cannot see.
public static uintptr Alignof(Type type, string? fieldName = null) {
    Type measured = fieldName is null ? type : GoReflect.GoFieldNamed(type, fieldName)?.FieldType ?? type;

    return (uintptr)(nuint)GoReflect.GoAlignOf(measured);
}

// The function Add adds len to ptr and returns the updated pointer
// [Pointer](uintptr(ptr) + uintptr(len)).
// The len argument must be of integer type or an untyped constant.
// A constant len argument must be representable by a value of type int;
// if it is an untyped constant it is given type int.
// The rules for valid uses of Pointer still apply.
// uintptr forwards through its inner value (the golib struct does not implement the
// IBinaryInteger generic-math surface the TLen constraint requires — CS0315)
public static ж<T> Add<T>(ж<T> ptr, uintptr len) {
    return Add(ptr, len.Value);
}

// Go's unsafe.Add takes an unsafe.Pointer and offsets it by len BYTES. unsafe.Pointer models the
// address as its VALUE (not as managed storage it points at), so the generic ж<T> overload below —
// which resolves a managed array-element reference — cannot serve it: it found no array ref and
// returned a NIL pointer, so walking a native block (syscall.Environ stepping through the
// GetEnvironmentStringsW block) dereferenced address 0 on the first step. This overload is the
// faithful one for the pointer type Go actually requires here, and being more derived it wins
// overload resolution over ж<uintptr>.
public static Pointer Add(Pointer ptr, uintptr len) {
    return Add(ptr, len.Value);
}

public static Pointer Add<TLen>(Pointer ptr, TLen len) where TLen : System.Numerics.IBinaryInteger<TLen> {
    return Pointer.Moved(ptr, (nuint)nint.CreateTruncating(len));
}

// Go's `unsafe.Pointer((uintptr(P) + 63) &^ 63)`, a pointer rounded to a boundary, in two doors the converter writes as one
// expression (pointerArithmetic.go): `@unsafe.MoveTo(@unsafe.Number(P, out var n), (n + 63) & ~63)`. Number gives P's number
// and P itself, evaluated once, and MoveTo answers unsafe.Add of the distance, so the rounded pointer keeps what P carried:
// the buffer stays where it is for as long as the pointer lives.
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
public static Pointer Number(Pointer ptr, out uintptr number) {
    ptr = Pointer.Held(ptr);
    number = (uintptr)Pointer.NumberOf(ptr);
    return ptr;
}

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
public static Pointer MoveTo(Pointer ptr, uintptr number) =>
    Pointer.Moved(ptr, unchecked((nuint)number.Value - Pointer.NumberOf(ptr)));

// A typed element box addresses its target through an Int32 element index, so an offset outside
// Int32 cannot be represented. Truncating it would step a wrong number of elements silently (a
// 4 GiB + 8 offset landing 8 on), so it is refused by name, like Slice and String's length.
// Negative offsets stay legal: Go's Add accepts them.
private static int PointerOffset<TLen>(TLen len) where TLen : System.Numerics.IBinaryInteger<TLen> {
    if (len > TLen.CreateSaturating(int.MaxValue) || (TLen.IsNegative(len) && len < TLen.CreateSaturating(int.MinValue)))
        throw RuntimeErrorPanic.RuntimeRaised($"unsafe.Add: offset {len} exceeds what this runtime can address through a typed element box");

    return int.CreateTruncating(len);
}

public static ж<T> Add<T, TLen>(ж<T> ptr, TLen len) where TLen : System.Numerics.IBinaryInteger<TLen> {
    // Go's len is of any integer type (the `IntegerType` constraint); reduce it to the pointer
    // offset type. A signed/unsigned/native-width argument (e.g. a `uintptr`) thus all bind here.
    int n = PointerOffset(len);

    if (ptr == nil)
        return new StandardBox<T>(nil);

    // A pointer that ALIASES a native address offsets that address directly. Go's unsafe.Add is
    // byte arithmetic (its argument is an unsafe.Pointer), which is what a native alias reproduces;
    // the managed array-element path below is an element step against a managed backing store.
    if (ptr.IsNative)
        return new NativeBox<T>((nuint)((nint)ptr.NativeAddress + n), retainedSource: NativeDerivation.Kept(ptr));

    (IArray array, int index)? arrayRef  = ptr.ArrayRef;

    if (arrayRef is null)
        return new StandardBox<T>(nil);

    (IArray array, int index) = arrayRef.Value;

    return new ElemRefBox<T>(array, index + n);
}

// The function Slice returns a slice whose underlying array starts at ptr
// and whose length and capacity are len.
// Slice(ptr, len) is equivalent to
//
//	(*[len]ArbitraryType)(unsafe.Pointer(ptr))[:]
//
// except that, as a special case, if ptr is nil and len is zero,
// Slice returns nil.
//
// The len argument must be of integer type or an untyped constant.
// A constant len argument must be non-negative and representable by a value of type int;
// if it is an untyped constant it is given type int.
// At run time, if len is negative, or if ptr is nil and len is not zero,
// a run-time panic occurs.
// A uintptr length forwards through its inner value: golib's uintptr STRUCT does not (and
// deliberately will not) implement the IBinaryInteger generic-math surface the TLen
// constraint requires (CS0315); the non-generic-length overload is preferred by resolution.
public static slice<T> Slice<T>(ж<T> ptr, uintptr len) {
    return Slice(ptr, len.Value);
}

// SpanLength reduces Go's length argument to the Int32 length the managed model can represent. slice<T> and
// @string here are built over CLR arrays and spans, whose length is Int32, so a longer length has no
// representation: it used to WRAP (int.CreateTruncating), which made 3 GiB negative and 4 GiB + 5 a
// five-element slice. It is refused by name instead (coordinator ruling 2026-09-29 11:33).
//
// The order matters. NEGATIVE first, on the full-width value: any negative length returns -1 for the
// caller's own "unsafe.Slice/String: len out of range" panic (runtime/unsafe.go's errorString), because narrowing a length below Int32.MinValue
// wrapped it POSITIVE (-(2^32) + 5 came back as five elements; TRAIN J review, 2026-09-29). Then the
// Int32 representation limit, which binds every element type, zero-size included. Then golib's ONE
// maximum (GoSliceLimit), the same bound the native-backed slice window refuses at, with the same
// zero-size exemption. The refusal text is unchanged (runtime's TestMemmoveOverflow disclosure pins it).
private static int SpanLength<T, TLen>(TLen len, string function) where TLen : System.Numerics.IBinaryInteger<TLen> {
    if (TLen.IsNegative(len))
        return -1;

    if (len > TLen.CreateSaturating(int.MaxValue) || GoSliceLimit.ExceedsManagedSpan<T>(long.CreateSaturating(len)))
        throw go.golib.RuntimeErrorPanic.RuntimeRaised($"{function}: length {len} exceeds the maximum slice length of this runtime");

    return int.CreateTruncating(len);
}

public static slice<T> Slice<T, TLen>(ж<T> ptr, TLen len) where TLen : System.Numerics.IBinaryInteger<TLen> {
    // Go's len is of any integer type (the `IntegerType` constraint). One that is no Go int is refused as Go refuses it.
    if (TLen.IsNegative(len) || len > TLen.CreateSaturating(nint.MaxValue))
        throw go.golib.RuntimeErrorPanic.ErrorString("unsafe.Slice: len out of range");

    nint n = nint.CreateTruncating(len);

    if (ptr == nil)
    {
        // Go's special case: a nil ptr with a zero len is the NIL slice. `[]` built an empty slice over a real
        // (empty) array, which `== nil` reads as non-nil.
        if (n == 0)
            return default;

        throw go.golib.RuntimeErrorPanic.ErrorString("unsafe.Slice: ptr is nil and len is not zero");
    }

    if (GoSliceLimit.LongerThanAnySpan(n))
    {
        // A zero-size element has no storage to span: it is the storage-free make, never a copy of n elements.
        if (GoSliceLimit.IsZeroSize<T>())
            return new slice<T>(n);

        // Go's own bound: n elements from ptr on that pass the end of the address space.
        nuint size = (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>();

        if ((nuint)n > (nuint.MaxValue - (ptr.IsNative ? ptr.NativeAddress : 0)) / size)
            throw go.golib.RuntimeErrorPanic.ErrorString("unsafe.Slice: len out of range");
    }

    // A pointer that ALIASES a GENUINELY NATIVE address yields a NATIVE-BACKED slice over that
    // memory — Go's unsafe.Slice semantics exactly: writes reach the memory, element addresses
    // are the real ones (Mprotect(b[:n]) hands the kernel the mapping), and lifetime is the
    // mapping's own — a claim that is TRUE only because of the provenance consult below. This
    // retires the documented snapshot limitation that made syscall.Mmap return twelve kilobytes
    // that were not the mapping (DESIGN-native-backed-slice.md, the W1b commission); read-only
    // consumers like syscall.Environ ride the same arm and simply never write. Unmanaged T is
    // enforced at the creation door with a named panic.
    //
    // The provenance consult (DESIGN-pointer-provenance §3; AUDIT-unsafe-slice-provenance is the
    // 53-site census behind it): IsNative answers "does this box CARRY an address", not "is that
    // address native" — an EnsureStableAddress round trip stamps a PINNED MANAGED object's
    // address into the same field, and a native-backed slice over managed storage retains
    // nothing that holds the object still, so the pin can release and the GC can move what the
    // slice keeps addressing. Resolve is the discriminator the mechanism ratified: a HIT means a
    // live, still-pinned-there managed registration (validate-on-read), so the pointer falls
    // through to the MANAGED arms below — the element-window arm aliases the pinned box's own
    // storage, which stays correct whether or not the pin ever releases. A MISS means genuinely
    // native (every pin registers; the audit's five uintptr-shaped watch sites never do, so they
    // surface at first read, named, rather than as corruption), and the mapping arm proceeds
    // exactly as before for the audit's 13 native sites, mmap first among them.
    //
    // A pointer that reads a number as a pointer, `unsafe.Slice((**T)(unsafe.Pointer(&words[0])), n)`, names no address: the slice
    // is over the words it reads.
    if (NativePointerElement<T>.Is && PointerWordView.WordsOf(ptr) is { } overWords)
        ptr = overWords;

    if (ptr.IsNative && ManagedPointerTokens.Resolve(ptr.NativeAddress) is null)
    {
        // C memory alone, over plain numbers: nothing holds it and nothing knows its end, so no question below has an answer.
        if (ptr is NativeBox<T> { IsCMemoryAlone: true } && !System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return slice<T>.OverNativeMemory(ptr.NativeAddress, n, n, null);

        // A POINTER element cannot alias native memory: its words are read through the pointer-array kinds, which
        // read memory the Go runtime did not allocate as the foreign addresses its words are (G's ruling,
        // 2026-10-19: crypto/x509's windows chain reads, unsafe.Slice(chainCtx.Chains, n)) and keep the runtime's
        // own words in a shadow. The slice reads the n words (see builtin.NativeArrayPointer).
        if (NativePointerElement<T>.Is)
        {
            object? keptRoot = NativeDerivation.Kept(ptr);
            bool isHeld = HeldObjectOf(ptr, keptRoot, out nuint start, out nuint last);

            // Words past the end of the Go value ptr is in would be taken for pointers. A pointer the program made from a
            // number is bound too, unlike below: a run to the end of a page is read for a string's NUL, never for pointers.
            if (isHeld && (ptr.NativeAddress < start || ptr.NativeAddress > last || last - ptr.NativeAddress < (nuint)n * (nuint)nint.Size))
                throw PastTheEnd<T>(n);

            // What an ordinary pin holds has no reference in it (.NET refuses the pin), so its bytes are words to read. That
            // is so for as long as FieldHold is the only hold made with PinnedGCHandle.
            bool heldStill = isHeld && NativeDerivation.HeldSource(keptRoot) is not FieldHold;

            slice<T> words = builtin.NativeArrayPointer<T>(ptr.NativeAddress, n, keptRoot, heldStill).slice(0, n, n);
            NativeSliceAnchors<T>.Keep(words, keptRoot);
            return words;
        }

        // A C struct that holds a pointer word (GoCgoStructAttribute) over C memory is door B's native struct window
        // (docs/phase4/DESIGN-array-pointer-doors.md 23.8), the view door's answer for the same bytes: elements read by
        // value and reached through their boxes, never by ref. Only C memory: a number that names Go memory, or a pointer
        // derived from a Go value, is refused by name (unsafe.Pointer.StructWindow's test).
        if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() && NativeStructMarshal.IsCgoStruct(typeof(T)))
        {
            object? kept = NativeDerivation.Kept(ptr);
            nuint number = ptr.NativeAddress;

            if (ManagedPointerTokens.IsTaggedToken(number) || ManagedPointerTokens.NamesNoUserMemory(number) || GoPointerWords.NamesGoMemory(number) || NativeDerivation.HeldSource(kept) is not null)
                throw new PanicException((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: ptr does not point to C memory, and a C struct that holds a pointer word is viewed only there (a Go value of it holds managed references, not C's words)");

            return slice<T>.OverNativeStructMemory(number, n, n, NativeSliceAnchors<T>.For(kept));
        }

        // An address DERIVED from a Go value (`unsafe.Add(unsafe.Pointer(&a), 2)`) is inside storage whose end that value
        // knows, so a slice past it would read and write whatever object lies next on the heap (HeldSlice).
        object? derivedFrom = NativeDerivation.Kept(ptr);

        if (HeldObjectOf(ptr, derivedFrom, out nuint first, out nuint end) && NativeDerivation.HeldSource(derivedFrom) is not { NamedByNumber: true } &&
            (ptr.NativeAddress < first || ptr.NativeAddress > end || end - ptr.NativeAddress < (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>()))
        {
            // From a field over those behind it, which lie there as in Go: `unsafe.Slice((*uint64)(p), 1)`, p the pointer to the first of two uint32.
            derivedFrom = NativeDerivation.HoldTo(derivedFrom, ptr.NativeAddress + (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>()) ?? throw PastTheEnd<T>(n);
        }

        return slice<T>.OverNativeMemory(ptr.NativeAddress, n, n, NativeSliceAnchors<T>.For(derivedFrom));
    }

    // A pointer INTO managed array/slice storage (`unsafe.Slice(&s[i], n)`) yields a window that
    // ALIASES that storage, exactly as Go's unsafe.Slice does: writes through the rebuilt slice must
    // reach the original backing. The snapshot below silently swallowed them — crypto/subtle's
    // xorBytes rebuilds dst/x/y from `&dst[0]` and writes every XOR result through dst, so XORBytes
    // wrote NOTHING (its whole test matrix compared dst against its untouched 0xdd fill).
    //
    // No Go array has more elements than a span, so a longer slice is one over the BYTES of one, or none (HeldSlice).
    if (GoSliceLimit.LongerThanAnySpan(n))
        return HeldSlice(ptr, n);

    int count = (int)n;

    if (ElementWindow.TryGet(ptr, count, out slice<T> window))
        return window;

    // The same pointer read as another element type of one size, `unsafe.Slice((*B)(unsafe.Pointer(&s[i])), n)`: the
    // window over s's array, read as B where the layout rule lets it be (ReinterpretWindow).
    if (ReinterpretWindow.TryGet(ptr, count, out window))
        return window;

    // A pointer to an ARRAY of T, read as a pointer to its first element: `unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)`
    // with a a [4]byte, a defined array, or a window on a slice. The slice is a window on the array's own storage.
    if (ArrayWindow(ptr, count, out window))
        return window;

    // A number field of a struct that holds references, and its bytes: the object is held by a pin that does not refuse it.
    if (FieldSlice(ptr, count, out window))
        return window;

    // The bytes of a variable or an element, `unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)`: asked of k's own box.
    if (RootSlice(ptr, count, out window))
        return window;

    // Elements that are arrays, over the storage of the array ptr points to.
    if (ArrayElements(ptr, count, out window))
        return window;

    // No window on a T[] — a heap box, a struct field, or a REINTERPRETING pointer over an element neither window above
    // takes: one of another size, or a pair the layout rule refuses.
    //
    // ONE ELEMENT that no slice or array holds, of a type that holds no references: a variable (`unsafe.Slice(&k, 1)`
    // with k an int) or a field (`unsafe.Slice(&st.b, 1)`). Go's slice aliases it: a write through s[0] reaches k, a
    // write to k is read through s[0], and &s[0] is &k. The pointer's storage is held still for as long as the pointer
    // lives (the uintptr conversion's own pin, the address-take contract), the slice views the element where it lies,
    // and it keeps the pointer as its root, so its element IS that pointer (NativeSliceAnchors.SourceAt). The copy
    // below read a snapshot: a write through either side did not reach the other (COORD 005734Z item 2 for a variable,
    // 063714Z SF1 for a field), and the slice's element was a pointer of its own (063714Z NOTE 4). Only the pinnable
    // kinds: a field of a struct that holds references has no address to view, and is refused below.
    if (n == 1 && !System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() &&
        ptr.StorageKind is PointerStorage.Pinnable)
        return slice<T>.OverNativeMemory(ж<T>.MemoryAddress(ptr), 1, 1, NativeSliceAnchors<T>.For(ptr));

    // An element that holds a reference has no such read: a span over its storage cannot be made (the
    // CLR refuses it with an ArgumentException, which no recover reaches and which ended the program),
    // and a copy would be silently wrong, since Go's slice aliases the elements and a write through it is
    // seen through the source. Such elements alias only a Go slice or array of their own type (the window
    // above): a variable, a field, and elements of another type have no array to alias here, since a box
    // holds a managed value inline. `unsafe.Slice(&x, 1)` with `x := &n`, and `unsafe.Slice((**int)(unsafe
    // .Pointer(&s[0])), n)` over a []PT with `type PT *int` (COORD 165611Z and 005734Z, the reviewer's RD6),
    // are refused by name instead. A zero length is Go's empty slice, which aliases nothing.
    // An array of no elements is refused with them.
    if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
    {
        if (n == 0)
            return new slice<T>(System.Array.Empty<T>());

        string elements = typeof(IArray).IsAssignableFrom(typeof(T)) && !typeof(ISlice).IsAssignableFrom(typeof(T)) ? "elements that are arrays" : "elements that hold references";

        throw new PanicException((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: {elements} are viewed only in a Go slice or array of {GoReflect.GoTypeName(typeof(T))} here, and ptr points into none (a variable, a field, or elements of another type)");
    }

    // A field of a struct that holds references has no address that stays put (PointerStorage.Unpinnable), so no slice
    // can view it where it lies, and the copy below would be silently wrong: a write through `unsafe.Slice(&h.k, 1)`
    // would not reach h.k (COORD 063714Z, SF1). Refused by name. A zero length aliases nothing.
    if (n > 0 && ptr.StorageKind is PointerStorage.Unpinnable)
        throw new PanicException((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: ptr points into a struct that holds references, whose fields no slice can share here (a write through the slice would not reach the field)");

    return HeldSlice(ptr, n);
}

// unsafe.Slice whose elements are arrays, `unsafe.Slice((*[2]uintptr)(unsafe.Pointer(&words[0])), n)` or `unsafe.Slice(&a, 1)`: each
// element is a window on the storage of the array ptr points to, and on what follows it there. A store of a whole element,
// `s[0] = a`, a copy, an append within capacity, a clear or a swap writes into the element's storage (GoElementCopy,
// IGoValueAssign), so it reaches that storage as in Go. False for a T that is no array, for an array of no elements, and for a
// pointer whose array has no storage of its own: C memory, an array held inline in a struct, a number read as an array.
private static bool ArrayElements<T>(ж<T> ptr, int n, out slice<T> window) {
    window = default;

    if (n == 0 || GoArrayShape<T>.Of is not { } shape || ptr.NativeAddress != 0)
        return false;

    if (((IGoReflectBox)ptr).ShareArrayElements() is not { Backing: not null, Length: > 0 } first)
        return false;

    if (first.Backing.Length - first.Low < (long)n * first.Length)
        throw PastTheEnd<T>(n);

    var arrays = new T[n];

    for (int i = 0; i < n; i++)
        arrays[i] = shape.FromElements(first with { Low = first.Low + i * first.Length });

    window = new slice<T>(arrays);
    return true;
}

// The window over the array of T that ptr's number names, or false. An array of strings or pointers has no address, and its
// number is its order token, which resolves to the array as an address does.
private static bool ArrayWindow<T>(ж<T> ptr, int n, out slice<T> window) {
    window = default;

    if (!ptr.IsNative)
        return false;

    // The array's own pointer to its element 0, `&a[0]`, knows its storage and where the array starts in it, for an
    // array<T>, a defined type over one, a field and an element alike.
    object? first = ManagedPointerTokens.ResolveWhere(ptr.NativeAddress, static box =>
        box is IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } pointer && pointer.ReadBoxSlot() is IArray { Length: > 0 } array and not ISlice and IGoReflectSequence elements ?
            pointer.ReflectElementAt(0, elements.ReflectElementType) : null);

    // An array of T, or of a type T re-reads at one size (`[8]byte` as int8, `[2]string` as a struct of one string):
    // the windows `&a[0]` itself would take.
    return first is ж<T> same ? ElementWindow.TryGet(same, n, out window) :
        first is IReinterpretSource other && ReinterpretWindow.TryGetFrom(other, n, out window);
}

// The slice over the n elements at a field of a struct that holds references, `unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)),
// 4)` with a string beside seq, or a field of such an element, `&recs[1].n` (FieldHold.cs). No pointer kind can pin the
// object, so the slice holds it, once however many slices there are. The bound is the outermost value around the field that
// holds no reference, `&w.in.a` to the end of `w.in`: its layout is Go's. The CLR may lay out a struct that holds references
// in another order than Go, and what follows that value is then not Go's next field.
private static bool FieldSlice<T>(ж<T> ptr, int n, out slice<T> window) {
    window = default;

    if (n < 1 || System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() || GoSliceLimit.IsZeroSize<T>() || ptr.IsNative ||
        ReinterpretAliasing.UltimateRoot(ptr) is not IFieldHolder root || root.HoldField(ptr, (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>()) is not { } hold)
        return false;

    if (hold.End - hold.Address < (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>())
        throw new PanicException((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: length {n} passes the end of the field ptr points into (its struct holds references, and its other fields may lie in another order here than in Go)");

    window = slice<T>.OverNativeMemory(hold.Address, n, n, NativeSliceAnchors<T>.For(hold));
    return true;
}

// The slice over the n elements at a VIEW of a Go value, `(*byte)(unsafe.Pointer(&k))`, held by the value's own box. The cast
// makes a new view at every evaluation, and a view held for its own sake pinned and registered k again at each one (1.1 us
// a call where the copy took 0.2; i9's measurement, 2026-12-22). A view is its root's storage from the root's first byte
// (ReinterpretRef), so the root's address is the view's, and k's box is pinned once. False for a pointer that is no view,
// for storage with no address, and for n = 1, which keeps the pointer it was given (`&s[0] == &k`).
//
// Only a speed path: with this method answering false, HeldSlice below cuts the same slice over the same storage, so no
// test of a result can tell whether it is taken.
private static bool RootSlice<T>(ж<T> ptr, int n, out slice<T> window) {
    window = default;

    if (n <= 1 || System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() || GoSliceLimit.IsZeroSize<T>() ||
        ptr is not IReinterpretView { ReinterpretRoot: not null } ||
        ReinterpretAliasing.UltimateRoot(ptr) is not IHeldStorage root || root is not INilPointer rootPointer)
        return false;

    nuint address = rootPointer.StableAddress();

    if (ManagedPointerTokens.IsTaggedToken(address) || root.HeldBytesFrom(address) == 0 || !HeldObject(root, out _, out nuint end))
        return false;

    if (end - address < (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>())
        throw PastTheEnd<T>(n);

    window = slice<T>.OverNativeMemory(address, n, n, NativeSliceAnchors<T>.For(root));
    return true;
}

// The slice over the n elements at a pointer that names Go storage by ADDRESS: the bytes of an int or of a [2]uint32, a
// run of a struct's fields. The box that holds the storage still answers for the bytes from the address to the storage's
// end (IHeldStorage), and the slice is a native window over them, anchored on that box, as the array-pointer view doors'
// is (Aliased, V2). It shares the storage, or it is refused by name. The copy this replaces lost every write through the
// slice without a panic, and read whatever object followed when n passed the storage's end:
// `unsafe.Slice(&m[0][0], 6)` over a [3][2]int32, whose rows Go lays end to end and go2cs keeps in separate arrays.
private static slice<T> HeldSlice<T>(ж<T> ptr, nint n) {
    if (n == 0)
        return new slice<T>(System.Array.Empty<T>());

    // A zero-size element has no storage to share: the slice is its length (GoSliceLimit's exemption, at any length).
    if (GoSliceLimit.IsZeroSize<T>())
        return new slice<T>(n);

    object? holder = null;
    nuint address = 0;

    // A view of an element of native memory, `(*byte)(unsafe.Pointer(&p[0]))` with p a *[N]int8, starts where the element does.
    object place = ptr.NativeIdentity == 0 && ptr is IReinterpretView { ReinterpretRoot: not null } ? ReinterpretAliasing.UltimateRoot(ptr) : ptr;

    // A field of an element of such a view, `&h.rows[0].X` with rows held inline in h, names its struct and no address of its own.
    // It lies in the memory the view was cut over, and that memory answers for the length.
    INativeIdentity? under = !ptr.IsNative && ptr.StorageKind is PointerStorage.Pinnable ? NativeDerivation.ViewUnder(place) : null;

    if (ptr.IsNative) {
        address = ptr.NativeAddress;
        holder = ManagedPointerTokens.IsTaggedToken(address) ? null : ManagedPointerTokens.Resolve(address);
    }
    else if ((under is null ? (place as INativeIdentity)?.NativeIdentityOrZero ?? 0 : ж<T>.MemoryAddress(ptr)) is var native and not 0) {
        // An element or a field of a view of native memory: `&p[0]`, p a *[N]T over a C block. A view cut over a Go value ends
        // where the value does, for a slice made from the view's own element too.
        object? kept = NativeDerivation.Kept(under ?? place);

        if (NativeDerivation.HeldSource(kept) is { NamedByNumber: false } origin && HeldObject(origin, out nuint first, out nuint last) &&
            (native < first || native > last || last - native < (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>()))
            throw PastTheEnd<T>(n);

        return slice<T>.OverNativeMemory(native, n, n, NativeSliceAnchors<T>.For(kept));
    }
    else if (ptr.StorageKind is PointerStorage.Pinnable) {
        holder = ptr;
        address = ж<T>.MemoryAddress(ptr);
    }

    // A length past the storage's end is the program's own claim when it made the pointer from a number: Go checks neither
    // the object nor the page, so the slice is the memory from there on, whatever it is, and only a read past the end reads
    // what is not the object's (IHeldStorage.NamedByNumber).
    if (holder is IHeldStorage storage && storage.HeldBytesFrom(address) != 0 && HeldObject(storage, out _, out nuint end)) {
        if (end - address < (nuint)n * (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>() && !storage.NamedByNumber)
            throw PastTheEnd<T>(n);

        return slice<T>.OverNativeMemory(address, n, n, NativeSliceAnchors<T>.For(holder));
    }

    throw new PanicException((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: ptr names Go storage that no slice can share here (it cannot be held at one address)");
}

// The object a box holds still, from its first byte to its end. For a window on a slice that is the slice's whole backing:
// `unsafe.Slice((*uint16)(unsafe.Pointer((*[2]byte)(bs))), 4)` reaches past the array and stays inside bs's storage, as Go
// allows, where TryHeldExtent ends with the array.
private static bool HeldObject(IHeldStorage storage, out nuint first, out nuint end) =>
    storage is FieldHold ? storage.TryHeldExtent(out first, out end) : storage.TryHeldTarget(out _, out first, out end);

// The object the memory at a derived native pointer is in. A cast over a slice's element pins the backing itself
// (`(*uint16)(unsafe.Pointer(&b[0]))`, TryPinnedReinterpret), so the pin says where the backing ends though the element's
// own box holds nothing still; any other pointer is asked through the Go value it was derived from.
private static bool HeldObjectOf(object pointer, object? derivedFrom, out nuint first, out nuint end) {
    if (pointer is IManagedPinHolder { ManagedPin: { PinnedTarget: System.Array { Length: > 0 } held } }) {
        first = (nuint)(nint)global::System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(held, 0);
        end = (nuint)(nint)global::System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(held, held.Length);
        return true;
    }

    first = end = 0;

    // A pointer moved from such a cast (`unsafe.Add`) keeps the cast's box, whose pin answers.
    if (derivedFrom is INativeRooted && derivedFrom is IManagedPinHolder { ManagedPin: not null })
        return HeldObjectOf(derivedFrom, null, out first, out end);

    return NativeDerivation.HeldSource(derivedFrom) is { } origin && HeldObject(origin, out first, out end);
}

// The end of the Go storage `place` is in, held still by the first box with a pin on the way from `kept` to the Go value a
// pointer was derived from: a view's own pin, the pin of the cast it was cut over, or the value's. A Go value is asked for
// what it holds now: an array assigned whole keeps the pin of its old elements for as long as its box lives.
private static bool HeldAround(object? kept, nuint place, out nuint end) {
    for (int hop = 0; kept is not null && hop < 64; hop++) {
        bool view = kept is INativeRooted { NativeRootAddress: not 0 } or INativeViewAnchor { AnchoredRoot: not null };
        nuint first;

        if (view || kept is not IHeldStorage value ? HeldObjectOf(kept, null, out first, out end) : HeldObject(value, out first, out end))
            return place >= first && place <= end;

        kept = kept switch {
            INativeRooted { NativeRootAddress: not 0 } native => native.NativeDerivedFrom,
            INativeViewAnchor { AnchoredRoot: { } root } => root,
            INativeIdentity { NativeIdentityOrZero: not 0 } and IFieldHolder { FieldSource: { } over } => over,
            _ => null
        };
    }

    end = 0;

    return false;
}

private static PanicException PastTheEnd<T>(nint n) =>
    new((@string)$"go2cs: unsafe.Slice of {GoReflect.GoTypeName(typeof(T))}: length {n} passes the end of the Go array or variable ptr points into (go2cs keeps an array inside another array or a struct in storage of its own)");

// Whether T is a Go pointer, ж<E>: a pure type query, decided once per T.
private static class NativePointerElement<T> {
    internal static readonly bool Is = typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(ж<>);
}

// SliceData returns a pointer to the underlying array of the argument
// slice.
//   - If cap(slice) > 0, SliceData returns &slice[:1][0].
//   - If slice == nil, SliceData returns nil.
//   - Otherwise, SliceData returns a non-nil pointer to an
//     unspecified memory address.
public static ж<T> SliceData<T>(slice<T> slice) {
    if (slice == nil)
        return new StandardBox<T>(nil);

    // Go DEFINES this as `&slice[:1][0]` — an INTERIOR POINTER into the slice's own backing store —
    // so the faithful model is the array-element reference `Ꮡ(s, 0)`, which is exactly what the
    // converter emits for `&s[0]`. Three things follow that the previous pinned-buffer box got wrong:
    //
    //   1. It PINNED. `slice.buffer` runs GCHandle.Alloc(…, Pinned), which throws `ArgumentException:
    //      Object contains references` for any element type carrying a managed reference. Pinning was
    //      never what SliceData means — an address is only needed when the pointer is CONVERTED to
    //      uintptr/void*, and ж already pins on demand there (EnsureStableAddress), gracefully
    //      declining for storage that cannot be held still. log/slog's GroupValue is the witness:
    //      `groupptr(unsafe.SliceData(as))` over `[]Attr` is pure interior-pointer identity — the
    //      pointer plus len(as) IS the group's two-word representation, rebuilt by `unsafe.Slice`
    //      in Value.group() — and it took down every grouping path in the package.
    //   2. It ignored the slice's LOW bound. The pin was over the whole backing array from index 0,
    //      so `SliceData(s[2:])` addressed element 0 rather than element 2. CanonicalElement resolves
    //      an element reference through the header (backing + Low + index), so the derived pointer now
    //      names the element Go's does — and compares equal to `&s[0]`, as Go's pointer identity requires.
    //   3. It was undereferenceable for any element type but byte. PinnedBuffer implements
    //      IArray<byte> alone, so ж<T>.Value's `array is IArray<T>` test failed for every other T and
    //      threw InvalidOperationException instead of reading the element.
    //
    // The element reference also makes the round trip ALIAS rather than snapshot: unsafe.Slice's
    // ElementWindow.TryGet arm rebuilds a window over the original backing, so a write through the
    // rebuilt slice reaches the source — Go's semantics. Guarded by the UnsafeStringEmpty and
    // UnsafeSliceDataAliasing behavioral tests.
    //
    // UNCHECKED, because Go's SliceData is `&s[:1][0]`: it names the underlying array's first element
    // whenever cap(s) > 0, even at len(s) == 0, where Go's `&s[0]` (the checked Ꮡ) would panic.
    return ElementAddressUnchecked(slice, 0);
}

// String returns a string value whose underlying bytes
// start at ptr and whose length is len.
//
// The len argument must be of integer type or an untyped constant.
// A constant len argument must be non-negative and representable by a value of type int;
// if it is an untyped constant it is given type int.
// At run time, if len is negative, or if ptr is nil and len is not zero,
// a run-time panic occurs.
//
// Since Go strings are immutable, the bytes passed to String
// must not be modified as long as the returned string value exists.
// uintptr forwards through its inner value (see Add overload note)
public static @string String(ж<byte> ptr, uintptr len) {
    return String(ptr, len.Value);
}

public static @string String<TLen>(ж<byte> ptr, TLen len) where TLen : System.Numerics.IBinaryInteger<TLen> {
    // Go's len is of any integer type (the `IntegerType` constraint); reduce it to int.
    int n = SpanLength<byte, TLen>(len, "unsafe.String");

    if (n < 0)
        throw go.golib.RuntimeErrorPanic.ErrorString("unsafe.String: len out of range");

    // A zero length reads no bytes, so the pointer is never dereferenced — in Go, and now here
    // either. SliceData over a non-nil slice of capacity 0 is documented to return a NON-nil
    // pointer to an unspecified address, which this model materializes as an index-0 box into a
    // zero-length backing array: pinning its referent below is an IndexOutOfRangeException rather
    // than a read of nothing. syscall.UTF16ToString reaches exactly that — it truncates at the
    // first NUL, so an all-NUL WCHAR buffer decodes through unsafe.String(SliceData(empty), 0),
    // and every unset [N]uint16 field of a Win32 record is one of those. Guarded by the
    // UnsafeStringEmpty behavioral test.
    if (n == 0)
        return [];

    // Only a nil pointer with a NON-zero length is the panic Go specifies.
    if (ptr == nil)
        throw go.golib.RuntimeErrorPanic.ErrorString("unsafe.String: ptr is nil and len is not zero");

    // A pointer that ALIASES a native address reads its n bytes from that address (see Slice above).
    // @string has no native-backed representation — its header is (byte[], offset, length) — so this
    // arm COPIES and is the family's one remaining snapshot. It is reachable only from a NativeBox:
    // ж<T>.NativeAddress is virtual returning 0 and ElemRefBox does not override it, so an element
    // reference is never IsNative and can never be answered here.
    if (ptr.IsNative)
        return new @string(new ReadOnlySpan<byte>((void*)ptr.NativeAddress, n));

    // A pointer INTO managed byte storage (`unsafe.String(&b[i], n)`) yields a string that ALIASES
    // that storage, exactly as Go's unsafe.String does: the string's bytes ARE the pointed-to
    // memory, so a write through the pointer is visible in the string. Go states the property as a
    // prohibition — "the bytes passed to String must not be modified as long as the returned string
    // value exists" — and a prohibition is only meaningful because the aliasing is OBSERVABLE.
    //
    // This is the exact mirror of Slice's element-window arm above (same ElementWindow.TryGet, same
    // absolute-index bounds), and until it existed unsafe.String was the ONE member of the family
    // that snapshotted: Slice, SliceData and StringData all alias, and SliceData's own note already
    // claimed "the round trip through unsafe.String/unsafe.Slice now ALIASES instead of
    // snapshotting" — true of Slice, false here. What the copy cost, concretely:
    //
    //   * runtime.rawstring is DEFINED to return a string and a byte slice "referring to the same
    //     storage" so the caller can fill the slice and the string see it; over a copy the string
    //     is whatever the storage held before the caller wrote anything.
    //   * runtime.slicebytetostringtmp IS Go's aliasing temporary (golib's own builtin.tmpstring
    //     models the same optimization and always aliased); the converted body did not.
    //   * runtime's TestPinnerCgoCheckString pins &b[0] and then requires the string built from it
    //     to name that same pinned object — a copy names a fresh, unpinned allocation
    //     (DESIGN-runtime-pinner.md §6.2, which named and priced this defect).
    //
    // The window is minted through @string's own aliasing factory, which shares its body with the
    // map-index temporary: @string's instance state stays exactly the Go header (backing, offset,
    // length), so aliasing costs +0 B per string. Guarded by GolibTests' UnsafeStringAliasingTests
    // — four aliasing arms and four invariance arms, the latter pinning that the zero-length
    // early-out above still precedes any dereference and that the snapshot arm below survives.
    if (ElementWindow.TryGet(ptr, n, out slice<byte> window))
        return @string.AliasOf(window);

    // No aliasable managed storage — a heap box, a struct field, or a REINTERPRETING pointer over a
    // differently-typed array. Reading the n bytes through the pinned referent is still exact;
    // writes through the source do not reach the result. Same documented snapshot arm as Slice's.
    fixed (byte* pointer = &ptr.Value)
        return new @string(new ReadOnlySpan<byte>(pointer, n));
}

// StringData returns a pointer to the underlying bytes of str.
// For an empty string the return value is unspecified, and may be nil.
//
// Since Go strings are immutable, the bytes returned by StringData
// must not be modified.
public static ж<byte> StringData(@string str) {
    // Go returns nil for an empty string (the doc leaves it unspecified, but the runtime's
    // zero string has a nil data pointer and strings' TestClone asserts StringData identity
    // across DISTINCT empty strings) — each call materializes a fresh view, so only nil
    // preserves that identity.
    if (str.Length == 0)
        return new StandardBox<byte>(nil);

    // Go DEFINES this as `&str[0]` — an INTERIOR POINTER into the string's own backing store — so
    // the faithful model is the array-element reference `Ꮡ(window, 0)`, exactly as SliceData above.
    // It used to hand back a box over a PINNED view (`@string.buffer`), and that was wrong for the
    // same two reasons the pinned SliceData box was, plus a third that only a finalizer reaches:
    //
    //   1. It PINNED, and `GCHandle.Alloc(…, Pinned)` is an UNCONDITIONAL STRONG ROOT in the GC's
    //      handle table. Pinning was never what StringData means — an address is only needed when
    //      the pointer is CONVERTED to uintptr/void*, and ж already pins on demand there
    //      (EnsureStableAddress). The witness is unique's TestMakeClonesStrings, whose whole
    //      subject is that an interned handle must not keep the caller's string alive: it sets a
    //      finalizer on StringData(s), drops s, forces a GC and requires the finalizer to run.
    //      runtime.SetFinalizer keys its ConditionalWeakTable on the box's ReferentObject, which
    //      for a pinned-buffer box resolves to the PINNED byte[], while the sentinel holding the
    //      registration strong-references the box → the PinnedBuffer → the pin. A dependent handle
    //      tolerates that value→key cycle; the handle TABLE does not, so the key stayed rooted, the
    //      entry never died, the sentinel never finalized, and the test read "string was improperly
    //      retained" — a retention defect that looked exactly like a cloning defect. (unique's
    //      clone<T> was innocent and always had been: an isolation probe over golib alone reproduces
    //      the retention with no unique, no clone and no intern map in the picture.)
    //   2. It ignored the string's WINDOW. `@string` is an offset/length view over a shared backing
    //      array, and GCHandle pins an object from its START, so a window that did not begin at
    //      index 0 could not be handed out as a pinned pointer at all — it materialized a COPY of
    //      its own bytes first. `unsafe.StringData(s[1:])` therefore named a fresh allocation rather
    //      than `&s[1]`, breaking both the aliasing Go guarantees and pointer identity against the
    //      parent. An element reference names the absolute element Go's pointer does, so the round
    //      trip through unsafe.String/unsafe.Slice now ALIASES instead of snapshotting.
    //
    // Identity is unchanged for every shape that already had it: ElemRefBox compares its canonical
    // (backing, absolute index) pair, so two calls over one string still answer equal and two
    // distinct backings still answer unequal — guarded by the StringDataIdentity behavioral test,
    // whose sub-string arm covers point 2.
    //
    // A STATIC backing (a string literal's, or a one-byte string's) is the exception: Go keeps those bytes in
    // read-only memory and faults on a write, where here they are shared by the whole process. Such a window gets an
    // element box over one private copy of its backing instead, which keeps pointer identity across calls and reports a
    // write at its next access (golib's ReadOnlyStringBacking). A heap string keeps the alias above, as Go's does.
    slice<byte> window = str.UnsafeBackingWindow();
    return ReadOnlyStringBacking.TryDataBox(window) ?? Ꮡ(window, 0);
}

// Go's `(*[N]T)(unsafe.Pointer(&p.f))` where f's type is not T: the converter emits it as
// `@unsafe.ArrayPointer<T>.Of(Ꮡp.of(S.Ꮡf), N)`, naming the field ONCE, as the Go line does
// (docs/phase4/DESIGN-native-array-view.md, the LookupServicePort door).
//
// It carries both routes. A field one hop off a NATIVE root takes golib's native field-view door, which
// views the field at its GO offset (builtin.NativeFieldArrayPointer). Every other root takes the field view over
// Go storage (Pointer.FieldView): a native array pointer over the bytes the field's root holds still, which keeps
// the root and ends where its storage ends, and for a root with no address (a struct that holds references)
// golib's view of the field's own bytes, read again at every access (section 19). The route lives here rather
// than in golib because golib sits below this package and cannot name Pointer.FromPinnedBox, the retaining pin it
// needs.
//
// So the answer is a native array pointer for every root that has an address, and the forms the converter emits
// over it are the same: ElementRef for an index, at and slice for an address and a slice. Over a root with no
// address the index and the whole-array load and store below are served; a slice and an element's address need
// storage that can be named, and are refused by name.
//
// The other roots took the pointer conversion to the array type until section 18 of the doors' design: first
// spelled `(ж<array<T>>)(uintptr)Pointer.FromPinnedBox(field)`, a cast through a number that dropped the box, then
// the typed door Pointer.To, which kept it (10.6). Either way the box answered was a native box of array<T> over
// the field, whose Value is no array.
//
// T rides on the CLASS and TField on the method so the call site names only T: C# infers TField from
// the field argument, and an extension member cannot take T alone (CS1061 under C# 14).
public static class ArrayPointer<T> {
    public static ж<array<T>> Of<TField>(ж<TField> field, nint length) =>
        builtin.NativeFieldArrayPointer<T>(field, length) ?? Pointer.FieldView<T>(Pointer.FromPinnedBox(field), length, field);

    // THE WHOLE ARRAY THROUGH THE VIEW (section 18, part C). The view has no array<T> of its own, so its Value
    // refuses by name, and the forms that need all N elements go through the elements instead. Both take the view's
    // window, golib's slice of a pointer to an array, which answers for a native array pointer and for an ordinary
    // box alike, with Go's nil dereference for a nil one. A view of a field's bytes over a root with no address has
    // no window, and copies element by element.
    //
    //     v := *p        Load(p)        a Go array value: a copy of the N elements
    //     *p = v         Store(p, v)    N element stores, in place
    //
    // A range that reads the values ranges the same window, `p.slice()`, where the elements are.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static array<T> Load(ж<array<T>> view)
    {
        // A view of a field's bytes over a Go value that has no address has no window: element by element.
        if (view is ReinterpretedArrayBox<T> field)
            return field.Load();

        slice<T> window = view.slice();
        array<T> value = new array<T>(window.Length);

        copy(value[..], window);

        return value;
    }

    // A value shorter than N (the zero value of an array that was never given storage) is zeros from where it
    // ends, as Go's is.
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static void Store(ж<array<T>> view, in array<T> value)
    {
        if (view is ReinterpretedArrayBox<T> field)
        {
            field.Store(value);
            return;
        }

        slice<T> window = view.slice();

        for (nint i = copy(window, value[..]); i < window.Length; i++)
            window[i] = default!;
    }

    // A RANGE OVER A PARAMETER A VIEW MAY REACH (section 24). Go's `for i, x := range p`, p a *[N]T, reads element i
    // when round i comes, through the pointer. The parameter may hold any box kind, a view of a field's bytes over a
    // root with no address included, which has no window to range, so each element is read through the element door,
    // which every kind answers. The converter passes N, the array type's length; a nil pointer panics at the first
    // read, as Go's does.
    //
    //     for i, x := range p     foreach (var (i, x) in ArrayPointer<T>.Elements(p, N))
    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public static ElementRange Elements(ж<array<T>> view, nint length) => new(view, length);

    [global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
    public readonly struct ElementRange
    {
        private readonly ж<array<T>> m_view;
        private readonly nint m_length;

        internal ElementRange(ж<array<T>> view, nint length)
        {
            m_view = view;
            m_length = length;
        }

        public Enumerator GetEnumerator() => new(m_view, m_length);

        public struct Enumerator
        {
            private readonly ж<array<T>> m_view;
            private readonly nint m_length;
            private nint m_index;

            internal Enumerator(ж<array<T>> view, nint length)
            {
                m_view = view;
                m_length = length;
                m_index = -1;
            }

            public readonly (nint, T) Current => (m_index, m_view.ElementRef(m_index));

            public bool MoveNext() => ++m_index < m_length;
        }
    }
}

// Go's `(*[unsafe.Sizeof(s)]byte)(unsafe.Pointer(&s))[lo:hi]` as a direct argument of copy, where s's struct is
// REFERENCE-BEARING (a fixed array inside it is a managed array<T>), so it has no address to view: the converter
// emits `copy(@unsafe.GoImage(Ꮡs).slice(lo, hi), data)`, keeping copy at the site, and golib's GoImage<S> copies
// through the struct's Go-layout image (docs/phase4/DESIGN-reinterpret-seam.md). Any other use of such a view keeps
// the order-token refusal by name.
public static global::go.GoImage<S> GoImage<S>(ж<S> p) => global::go.GoImage<S>.Of(p);

} // end unsafe_package
