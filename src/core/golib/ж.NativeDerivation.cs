// ж.NativeDerivation.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// What a native box DERIVED from another pointer keeps of it (cgo Phase 3 increment 3.1, the review's findings;
// docs/phase4/DESIGN-cgo-phase3-marshaling.md 16.11).
//
// A native box is an address. One minted over MANAGED storage holds what keeps that storage where the address says it
// is: a pin, or the box it was reinterpreted from. A box derived from it (a field, a second reinterpret, an offset, an
// element of an unsafe.Slice over it) was minted from the address alone, so the pin could be released under a pointer
// still in use, and every cgo door took the derived box for C memory. The rule here is one line: a box derived from a
// pointer that is not C memory alone RETAINS that pointer. The root, its pin and its source then live as long as the
// derived box, and a door refuses it by the test it already makes (a native box with a retained source is not C
// memory alone). A native box's retained source has one production reader, the cgo doors.
internal interface IHeldStorage
{
    // The bytes of Go storage this box holds still from `address` to the end of the object it pinned, or 0 when it
    // holds nothing still at that address. Asked by the array-pointer view doors before they view a Go value of
    // another type as native memory (docs/phase4/DESIGN-array-pointer-doors.md 4.2, V2): a window is cut only over
    // bytes this answers for, and it is anchored on this box, whose pin is released when the box is collected.
    nuint HeldBytesFrom(nuint address);

    // The Go storage this box holds still, from its first byte to its end, or false when it holds none: nothing was
    // pinned, the storage cannot be pinned, or the pin holds storage the value no longer has. Asked for a pointer
    // DERIVED from this box (an offset, an element of a view of it): its address is inside the storage and is no
    // address the registry knows, so the box cannot be asked about that address alone (design 13.2).
    bool TryHeldExtent(out nuint start, out nuint end);

    // The OBJECT that holds TryHeldExtent's storage, the pinned array, from its first byte `origin` to its end. It does
    // not move while the pin is held. The key of the unsafe.Pointer word table (GoPointerWords): two views of one Go word
    // reach one object and one byte offset from its first byte, whichever box each was derived from. The whole object, and
    // not the box's own extent, for an array window (`(*[2]T)(s[1:])`): Go lets a slice made over the window's address
    // reach on into s, and the pin holds that too (unsafe.Slice's HeldSlice).
    bool TryHeldTarget(out object target, out nuint origin, out nuint end);

    // Whether the program converted a bare number, `(*T)(unsafe.Pointer(p))` with p a uintptr, to a pointer at this box's
    // address. Such a program does its own address arithmetic, as C does, and Go lets it name a length past the object:
    // libc's strlen views memory to the end of the PAGE and reads up to the NUL. A length past the storage is refused only
    // for a pointer made from a Go value (unsafe.Slice), whose program cannot know that go2cs keeps arrays apart that Go
    // lays end to end. The registry answers one box for a number, so the mark is on the storage's hold and not on the
    // pointer: `&b[0]`'s own box may answer it too, once its number has come back as a pointer.
    bool NamedByNumber { get; set; }

    // The memory a pointer DERIVED from this box may read and write (NativeExtent), or null where nothing here knows: the box
    // holds nothing still, or the program named the storage by a number and does its own arithmetic (NamedByNumber).
    NativeExtent? Extent { get; }

    // Whether `address` is inside the object this box holds still (TryHeldTarget).
    bool HoldsAddress(nuint address) => TryHeldTarget(out _, out nuint origin, out nuint end) && address >= origin && address < end;
}

// A view of memory that keeps a root: an element of a native-backed slice, or a window over a native array. The root
// is what the view was cut over (NativeSliceAnchors), null for a view of C memory alone.
internal interface INativeViewAnchor
{
    object? AnchoredRoot { get; }
}

