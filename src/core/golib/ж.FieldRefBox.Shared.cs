// ж.FieldRefBox.Shared.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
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
}
