// ж.FieldRefBox.Shared.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using static go2cs.Symbols;
using static go.golib.PointerHelpers;

namespace go.golib;

/// <summary>
/// The part of <see cref="FieldRefBox{T}"/> that does not depend on the type of the field: what an accessor delegate names,
/// and where that field is. A method of a generic class is compiled once for each type argument, about 1,600 times in a
/// program of some size, so a method that never uses the argument stands here (GenericSharedCodeTests).
/// </summary>
internal static class FieldRefBox
{
    // Where this field's displacement is counted from: an element or field view's own token, which
    // already carries its Go offset within the allocation, else the allocation's base. Option 3 gave
    // every view the allocation's base, so &s[0].f and &s[1].f, and &o.X.f and &o.Y.f, shared a number.
    internal static nuint SourceBase(object source) =>
        source is IInteriorPointer interior && interior.PointerOrderToken is var token and not 0 ? token :
        source is golib.IArrayPointer { ArrayToken: var start and not 0 } ? start :
        AllocationBase(ManagedPointerTokens.AllocationIdOf(source));

    // A directly declared array field's Go length (its [N]), read from the struct's Go fields: -1 when the
    // field is promoted, not an array, or not one-dimensional, so the caller keeps its route.
    internal static nint GoArrayLengthOf(object source, Delegate fieldId) =>
        GoArrayDimsOf(source, fieldId) is { Length: 1 } dims ? dims[0] : -1;

    // The declared Go lengths of a directly declared array field, outermost first, or null.
    internal static nint[]? GoArrayDimsOf(object source, Delegate fieldId)
    {
        if (PointeeTypeOf(source) is not { } structType || FieldNameOf(fieldId) is not { } fieldName)
            return null;

        return s_goArrayDims.GetOrAdd((structType, fieldName), static key =>
        {
            GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(key.Item1);
            int index = IndexOfAccessorField(fields, fields.Length, key.Item2);

            return index >= 0 && fields[index].Path.Length == 1 && fields[index].ArrayDims is { Length: > 0 } dims ? dims : null;
        });
    }

    private static readonly ConcurrentDictionary<(Type, string), nint[]?> s_goArrayDims = new();

    // A field's Go offset per accessor, memoized beside the displacement above and on the same terms: an
    // entry records the source type it was resolved for, so it is exact on a match and re-resolved on a
    // mismatch. Resolving reads the field's name off the delegate and slices it, which allocates; the door
    // asks on every call. -1 is "no Go layout", and it is cached too.
    internal static nint GoFieldOffsetOf(object source, Delegate fieldId)
    {
        Type sourceType = source.GetType();

        if (GoBoxTables.GoOffsetsByAccessor.TryGetValue(fieldId, out GoBoxTables.FieldGoOffset? cached) && ReferenceEquals(cached.SourceType, sourceType))
            return cached.Value;

        nint offset = IsReinterpretAccessor(fieldId) ? 0 :
            PointeeTypeOf(source) is { } structType && FieldNameOf(fieldId) is { } fieldName
                ? s_goFieldDisplacements.GetOrAdd((structType, fieldName), static key => ResolveGoFieldOffset(key.Item1, key.Item2))
                : -1;

        GoBoxTables.GoOffsetsByAccessor.AddOrUpdate(fieldId, new GoBoxTables.FieldGoOffset(sourceType, offset));

        return offset;
    }

    // A view cut over a field that was held still, whose number is its place (FieldRefBox<T>.NamesHeldField).
    internal static bool NumbersItsPlace(object source) => source is IFieldHolder { NumberIsItsPlace: true };

    // A variable or an element that holds a reference, and is at no native address.
    internal static bool IsHeldRoot(object source) =>
        source is IFieldHolder { RootHoldsReferences: true } && source is not INativeIdentity { NativeIdentityOrZero: not 0 };

    internal static bool SameSource(object source1, object source2)
    {
        return ReferenceEquals(source1, source2) ||
               (source1 is INilPointer && source2 is INilPointer && source1.Equals(source2));
    }

    internal static int SourceIdentityHash(object source)
    {
        return source is INilPointer parent ? parent.GetHashCode() : RuntimeHelpers.GetHashCode(source);
    }

