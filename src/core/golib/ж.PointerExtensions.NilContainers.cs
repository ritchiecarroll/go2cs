// ж.PointerExtensions.NilContainers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Concurrent;

namespace go;

// The SLICE and MAP boundary accessors, the container siblings of the pointer's OrTypedNil (P2-DIMS-FOLLOWON E2).
// They live in PointerExtensions because that is the typed-nil boundary's public home in namespace go, which every
// converted file already imports: golib's public surface admits no new non-Go type name there (PublicSurface.md), and a
// type in go.golib would need a using the converter does not write.
//
// Go's [N]T is one managed array<T> for every N, so a slice or map of arrays keeps the length only where its backing or
// store records it (GoReflect.WithElemDims, WithMapKeyDims). A NIL one has neither, and reflect.TypeOf of a nil
// [][2]byte read [][?]uint8 where Go reads [][2]uint8. Every such nil reaches an interface at a conversion the
// converter writes, and there its static type still names the lengths: fmt.Println(sn.OrTypedNil(2L)).
//
// A non-nil value boxes exactly as the bare conversion does; its backing or store already carries the record. A nil
// one answers ONE interned box per (CLR type, lengths) (GoReflect.NilContainerBoxOfDims). The box is a boxed default
// slice<T> or map<K, V>, so a type assertion, a type switch and x == nil are unchanged. A nil that reaches an interface
// through a type parameter, or by any route with no conversion written in the program, keeps the [?] floor
// (KnownIssues). The fixed-arity overloads answer from per-type caches, so a nil crossing allocates nothing once its
// box exists, as Go's convTslice answers a nil slice with no malloc. The variable-arity forms take their lengths as
// spans, so the converter's `sn.OrTypedNil(2L, 3L, 4L)` and `m.OrTypedNilKeyDims([2L], 3L)` build them on the stack:
// a NON-nil value costs its conversion alone, as in Go; a nil one copies them into its interned box's record
// only the first time.
public static partial class PointerExtensions
{
    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array length when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    public static object OrTypedNil<T>(this slice<T> value, long dim0)
    {
        return value.IsNil ? NilSliceBoxes<T>.OfOne(dim0) : value;
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's two array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    /// <param name="dim1">The next array length.</param>
    public static object OrTypedNil<T>(this slice<T> value, long dim0, long dim1)
    {
        return value.IsNil ? NilSliceBoxes<T>.OfTwo(dim0, dim1) : value;
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dims">The element's array lengths, outermost first.</param>
    public static object OrTypedNil<T>(this slice<T> value, params ReadOnlySpan<long> dims)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(slice<T>), dims, default) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array length when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dim0">The value's outermost array length.</param>
    public static object OrTypedNil<K, V>(this map<K, V> value, long dim0) where K : notnull
    {
        return value.IsNil ? NilMapBoxes<K, V>.OfOne(dim0) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dims">The value's array lengths, outermost first.</param>
    public static object OrTypedNil<K, V>(this map<K, V> value, params ReadOnlySpan<long> dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(map<K, V>), dims, default) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its key's (and value's) array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="keyDims">The key's array lengths, outermost first.</param>
    /// <param name="dims">The value's array lengths, outermost first; none when the value holds no array.</param>
    public static object OrTypedNilKeyDims<K, V>(this map<K, V> value, ReadOnlySpan<long> keyDims, params ReadOnlySpan<long> dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims(default(map<K, V>), dims, keyDims) : value;
    }

    // The fixed-arity interns for slice<T>, keyed on the lengths alone.
    private static class NilSliceBoxes<T>
    {
        private static readonly ConcurrentDictionary<long, object> s_one = new();
        private static readonly ConcurrentDictionary<(long, long), object> s_two = new();

        public static object OfOne(long dim0)
        {
            return s_one.TryGetValue(dim0, out object? box) ? box :
                s_one.GetOrAdd(dim0, static d => GoReflect.NilContainerBoxOfDims(default(slice<T>), [d], default));
        }

        public static object OfTwo(long dim0, long dim1)
        {
            return s_two.TryGetValue((dim0, dim1), out object? box) ? box :
                s_two.GetOrAdd((dim0, dim1), static d => GoReflect.NilContainerBoxOfDims(default(slice<T>), [d.Item1, d.Item2], default));
        }
    }

    // The one-length intern for map<K, V>'s value side.
    private static class NilMapBoxes<K, V> where K : notnull
    {
        private static readonly ConcurrentDictionary<long, object> s_one = new();

        public static object OfOne(long dim0)
        {
            return s_one.TryGetValue(dim0, out object? box) ? box :
                s_one.GetOrAdd(dim0, static d => GoReflect.NilContainerBoxOfDims(default(map<K, V>), [d], default));
        }
    }
}