internal static class NativeDerivation
{
    // What a box derived from `root` retains: `root` itself, unless it is a native box over C memory alone. The other
    // native kinds (a window over a native array) retain nothing here, as before.
    //
    // ONE HOP (2026-11-15, docs/phase4/DESIGN-array-pointer-doors.md 15). A native box that owns no pin holds its
    // source and nothing else, so a box derived from it retains that SOURCE in its place. Before, each step of
    // `for ... { p = unsafe.Add(p, 1) }` retained the box of the step before: N steps held N boxes, Token walked N
    // links to compare two pointers, and HeldSource stopped short of the Go value past its depth bound, so a view at
    // the walked address lost the value's end. The order token is the same either way: it is the source's token plus
    // the sum of the distances, and the sum from the source to this address does not depend on the steps taken. The
    // loop serves a chain no mint makes now (one built link by link).
    internal static object? Kept(object? root)
    {
        // The pointer to an array of arrays held inline is made of windows on its rows: the field it is to knows the place.
        if (root is IArrayPointer { RowsIn: { } rows })
            root = rows;

        if (root is INativeRooted { NativeRetainedInItsPlace: { } source })
        {
            while (source is INativeRooted { NativeRetainedInItsPlace: { } next })
                source = next;

            return source;
        }

        // A pointer that reads a word of memory as a pointer, `(**T)(p)`, keeps what the pointer to the word does: nothing in C's memory.
        if (root is not null && PointerWordView.VariableOf(root) is NativeBox<uintptr> word && !ReferenceEquals(word, root))
            return Kept(word);

        return root switch
        {
            null => null,
            INativeRooted rooted => rooted.IsGenuinelyNativeRoot ? null : root,
            IGoReflectBox { NativeAddress: not 0 } => null,
            _ => root
        };
    }

    // The memory a pointer that keeps `source` may use. The source a derived box keeps is the box that holds the storage, but
    // for a window or an element of a view, which is asked for what it was cut over.
    internal static NativeExtent? ExtentOf(object? source) =>
        source is not IHeldStorage held ? null : held.Extent ?? (source is INativeRooted or INativeViewAnchor ? HeldSource(source)?.Extent : null);

    // The number-to-pointer conversion's own case: its number RESOLVED to a live Go box of another pointee type, and
    // the native box it mints over that number is a view of that box's pinned storage. A flagged order token keeps its
    // own carrier, which no door lets through.
    // A resolved box that itself names NATIVE memory (an element or field over a native window) keeps nothing, unless
    // the window was cut over a Go value, `&x.M[1]` with M held inline in x: the pointer is one into x then, and its place in
    // x is its identity.
    internal static object? KeptResolved(object? resolved, bool aliasesAnOrderToken) =>
        aliasesAnOrderToken || resolved is INativeIdentity { NativeIdentityOrZero: not 0 } && HeldSource(resolved) is null ? null : resolved;

    // The pointer to the Go value that a pointer to its memory was derived from, or null for C memory.
    internal static INilPointer? SourceOf(object box) => HeldSource(box) switch
    {
        FieldHold { Pointer: INilPointer field } => field,
        INilPointer source => source,
        _ => null
    };

    // The same for a pointer whose number is an order token.
    internal static INilPointer? SourceOfToken(object box, object? source, nuint token) =>
        (source ?? ManagedPointerTokens.Resolve(token)) is INilPointer { IsNilPointer: false } named && !ReferenceEquals(named, box) ? named : null;

    // unsafe.Add over an unsafe.Pointer that carries its box: the box the moved pointer carries, a native box AT the
    // new value that retains what the pointer carried. Null where there is nothing to keep (the pointer carried
    // nothing, or C memory alone), and for a token, whose arithmetic keeps its own route and which no door lets
    // through.
    internal static ж<byte>? Moved(object? carried, nuint value)
    {
        if (value == 0 || ManagedPointerTokens.IsTaggedToken(value) || Kept(carried) is not { } kept)
            return null;

        return new NativeBox<byte>(value, retainedSource: kept);
    }