    // The displacement a field view adds to its source's allocation base, cached by the accessor delegate
    // (the view's identity token). A view is cached per (box, accessor), so every FRESH box pays its
    // view's first token, and resolving it by name costs a Type[] (PointeeTypeOf's generic-argument
    // read) and a sliced name string (FieldNameOf) each time. The answer is a pure function of the
    // source box's TYPE and the accessor, so an entry that records the source type it was resolved for
    // is exact on a match and re-resolves on a mismatch -- no assumption about which boxes an accessor
    // serves. Weak on the delegate: an accessor built per call leaves nothing behind.
    internal static nuint GoFieldDisplacement(object source, Delegate fieldId)
    {
        Type sourceType = source.GetType();

        if (GoBoxTables.DisplacementsByAccessor.TryGetValue(fieldId, out GoBoxTables.FieldDisplacement? cached) && ReferenceEquals(cached.SourceType, sourceType))
            return cached.Value;

        nuint displacement = ResolveGoFieldDisplacement(source, fieldId);
        GoBoxTables.DisplacementsByAccessor.AddOrUpdate(fieldId, new GoBoxTables.FieldDisplacement(sourceType, displacement));

        return displacement;
    }

    private static nuint ResolveGoFieldDisplacement(object source, Delegate fieldId)
    {
        if (IsReinterpretAccessor(fieldId))
            return 0;

        Type? structType = PointeeTypeOf(source);
        string? fieldName = FieldNameOf(fieldId);

        if (structType is not null && fieldName is not null &&
            s_goFieldDisplacements.GetOrAdd((structType, fieldName), static key => ResolveGoFieldOffset(key.Item1, key.Item2)) is { } offset && offset >= 0)
        {
            return (nuint)offset;
        }

        return unchecked((nuint)(uint)fieldId.GetHashCode());
    }

    private static readonly ConcurrentDictionary<(Type, string), nint> s_goFieldDisplacements = new();

    // The field's Go offset in structType: a field of its own, else a field PROMOTED through VALUE embeds, by Go's rule --
    // the shallowest depth that has the name wins, and it must hold exactly one (an ambiguous name selects nothing). A
    // promotion through an embedded POINTER is not followed: it names storage in another allocation, and the converter
    // roots those views at the pointer. Without the promoted arm, converted code's flat `&o.X` (`Ꮡo.of(Outer.ᏑX)`) had no
    // offset and fell to a hash displacement, so its order token could not agree with the nested `&o.Inner.X`'s.
    private static nint ResolveGoFieldOffset(Type structType, string fieldName)
    {
        List<(Type type, nint baseOffset)> level = [(structType, 0)];

        for (int depth = 0; depth < 16 && level.Count > 0; depth++)
        {
            List<(Type type, nint baseOffset)> next = [];
            nint found = -1;
            int matches = 0;

            foreach ((Type type, nint baseOffset) in level)
            {
                if (GoReflect.GoFieldOffsets(type) is not { } offsets)
                    continue;

                GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(type);
                int index = IndexOfAccessorField(fields, offsets.Length, fieldName);

                for (int i = 0; i < fields.Length && i < offsets.Length; i++)
                {
                    if (i == index)
                    {
                        found = baseOffset + offsets[i];
                        matches++;
                    }
                    else if (fields[i].Embedded && fields[i].Type.IsValueType)
                    {
                        next.Add((fields[i].Type, baseOffset + offsets[i]));
                    }
                }
            }

            if (matches > 0)
                return matches == 1 ? found : -1;

            level = next;
        }

        return -1;
    }

    // The Go field an accessor's name stands for, -1 when there is none. The accessor has the name of the C# member, which
    // is Δ-led where the converter renamed the field (`ᏑΔT` for the field T of `Own[T any]`, `ᏑΔNode` for the field Node of
    // Node), and also where Go's own name starts with Δ. The Go fields have their Go names, so the name as it is comes first.
    private static int IndexOfAccessorField(GoReflect.GoFieldInfo[] fields, int count, string accessorName)
    {
        int index = indexOf(accessorName);

        return index < 0 && accessorName.StartsWith(ShadowVarMarker, StringComparison.Ordinal) ? indexOf(accessorName[ShadowVarMarker.Length..]) : index;

        int indexOf(string goName)
        {
            for (int i = 0; i < fields.Length && i < count; i++)
            {
                if (fields[i].Name == goName)
                    return i;
            }

            return -1;
        }
    }

