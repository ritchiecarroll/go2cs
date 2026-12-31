// ж.PointerHelpers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// The methods of <see cref="ж{T}"/> that never use T. In that class each would be compiled once for each pointer type, about
/// 1,600 times in a program of some size (GenericSharedCodeTests).
/// </summary>
internal static class PointerHelpers
{
    // Callers branch on IsNative before the word ops (the documented contract); reaching a base
    // body is a caller defect, kept loud exactly as the old wrong-kind arms were.
    internal static InvalidOperationException NonNativeWordAccess() =>
        new("Pointer-word access is only meaningful for a NATIVE-backed pointer; callers branch on IsNative.");

    // A field of a struct in NATIVE memory (Go's `&p.f` with p a native pointer) is a native box at the field's GO
    // offset, not a managed view at its CLR slot. The CLR layout of a converted struct is not always Go's: a value
    // embed's storage is declared after the converter's fields, and an array or pointer field is a managed
    // reference. So the slot is not where Go, or a native callee, put the field: runtime's lfstack node
    // `&n.LFNode` read 8 bytes past the 512-aligned node and failed its tagged-pointer pack. A managed root pays
    // one type test; a root whose field offset cannot be known keeps its view. An array field is a native window
    // with its declared Go length (FieldRefBox.NativeFieldBox), so its elements are reached at Go's bytes too.
    internal static ж<TElem> nativeFieldView<TElem>(ж<TElem> view) =>
        view is FieldRefBox<TElem> fieldRef && fieldRef.NativeFieldBox() is { } native ? native : view;

    internal static InvalidOperationException notAnArrayOrSlice() =>
        new("Cannot get pointer to element at index, type is not an array or slice.");

    // An allocation's token base: its UNIQUE allocation id (ManagedPointerTokens.NextIdentity: 29
    // bits, never 0) lifted clear of the low 32 bits, so every base is 8-aligned and the whole low
    // half is available to carry a within-allocation displacement -- and TAGGED non-canonical, so
    // the value announces itself as a token.
    //
    // THE TAG (DESIGN-token-value-tag-refusal.md outcome B). x86-64 requires bits 63..47 of a
    // valid user-mode address to be ALL EQUAL. Forcing bit 63 = 1 and bit 47 = 0 makes every
    // token non-canonical, so no real address can be mistaken for a token and no token for an
    // address -- by construction rather than by table, which is what lets the syscall trampoline
    // refuse one from the VALUE alone (see ManagedPointerTokens.IsTaggedToken, which reads back
    // exactly the two bits this sets -- they are declared there so mint and door cannot drift).
    //
    //     bit 63 | bit 62 | 61..48 id hi | bit 47 | 46..32 id lo | 31..0 displacement
    //        1   |    0   |    14 bits   |    0   |    15 bits   |      32 bits
    //
    // The displacement stays 32 bits, so ElemRefBox's absolute index, FieldRefBox's offset and
    // ManagedPointerTokens.IsTokenArithmetic's `& ~0xFFFFFFFF` are all untouched and the ordering
    // contract is unchanged.
    //
    // THE ID (option 3, ruling 2026-09-30). The base was the CLR identity hash, which is not unique: two
    // LIVE objects share one (the first pair among live boxes came after 4622 of them), and because a
    // reference-bearing box registers its token on every uintptr conversion and the registry keeps the
    // last writer, `(*T)(uintptr)p` of the first box's number resolved to the second -- a silent wrong
    // object. An id names one allocation. Bit 62 is clear by construction (the 14-bit hi mask), so a
    // base never meets ManagedPointerTokens' identity band. Ids wrap after 2^29 mints: only an
    // allocation that stays live across that many token reads can share its id.
    internal static nuint AllocationBase(ulong id) => ManagedPointerTokens.AllocationBaseOf(id);

    // Puts the address of the field that `value` names in its place, and in `carried` the pointer that holds the field there.
    internal static bool viewHeldField(ref uintptr value, ref object? carried, ref object? resolved)
    {
        if (FieldPlaces.HoldAt((nuint)value.Value, out nuint at) is not { } hold)
            return false;

        value = (uintptr)at;
        carried = new NativeBox<byte>(at, retainedSource: hold);
        resolved = null;
        return true;
    }
}