    // The first MANAGED box `kept` was derived from, for the array-pointer view doors at an address inside a Go value
    // (design 13.2). A chain of derivations is walked as Token walks it, and through a view as well: an element of
    // a native-backed slice, or a native array window, that keeps a root was cut over that root. Null for C memory
    // alone and for a root that is no managed box, where nothing here knows the storage's end.
    internal static IHeldStorage? HeldSource(object? kept)
    {
        for (int hop = 0; kept is not null && hop < 64; hop++)
        {
            if (kept is INativeRooted { NativeRootAddress: not 0 } native)
            {
                kept = native.NativeDerivedFrom;
                continue;
            }

            if (kept is INativeViewAnchor { AnchoredRoot: { } root })
            {
                kept = root;
                continue;
            }

            // A field of an element of such a view, `&o.rows[1].n`.
            if (ViewUnder(kept) is { } view)
            {
                kept = view;
                continue;
            }

            // A field of a struct laid over a Go value's bytes, `&h.rows` with h over a []byte: the struct's own pointer was derived from it.
            if (kept is INativeIdentity { NativeIdentityOrZero: not 0 } and IFieldHolder { FieldSource: { } over })
            {
                kept = over;
                continue;
            }

            // A slice over a field of a struct that holds references: the hold answers for the field's bytes.
            if (kept is FieldHold field)
                return field;

            return kept is IHeldStorage storage && kept is INativeIdentity { NativeIdentityOrZero: 0 } &&
                   kept is IGoReflectBox { IsNilPointer: false, NamesZeroBase: false }
                ? storage
                : null;
        }

        return null;
    }

    // The length of an array of `asked` elements of `size` bytes at `address`, where an array of `own` lies that was cut over
    // `kept`: in a Go value it ends where the value does. It stands here and not on the box, so that it is compiled once.
    internal static nint LengthHeld(object? kept, nuint address, nint own, nint asked, int size) =>
        asked > own && HeldSource(kept) is { } origin && origin.TryHeldExtent(out _, out nuint end) ? Math.Clamp((nint)((end - address) / (nuint)size), own, asked) : asked;

    // THE ORDER TOKEN OF A DERIVED BOX (2026-11-14), read by unsafe.Pointer's equality and hash and by nothing else.
    //
    // A managed box is identified by its order token (allocation base + Go offset), which is stable and needs no
    // pin. A native box is identified by its address. A native box DERIVED from a managed box is the same Go pointer
    // as a managed pointer to that place (`unsafe.Add(p, 0)` is p; `unsafe.Add(unsafe.Pointer(&a[0]), 8)` is
    // `unsafe.Pointer(&a[1])`), so the two must answer ONE identity, or they compare unequal and hash apart. This
    // answers the derived box's place in the token space of what it was derived from: the source's token plus the
    // distance from the source's address to the box's own. The source of a derived box is held still for the box's
    // life (the derivation asked its number, which is the pin moment), so its address is the one the distance was
    // measured from. A chain of derivations is walked to its first managed source, in a LOOP: the distances are
    // summed link by link, and the first link that is not derived from a native address answers the base. It was a
    // call per link, and a pointer advanced 1,000,000 steps overflowed the stack when it was compared (Kept keeps
    // such a pointer one link long now; the loop is for a chain built any other way).
    //
    // A box over C memory alone, over an order token, or derived from a source with no address answers its own
    // number, as before.
    internal static nuint Token(INativeRooted box) => token(box.NativeRootAddress, box.NativeDerivedFrom);

    // The same for a view that keeps its root, `&b[1]` or b itself, b cut by unsafe.Slice or as an array over a Go value.
    internal static nuint PlaceOf(object box) => box switch
    {
        INativeRooted { NativeRootAddress: not 0 } native => Token(native),
        INativeViewAnchor { AnchoredRoot: { } root } and INativeIdentity { NativeIdentityOrZero: var address } => token(address, root),
        _ => 0
    };

    // The same place as a number (FieldPlaces.cs): counted from the number of the field that is held. The order token of a place
    // in an array counts from the array's own elements, and its number from the variable the array is in.
    internal static nuint NumberOf(object box) => box switch
    {
        INativeRooted { NativeRootAddress: not 0 } native => token(native.NativeRootAddress, native.NativeDerivedFrom, asNumber: true),
        INativeViewAnchor { AnchoredRoot: { } root } and INativeIdentity { NativeIdentityOrZero: var address } => token(address, root, asNumber: true),
        _ => 0
    };

    // The variable or the element that a field view is a view of, however many fields deep, or the pointer itself.
    internal static object OutermostSource(object pointer)
    {
        while (pointer is IFieldHolder { FieldSource: { } source })
            pointer = source;

        return pointer;
    }

