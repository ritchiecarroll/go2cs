// NilContainerExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;

namespace go;

/// <summary>
/// The SLICE and MAP boundary accessors, the container siblings of <c>ж&lt;T&gt;.OrTypedNil</c>: a nil slice or map
/// whose element, key or value reaches an array crosses into an EMPTY interface carrying the array lengths its static
/// type names (P2-DIMS-FOLLOWON E2).
/// </summary>
/// <remarks>
/// <para>
/// Go's <c>[N]T</c> is one managed <c>array&lt;T&gt;</c> for every N, so a slice or map of arrays keeps the length only
/// where its backing or store records it (<c>GoReflect.WithElemDims</c>, <c>WithMapKeyDims</c>). A NIL one has
/// neither, and <c>reflect.TypeOf</c> of a nil <c>[][2]byte</c> read <c>[][?]uint8</c> where Go reads
/// <c>[][2]uint8</c>. Every such nil reaches an interface at a conversion the converter writes, and there its static
/// type still names the lengths: <c>fmt.Println(sn.OrTypedNil(2L))</c>.
/// </para>
/// <para>
/// A non-nil value boxes exactly as the bare conversion does; its backing or store already carries the record. A nil
/// one answers ONE interned box per (CLR type, lengths) (<c>GoReflect.NilContainerBoxOfDims</c>). The box is a boxed
/// default <c>slice&lt;T&gt;</c> or <c>map&lt;K, V&gt;</c>, so a type assertion, a type switch and <c>x == nil</c> are
/// unchanged. A nil that reaches an interface through a type parameter, or by any route with no conversion written in
/// the program, keeps the <c>[?]</c> floor (KnownIssues).
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class NilContainerExtensions
{
    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    /// <remarks>One length, the common case, interns per length without allocating a lengths array.</remarks>
    public static object OrTypedNil<T>(this slice<T> value, long dim0)
    {
        return value.IsNil ? NilSliceBoxes<T>.OfOne(dim0) : value;
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's two array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    /// <param name="dim1">The next array length.</param>
    /// <remarks>Two lengths take this overload, so a non-nil slice crosses without building a lengths array.</remarks>
    public static object OrTypedNil<T>(this slice<T> value, long dim0, long dim1)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(slice<T>), [(nint)dim0, (nint)dim1], null) : value;
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dims">The element's array lengths, outermost first.</param>
    public static object OrTypedNil<T>(this slice<T> value, params long[] dims)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(slice<T>), toNint(dims), null) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array length when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dim0">The value's outermost array length.</param>
    /// <remarks>One length takes this overload, so a non-nil map crosses without building a lengths array.</remarks>
    public static object OrTypedNil<K, V>(this map<K, V> value, long dim0) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(map<K, V>), [(nint)dim0], null) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dims">The value's array lengths, outermost first.</param>
    public static object OrTypedNil<K, V>(this map<K, V> value, params long[] dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(map<K, V>), toNint(dims), null) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its key's (and value's) array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="keyDims">The key's array lengths, outermost first.</param>
    /// <param name="dims">The value's array lengths, outermost first; none when the value holds no array.</param>
    public static object OrTypedNilKeyDims<K, V>(this map<K, V> value, long[] keyDims, params long[] dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(map<K, V>), toNint(dims), toNint(keyDims)) : value;
    }

    private static nint[]? toNint(long[]? dims)
    {
        if (dims is not { Length: > 0 })
            return null;

        nint[] result = new nint[dims.Length];

        for (int i = 0; i < dims.Length; i++)
            result[i] = (nint)dims[i];

        return result;
    }

    // The one-length intern for slice<T>, keyed on the length alone, so a nil crossing allocates nothing once its box
    // exists.
    private static class NilSliceBoxes<T>
    {
        private static readonly ConcurrentDictionary<long, object> s_boxes = new();

        public static object OfOne(long dim0)
        {
            return s_boxes.TryGetValue(dim0, out object? box) ? box :
                s_boxes.GetOrAdd(dim0, static d => GoReflect.NilContainerBoxOfDims(default(slice<T>), [(nint)d], null));
        }
    }
}