    // The type a source box points AT: `ж<S>` → S — the shared base-chain walk, so it answers for
    // every constructed box including the per-kind subclasses.
    internal static Type? PointeeTypeOf(object source)
    {
        return GoReflect.TryBoxPointee(source.GetType(), out Type? pointee) ? pointee : null;
    }

    // The Go field name behind an accessor delegate, in either spelling the two construction paths
    // produce (go2cs-gen's TypeGenerator and GoReflect.buildFieldAccessor) — a contract between
    // siblings, not a guess about arbitrary delegates.
    private const char PointerFieldAccessorPrefix = 'Ꮡ';

    internal static string? FieldNameOf(Delegate fieldId)
    {
        string name = fieldId.Method.Name;

        if (name.StartsWith(GoReflect.FieldAccessorPrefix, StringComparison.Ordinal))
            return name[GoReflect.FieldAccessorPrefix.Length..];

        return name.Length > 1 && name[0] == PointerFieldAccessorPrefix ? name[1..] : null;
    }

    // ReinterpretUnaliased's refusing accessor is a reinterpret view too: same address, same root.
    internal static bool IsReinterpretAccessor(Delegate fieldId) =>
        fieldId.Method is { Name: nameof(ж<byte>.ReinterpretRef) or nameof(ж<byte>.RootReinterpretRef) or nameof(ж<byte>.UnaliasedRef), DeclaringType: { IsGenericType: true } owner } &&
        owner.GetGenericTypeDefinition() == typeof(ж<>);

    // Whether the bytes from start to end lie in the variable (FieldRefBox<T>.HoldField).
    internal static bool Inside(IFieldHolder variable, nuint start, nuint end)
    {
        variable.Slot(out nuint first, out nuint last);
        return start >= first && end <= last;
    }

    // ---- two views of fields of one type (FieldRefBox<T>.Equals) ----

    // The same Go address reached through DIFFERENT sources: converted code's flat promoted `&o.X` is one view over
    // `o`, the nested `&o.Inner.X` (and reflect's FieldByName("X").Addr(), which builds the nested chain) a view over
    // `o`'s view of Inner. Go says they are one pointer.
    internal static bool SameField(INilPointer view, object source, Delegate token, INilPointer other, object otherSource, Delegate otherToken)
    {
        if (!SameSource(source, otherSource))
            return SameGoAddress(view, other);

        if (token.Equals(otherToken))
            return true;

        // Two REINTERPRET views of one source are one Go address: each is its source's own storage at offset 0, whatever
        // accessor spelled it -- ReinterpretRef<TDst> for a direct `(*U)(p)`, RootReinterpretRef for a chain re-viewed at
        // its root, UnaliasedRef for a pair that cannot alias (its reads refuse; its address does not change). Go's `==` on
        // pointers is address equality, so no field offset is needed, and SameGoAddress below would need an EXACT order
        // token the source may not have (a field whose Go offset cannot be resolved).
        if (IsReinterpretAccessor(token) && IsReinterpretAccessor(otherToken))
            return true;

        // The same field reached by the OTHER construction path: converted code's `&s.A` carries go2cs-gen's
        // generated `ᏑA` accessor, reflect's `Field(i).Addr()` carries GoReflect's `goref_A`. Over the same
        // source they are one Go pointer, so compare by the Go field NAME each token spells -- the key
        // PointerOrderToken already resolves both spellings by, which is why their uintptrs always agreed
        // while == answered false and a map keyed by one missed the other (box-equality census, 2026-09-29).
        // "Same declaring type" holds by construction: both tokens are resolved against the one source's pointee.
        // (A PROMOTED field reached two ways has two SOURCES, a flat view over the outer box and a nested chain;
        // the different-sources arm above, SameGoAddress, answers it.)
        if (FieldNameOf(token) is { } name && name == FieldNameOf(otherToken))
            return true;

        // Two DIFFERENT fields of one source sit at one Go offset only when one is zero-size; Go's comparison then may
        // answer either way, and the address it compares answers equal (SameGoAddress).
        return SameGoAddress(view, other);
    }

