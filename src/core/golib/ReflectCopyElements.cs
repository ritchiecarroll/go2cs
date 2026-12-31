// ReflectCopyElements.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go.golib;

namespace go;

// reflect.Copy's element move (src/core/reflect/value_impl.cs), which reflect.AppendSlice ends in too. Kept in this file,
// as parts of the partial types they extend, so the long files those types live in keep their line numbers.

public partial interface IGoReflectSequence
{
    /// <summary>
    /// Go's <c>copy</c> of the first <paramref name="count"/> elements of <paramref name="source"/>, a sequence of the
    /// same element type, into this one's storage. The two may overlap.
    /// </summary>
    /// <remarks>
    /// It has a body because a member added to a published interface must (CP0006, the binary-compatibility guard). Every
    /// sequence is an <see cref="IArray{T}"/>, whose own body below is the one that runs.
    /// </remarks>
    void ReflectCopyFrom(object source, nint count) =>
        throw new PanicException($"go2cs: {GetType()} has no element copy");
}

public partial interface IArray<T>
{
    // The move builtin.copy makes: an element that owns array storage is copied into the slot's own. A slice of C memory
    // whose elements hold a pointer word has no span, so its elements are read out first, as builtin.copy reads them.
    void IGoReflectSequence.ReflectCopyFrom(object source, nint count)
    {
        // Zero-size elements occupy no storage, and there can be more of them than a span holds.
        if (count <= 0 || GoZeroSizeFacts<T>.IsZeroSize)
            return;

        if (source is slice<T> { IsNativeStructWindow: true } window)
            GoElementCopy.CopyInto<T>(window.NativeStructValues().AsSpan(0, (int)count), builtin.SpanOf(this, count));
        else
            builtin.CopyElements((IArray<T>)source, this, count);
    }
}

public static partial class GoReflect
{
    /// <summary>
    /// Copies the first <paramref name="count"/> elements of one sequence value into another's storage by value, as
    /// Go's <c>copy</c> does (<c>reflect.Copy</c>). The two may overlap.
    /// </summary>
    public static void CopyElements(object destination, object source, Type elemType, nint count)
    {
        sequenceOf(source, elemType, nameof(CopyElements));
        sequenceOf(destination, elemType, nameof(CopyElements)).ReflectCopyFrom(source, count);
    }
}
