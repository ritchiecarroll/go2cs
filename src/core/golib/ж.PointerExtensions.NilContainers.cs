// ж.PointerExtensions.NilContainers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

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
// (KnownIssues). Every form passes its lengths as a span built on the stack, so the converter's
// `sn.OrTypedNil(2L, 3L, 4L)` and `m.OrTypedNilKeyDims([2L], 3L)` allocate nothing for them: a NON-nil value costs its
// conversion alone, as in Go, and a nil one finds its box in its type's intern list, allocating only the first time
// its (type, lengths) pair is seen, as Go's convTslice answers a nil slice with no malloc.
public static partial class PointerExtensions
{
    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array length when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    public static object OrTypedNil<T>(this slice<T> value, long dim0)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<slice<T>>([dim0], default) : boxLiveSlice(value, [dim0]);
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's two array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dim0">The element's outermost array length.</param>
    /// <param name="dim1">The next array length.</param>
    public static object OrTypedNil<T>(this slice<T> value, long dim0, long dim1)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<slice<T>>([dim0, dim1], default) : boxLiveSlice(value, [dim0, dim1]);
    }

    /// <summary>Boxes a slice for an EMPTY-interface slot, carrying its element's array lengths when it is nil.</summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="dims">The element's array lengths, outermost first.</param>
    public static object OrTypedNil<T>(this slice<T> value, params ReadOnlySpan<long> dims)
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<slice<T>>(dims, default) : boxLiveSlice(value, dims);
    }

    // A live slice of arrays already has its record or shows an element. One whose array lies under a second container
    // ([][][2]int) has neither, so its lengths are recorded here, where its static type names them.
    private static object boxLiveSlice<T>(slice<T> value, ReadOnlySpan<long> dims)
    {
        return PointeeHidesArrayDims<T>.Value ? GoReflect.RecordNestedElemDims(value, dims) : value;
    }

    /// <summary>
    /// Boxes a slice for an EMPTY-interface slot, carrying the array lengths of the key of the first map its element
    /// chain reaches (<c>[]map[[2]int]bool</c>) when it is nil. A slice has no key of its own, so its key slot holds that
    /// map's, as a creation records it (<see cref="GoReflect.WithElemKeyDims"/>).
    /// </summary>
    /// <param name="value">The slice, which may be nil.</param>
    /// <param name="keyDims">The map key's array lengths, outermost first.</param>
    /// <param name="dims">The element chain's array lengths, outermost first; none when it holds no array.</param>
    public static object OrTypedNilKeyDims<T>(this slice<T> value, ReadOnlySpan<long> keyDims, params ReadOnlySpan<long> dims)
    {
        if (value.IsNil)
            return GoReflect.NilContainerBoxOfDims<slice<T>>(dims, keyDims);

        value = GoReflect.RecordNestedKeyDims(value, keyDims);

        return dims.IsEmpty ? value : boxLiveSlice(value, dims);
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array length when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dim0">The value's outermost array length.</param>
    public static object OrTypedNil<K, V>(this map<K, V> value, long dim0) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<map<K, V>>([dim0], default) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its value's array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="dims">The value's array lengths, outermost first.</param>
    public static object OrTypedNil<K, V>(this map<K, V> value, params ReadOnlySpan<long> dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<map<K, V>>(dims, default) : value;
    }

    /// <summary>Boxes a map for an EMPTY-interface slot, carrying its key's (and value's) array lengths when it is nil.</summary>
    /// <param name="value">The map, which may be nil.</param>
    /// <param name="keyDims">The key's array lengths, outermost first.</param>
    /// <param name="dims">The value's array lengths, outermost first; none when the value holds no array.</param>
    public static object OrTypedNilKeyDims<K, V>(this map<K, V> value, ReadOnlySpan<long> keyDims, params ReadOnlySpan<long> dims) where K : notnull
    {
        return value.IsNil ? GoReflect.NilContainerBoxOfDims<map<K, V>>(dims, keyDims) : value;
    }
}