    // The element that a field view is a view of, however many fields deep, where the element is one of a view that was cut over
    // a Go value: `&o.rows[1]` for `&o.rows[1].n`, rows held inline in o. Null for any other pointer.
    internal static INativeIdentity? ViewUnder(object pointer)
    {
        object root = OutermostSource(pointer);

        return !ReferenceEquals(root, pointer) && root is INativeViewAnchor { AnchoredRoot: not null } and INativeIdentity { NativeIdentityOrZero: not 0 } view ? view : null;
    }

    // The pointer to the Go value that a pointer to its memory was derived from, where the two name one place: &t.a[0] for the
    // *[16]byte that `(*[16]byte)(unsafe.Pointer(&t.a[0]))` is, and for its &b[0]. Null for any other.
    internal static INilPointer? SourceAtSamePlace(object box) =>
        box is INativeIdentity { NativeIdentityOrZero: not 0 } && SourceOf(box) is { } source && PlaceOf(box) == GoReflect.ArrayPlaceToken(source, 0)
            ? source
            : null;

    // Whether a pointer is the one to an array that a struct holds in its own bytes (ΔInlineArray), of the elements `array` has.
    internal static bool IsInlineFieldOf(object box, Type array) =>
        box is INativeIdentity { NativeIdentityOrZero: not 0 } && SourceOf(box) is IPointerBoxType source &&
        GoReflect.ElementType(source.PointerBoxType) is { } field && GoReflect.InlineArrayLength(field) > 0 &&
        GoReflect.ElementType(field) == GoReflect.ElementType(array);

    // The hold on the number field a pointer to native memory was cut or moved from, or null. Such a pointer's number is its
    // place in the field's variable, as the field's own is (FieldPlaces.cs).
    internal static FieldHold? HeldFieldOf(object? root) => root is null ? null : HeldSource(root) as FieldHold;

    // The hold on the field that such a pointer was cut or moved from and on those behind it, up to `end`, `*(*uint64)(p)` with p the
    // pointer to the first of two uint32 fields. Null where they do not lie here as in Go: the CLR may have others there.
    internal static FieldHold? HoldTo(object? root, nuint end) =>
        HeldFieldOf(root) is { } hold && ReinterpretAliasing.UltimateRoot(hold.Pointer) is IFieldHolder field &&
        field.HoldField(hold.Pointer, end - hold.Address) is { } longer && longer.End >= end ? longer : null;

    // Whether a pointer at `address` may read `used` bytes at `offset`: inside its object, or from a field over those behind it that lie here
    // as in Go.
    internal static bool Reaches(NativeExtent extent, object? source, nuint address, nuint offset, nuint used) =>
        extent.Covers(address + offset, used) || extent.IsField && extent.Covers(address, 1) && HoldTo(source, address + offset + used) is not null;

    // The Go pointer that a pointer to native memory was cut or moved from, where that one's number is its place: the pointer
    // to such a field, or to an array held inline in an element of another array (HeldArrays.cs). Null for any other. Asked when
    // a number is made: the first number asked of an array settles which of the two its numbers are.
    internal static INilPointer? PlacedSource(object? root) => root is null ? null : HeldSource(root) switch
    {
        FieldHold hold => hold.Pointer as INilPointer,
        IFieldHolder { NumberIsItsPlace: true } source => source as INilPointer,
        _ => null
    };

    // The Go pointer that such a box was derived from, and the bytes it was moved from there; the box itself where it names no
    // native memory. False for C memory.
    internal static bool TryOrigin(object box, out INilPointer origin, out nuint moved)
    {
        moved = 0;
        origin = (box as INilPointer)!;

        return box switch
        {
            INativeRooted { NativeRootAddress: var address and not 0 } native => tryOrigin(address, native.NativeDerivedFrom, out origin, out moved),
            INativeIdentity { NativeIdentityOrZero: var at and not 0 } => DerivedPlaces.TryOrigin(box, at, out origin, out moved),
            _ => origin is { IsNilPointer: false }
        };
    }

    private static nuint token(nuint address, object? from, bool asNumber = false) =>
        !tryOrigin(address, from, out INilPointer origin, out nuint moved) ? moved :
        asNumber && PlacedSource(from) is not null ? unchecked(origin.Number() + moved) : GoReflect.ArrayPlaceToken(origin, moved);

