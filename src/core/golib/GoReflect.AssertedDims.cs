// GoReflect.AssertedDims.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections;
using System.Collections.Concurrent;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// ASSERTED LENGTHS -- a Go array's length is part of its type and array<T> does not carry it, so `x.([4]int)` of a
// [3]int, and `x.([][2]int)` of a [][3]int, are one C# type test. The converter states the asserted type's lengths at
// the assertion (builtin.SizedAssertions.cs) and this file asks the value whether it agrees.
//
// The lengths are the descriptor cargo's flat list: every unnamed array on the element chain, outermost first, through
// slices, pointers, map values and channels. A named type ends the list, for its C# type is its own identity. The
// lengths of a map's KEY are a second list, for the first map the chain reaches.
//
// A value answers from its elements, or from the record its creation made (WithElemDims, NilContainerBoxOfDims,
// NilBoxOfDims, ChanCargo). One with neither -- an empty container no site recorded -- cannot be told apart, and AGREES:
// refusing it would fail an assertion Go accepts. KnownIssues.md states that limit.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    /// <summary>
    /// Whether a value of the asserted C# type also has the asserted Go lengths, as far as the value can show.
    /// </summary>
    internal static bool AssertedDimsAgree(object value, ReadOnlySpan<nint> dims, ReadOnlySpan<nint> keyDims)
    {
        // A *[N]byte is the shape a buffer pool hands back on every request (`pool.Get().(*[4096]byte)`): its length is
        // read in place, where the walk below boxes the array it points at.
        if (dims.Length == 1 && value is ж<array<byte>> bytes && !((INilPointer)bytes).IsNilPointer)
            return bytes.Value.Length == dims[0];

        if (dims.Length > 0 && chainDimsAgree(value, dims, 0) == false)
            return false;

        if (keyDims.Length == 0)
            return true;

        nint[]? keys = KindOf(value.GetType()) == Map ? MapKeyArrayDims(value) : ElemChainKeyDims(value) ?? PointeeMapKeyDims(value);

        return prefixAgrees(keys, keyDims) != false;
    }

    /// <summary>Whether a func value's signature has the lengths <paramref name="sig"/> states, as far as the value records them.</summary>
    internal static bool AssertedSigAgrees(object func, GoSigDims sig)
    {
        return slotsAgree(FuncParamDims(func), sig.Ins) && FuncSigDims(func) is var own && (own is null ||
               slotsAgree(own.Outs, sig.Outs) && nestedAgree(own.NestedIns, sig.NestedIns) && nestedAgree(own.NestedOuts, sig.NestedOuts));
    }

    // true or false when the value answers, null when it cannot.
    private static bool? chainDimsAgree(object? value, ReadOnlySpan<nint> dims, int depth)
    {
        object? box = unwrapAdapters(value);

        if (box is null || depth > MaxLayoutDepth)
            return null;

        Type type = box.GetType();
        nint kind = KindOf(type);

        if (kind == Array)
        {
            if (box is not IArray array)
                return null;

            if (array.Length != dims[0])
                return false;

            return dims.Length == 1 ? true : firstAnswer(array, dims[1..], depth);
        }

        nint[]? known = kind switch
        {
            Slice => SliceElemArrayDims(box),
            Pointer => PointeeArrayDims(box),
            Map => MapElemArrayDims(box),
            Chan => (box as IChannel)?.Cargo?.ElemDims,
            _ => null
        };

        bool? agrees = prefixAgrees(known, dims);

        if (agrees == false || known is not null && known.Length >= dims.Length)
            return agrees;

        // What was recorded stops short of the asserted chain (`[][][3]int` records nothing): ask the elements.
        bool? below = kind switch
        {
            Slice => box is IArray slice ? firstAnswer(slice, dims, depth) : null,
            Pointer => box is INilPointer { IsNilPointer: true } ? null : chainDimsAgree(ReadPointerSlot(box), dims, depth + 1),
            Map => firstMapEntry(box, out _, out object? element) ? chainDimsAgree(element, dims, depth + 1) : null,
            _ => null
        };

        return below ?? agrees;
    }

    // The first element that answers: a nil or empty one in front of it has nothing to show.
    private static bool? firstAnswer(IArray sequence, ReadOnlySpan<nint> dims, int depth)
    {
        for (nint i = 0; i < sequence.Length; i++)
        {
            if (chainDimsAgree(sequence[i], dims, depth + 1) is { } answer)
                return answer;
        }

        return null;
    }

    // Two flat lists of one element chain agree where both speak; either may stop early.
    private static bool? prefixAgrees(nint[]? known, ReadOnlySpan<nint> dims)
    {
        if (known is null)
            return null;

        int length = Math.Min(known.Length, dims.Length);

        return known.AsSpan(0, length).SequenceEqual(dims[..length]);
    }

    private static bool slotsAgree(nint[]?[]? known, nint[]?[]? asserted)
    {
        for (int i = 0; i < Math.Min(known?.Length ?? 0, asserted?.Length ?? 0); i++)
        {
            if (asserted![i] is { } slot && prefixAgrees(known![i], slot) == false)
                return false;
        }

        return true;
    }

    private static bool nestedAgree(GoSigDims?[]? known, GoSigDims?[]? asserted)
    {
        for (int i = 0; i < Math.Min(known?.Length ?? 0, asserted?.Length ?? 0); i++)
        {
            if (known![i] is { } own && asserted![i] is { } slot &&
                !(slotsAgree(own.Ins, slot.Ins) && slotsAgree(own.Outs, slot.Outs) && nestedAgree(own.NestedIns, slot.NestedIns) && nestedAgree(own.NestedOuts, slot.NestedOuts)))
            {
                return false;
            }
        }

        return true;
    }

    private static readonly ConcurrentDictionary<(Type, Type), bool> s_identicalDynamicStructs = new();

    /// <summary>
    /// Whether two lifted struct types stand for one Go struct type: the same fields in the same order, each with the
    /// same type, array lengths, tag and embedding.
    /// </summary>
    /// <remarks>
    /// Each spelling of a struct literal type lifts to a C# type of its own, so the assertion between two of them is
    /// decided here. A field whose own type is or holds another lifted struct has two C# types for one Go type and is
    /// not compared further; the copy that follows refuses it if they differ.
    /// </remarks>
    internal static bool IdenticalDynamicStructs(Type source, Type asserted) =>
        s_identicalDynamicStructs.GetOrAdd((source, asserted), static pair =>
        {
            GoFieldInfo[] fields = GoFields(pair.Item1);
            GoFieldInfo[] others = GoFields(pair.Item2);

            if (fields.Length != others.Length)
                return false;

            for (int i = 0; i < fields.Length; i++)
            {
                GoFieldInfo field = fields[i];
                GoFieldInfo other = others[i];

                if (field.Name != other.Name || field.Tag != other.Tag || field.Embedded != other.Embedded)
                    return false;

                if (field.Type != other.Type && !(holdsDynamicStruct(field.Type) && holdsDynamicStruct(other.Type)))
                    return false;

                if (other.ArrayDims is not null && prefixAgrees(field.ArrayDims, other.ArrayDims) == false ||
                    other.KeyDims is not null && prefixAgrees(field.KeyDims, other.KeyDims) == false)
                {
                    return false;
                }
            }

            return true;
        });

    private static bool holdsDynamicStruct(Type type)
    {
        if (type.IsValueType && type.IsDynamicType())
            return true;

        return type.IsGenericType && System.Array.Exists(type.GetGenericArguments(), holdsDynamicStruct);
    }
}