    // Two managed-rooted field views of ONE root allocation at ONE Go offset are one Go pointer: the same allocation
    // (ReferentObject resolves an of() chain to its root) and the same order token (allocation base plus the Go offset,
    // composed down the chain). The root itself is asked and not its number: the numbers start again after 2^29
    // allocations, so two live variables can hold one (J455; GolibTests PointerNumberReuseTests). The type of the field is the
    // same by construction (Equals(ж<T>)), and a pointer of another type at that offset is another Go type, never compared equal. Both tokens must be EXACT -- every hop's offset resolved from the
    // Go layout -- since an unresolved hop falls to a hash displacement that could agree by accident. A native-rooted view
    // keeps its address comparison above. Two zero-size fields at one offset compare equal here, which Go allows: "Pointers
    // to distinct zero-size variables may or may not be equal" (The Go Programming Language Specification, Comparison
    // operators).
    private static bool SameGoAddress(INilPointer view, INilPointer other) =>
        view is INativeIdentity { NativeIdentityOrZero: 0 } and IExactOrderToken { OrderTokenIsExact: true } &&
        other is INativeIdentity { NativeIdentityOrZero: 0 } and IExactOrderToken { OrderTokenIsExact: true } &&
        (view.PointerOrderToken == other.PointerOrderToken && ReferenceEquals(view.ReferentObject, other.ReferentObject) ||
         IsPlaceInInlineArray(view, other) || IsPlaceInAView(view, other) || IsPlaceInAView(other, view));

    // Whether `inView`, a field of an element of a view that was cut over a Go value (`&o.rows[1].n`, rows held inline in o),
    // is `other`, which names the variable itself: a pointer that was moved there (`unsafe.Add(unsafe.Pointer(o), 40)`). The
    // first one's token is an address, and the other's is the variable's token and Go's offset.
    private static bool IsPlaceInAView(INilPointer inView, INilPointer other) =>
        ManagedPointerTokens.IsTaggedToken(other.PointerOrderToken) && !ManagedPointerTokens.IsTaggedToken(inView.PointerOrderToken) &&
        NativeDerivation.ViewUnder(inView) is { } view && NativeDerivation.TryOrigin(view, out INilPointer origin, out _) &&
        ReferenceEquals(origin.ReferentObject, other.ReferentObject) && GoReflect.OrderPlace(inView) == other.PointerOrderToken;

    // `(*int32)(unsafe.Pointer(&o.tail))` is `&o.tail.rows[0].n` where tail begins with rows, an array held inline. The field of the element
    // counts from the address of o's memory (NativeDerivation.ViewUnder) and the other pointer from o's token, so the place is asked.
    // Two pointers that count from one kind of number are settled by it.
    private static bool IsPlaceInInlineArray(INilPointer view, INilPointer other) =>
        ManagedPointerTokens.IsTaggedToken(view.PointerOrderToken) is var tagged && tagged != ManagedPointerTokens.IsTaggedToken(other.PointerOrderToken) &&
        (tagged ? IsPlaceOf(other, view) : IsPlaceOf(view, other));

    private static bool IsPlaceOf(INilPointer field, INilPointer managed) =>
        NativeDerivation.ViewUnder(field) is { } view && DerivedPlaces.IsPlaceOf(view, field.PointerOrderToken, managed);

    // The hash of a field whose place is not settled by its root and its Go offset. A field of an element of an array held inline,
    // `&h.rows[1].n`, hashes by its own address, as the moved pointer does that equals it. Its element's hash is the hash of the
    // place where the element starts: over a []byte, that of another byte.
    internal static int HashOfUnexact(IFieldHolder field, object source)
    {
        if (NativeDerivation.ViewUnder(field) is not { } view)
            return SourceIdentityHash(source);

        field.Slot(out nuint address, out _);
        int hash = DerivedPlaces.HashOf(view, address);
        GC.KeepAlive(field);
        return hash;
    }

    // ---- the identity facts (FieldRefBox<T>.IdentityFacts) ----

    internal const byte FactsKnown = 1, FactNativeRooted = 2, FactExact = 4, FactManagedExact = 8, FactHeldField = 16, FactHeldKnown = 32;

    internal static byte ComputeIdentityFacts(object source, Delegate token)
    {
        byte facts = FactsKnown;

        // Native memory, recursively through an of() chain (INativeRooted).
        bool nativeRooted = source is INativeRooted { IsNativeRooted: true };

        // Base plus Go offsets all the way down: this field's offset resolved, and its source's token exact in turn (a root
        // box's base is; an element view's index times the Go stride is).
        bool exact = GoFieldOffsetOf(source, token) >= 0 && source is not IExactOrderToken { OrderTokenIsExact: false };

        if (nativeRooted)
            facts |= FactNativeRooted;

        if (exact)
            facts |= FactExact;

        if (!nativeRooted && exact && source switch
            {
                IExactOrderToken view => view.IsManagedExact,
                IPlainHeapRoot root => root.IsPlainHeapRoot,
                _ => false
            })
        {
            facts |= FactManagedExact;
        }

        return facts;
    }