    // Where there is no such pointer, `moved` is the address itself.
    private static bool tryOrigin(nuint address, object? from, out INilPointer origin, out nuint moved)
    {
        origin = null!;
        moved = 0;

        while (true)
        {
            nuint at;

            if (from is INativeRooted { NativeRootAddress: var link and not 0 } inner)
                (at, from) = (link, inner.NativeDerivedFrom);
            else if (from is INativeViewAnchor { AnchoredRoot: { } root } and INativeIdentity { NativeIdentityOrZero: var view and not 0 })
                (at, from) = (view, root); // an array held inline, or an element of a slice over one, was cut over the root it keeps
            else
                break;

            moved = unchecked(moved + (address - at));
            address = at;
        }

        if (from is FieldHold { Pointer: INilPointer field } hold)
        {
            origin = field;
            moved = unchecked(address - hold.Address + moved);
            return true;
        }

        if (from is IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false } source && source is INilPointer tokened)
        {
            nuint held = source.NativeArgumentAddress();

            if (held != 0 && !ManagedPointerTokens.IsTaggedToken(held))
            {
                origin = tokened;
                moved = unchecked(address - held + moved);
                return true;
            }
        }

        moved = unchecked(address + moved);
        return false;
    }
}

// Whether a box names native memory, asked without its pointee type.
internal interface INativeIdentity
{
    nuint NativeIdentityOrZero { get; }
}

public abstract partial class ж<T> : INativeIdentity
{
    nuint INativeIdentity.NativeIdentityOrZero => NativeIdentity;
}

// The root an unsafe.Slice over a pointer that is not C memory alone keeps, with no word added to slice<T>: a
// native-backed slice's array field is unused (it holds the shared empty array), so such a slice is given its OWN
// zero-length array, and that array is tied to the root in GoBoxTables.SliceRoots. A re-slice passes the array along,
// so the root lives as long as any slice cut from the first, and an element or SliceData of one is minted retaining
// the root.
internal static class NativeSliceAnchors<T>
{
    // The anchor array for a slice over `root`'s memory, or null when there is nothing to keep.
    internal static T[]? For(object? root)
    {
        if (root is null)
            return null;

        T[] anchor = new T[0];
        GoBoxTables.SliceRoots.Add(anchor, root);

        return anchor;
    }

    // A slice over foreign pointer WORDS is read into a fresh managed array (NativePointerWords.Window), which keeps
    // nothing of the memory it was read from. Over a pointer that is not C memory alone, that array is tied to the
    // root here, so the slice keeps the view it was read over (unsafe.Slice with a pointer element; DESIGN-interior-
    // pointer-root 4.5). A slice with no elements keeps nothing.
    internal static void Keep(in slice<T> words, object? root)
    {
        if (root is not null && words.m_array is { Length: > 0 } array)
            GoBoxTables.SliceRoots.AddOrUpdate(array, root);
    }

    // The root tied to an anchor array, or null.
    internal static object? OfAnchor(T[]? anchor) =>
        anchor is not null && GoBoxTables.SliceRoots.TryGetValue(anchor, out object? root) ? root : null;

    // The pointer the element at `address` of a native-backed slice IS, when the slice's root is a Go pointer of the
    // element's own type held still at exactly that address, else null (the element is then the address box over it).
    // unsafe.Slice roots a slice over ONE variable or field in the pointer it was given (its single-element arm), so
    // `&s[0] == &k` and `unsafe.SliceData(s) == &k` read true, as Go's do, where an address box read them false: a
    // native box never equals a managed pointer (COORD 063714Z, NOTE 4). Only a slice with a root pays the compare.
    internal static unsafe ж<T>? SourceAt(object? root, nuint address) =>
        root is FieldHold { Pointer: ж<T> field } hold ? (hold.Address == address ? field : null) :
        root is ж<T> source && source.StorageKind is PointerStorage.Pinnable &&
        (nuint)System.Runtime.CompilerServices.Unsafe.AsPointer(ref source.ValueSlot) == address
            ? source
            : null;

    // The root a native-backed slice keeps, or null: one reference compare for every slice that keeps none.
    internal static object? Of(in slice<T> view) =>
        view.IsNativeBacked && !ReferenceEquals(view.m_array, Array.Empty<T>()) && GoBoxTables.SliceRoots.TryGetValue(view.m_array, out object? root)
            ? root
            : null;
}