    // ---- a field held still, and its number (ж.FieldHold.cs) ----

    // Whether this is a field of an element of an array whose numbers are places (HeldArrays.cs). The element settles that.
    private static bool IsInHeldArray(object field) => NativeDerivation.OutermostSource(field) is IHeldElement element && NumbersItsPlace(element);

    internal static bool IsInHeldStorage(object field, object source) =>
        NativeDerivation.ViewUnder(field) is { } view ? NumbersItsPlace(view) :
        IsHeldRoot(source) || IsInHeldArray(field) && source is not INativeIdentity { NativeIdentityOrZero: not 0 };

    internal static nuint RegisterPlace(INilPointer field, object source, Delegate token, bool nativeRooted)
    {
        if (nativeRooted)
            return unchecked(((INilPointer)source).Number() + (nuint)GoFieldOffsetOf(source, token));

        // A field of an element of a view: from the element's number on.
        if (NativeDerivation.ViewUnder(field) is { } view)
            return unchecked(((INilPointer)view).Number() + (field.PointerOrderToken - view.NativeIdentityOrZero));

        return FieldPlaces.Register(field.PointerOrderToken, field);
    }

    // The hold on a field that has an address and no reference in it, or null where its variable holds none either.
    internal static FieldHold? HoldField(IFieldHolder field, object source, object pointer, nuint wanted)
    {
        if (!(field.RootHoldsReferences || IsInHeldArray(field)) || field is INativeIdentity { NativeIdentityOrZero: not 0 } || NativeDerivation.ViewUnder(field) is not null)
            return null;

        object target = ((INilPointer)field).ReferentObject;
        ObjectPin pin = ObjectPin.Of(target);
        field.Slot(out nuint address, out nuint end);
        nuint start = address;
        IFieldHolder? holder = null;

        // Out to the largest value around the field that holds no reference. A view on the way, `(*pair)(unsafe.Pointer(&x))`,
        // is asked as what it is a view of, which knows its own size.
        for (object? outer = source; outer is not null;)
        {
            if (ReinterpretAliasing.UltimateRoot(outer) is not IFieldHolder { PointeeHoldsReferences: false } plain)
            {
                holder = ReinterpretAliasing.UltimateRoot(outer) as IFieldHolder;
                break;
            }

            plain.Slot(out nuint first, out nuint last);

            if (first <= start && last >= end)
                (start, end) = (first, last);

            outer = plain.FieldSource;
        }

        // The elements of an array lie one after another, as Go's do.
        if (NativeDerivation.OutermostSource(field) is IHeldElement { HeldStorage: { } elements })
            (start, end) = HeldArrays.Extent(elements);

        if (end - address < wanted && holder is not null)
            end = FieldPlaces.EndOfRun(holder, start, end, address + wanted);

        // The referent is the object the field is in for every pointer the converter makes. It is checked, because a hold on
        // another object would let this one move under the slice.
        bool inside = target switch
        {
            Array { Length: > 0 } backing =>
                start >= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, 0) &&
                end <= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, backing.Length),
            IFieldHolder variable => Inside(variable, start, end),
            _ => false
        };

        return inside ? pin.HoldOn(pointer, target, address, start, end) : null;
    }

    // ---- the rest ----

    // A pointer variable viewed as a pointer of another type writes the store back (PointerWordViews.cs).
    // A field of a slice, string or interface header is the header's to commit, as the generated field setter does.
    internal static void CommitHeader(object source)
    {
        if (source is PointerWordView view)
            view.Commit();
        else
            (source as IHeaderCommit)?.CommitField();
    }

    // ReinterpretUnaliased's accessor, which refuses every read.
    internal static bool IsUnaliasedAccessor(Delegate token) => token.Method.Name == nameof(ж<byte>.UnaliasedRef);

    internal static ArrayFieldStep NewStep(Delegate token, nuint start, nuint size) => new(token, start, size);
}
