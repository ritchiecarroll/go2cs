// IGoInlineArray.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The reflection face of a Go array held inline (a <c>go.arrays</c> member, docs/phase4/DESIGN-array-value-storage.md, 7.7):
/// its length and a READ of an element, so <c>reflect</c> (and <c>fmt</c> through it) can walk a boxed one as Go walks an
/// array value.
/// </summary>
/// <remarks>
/// It is deliberately not <see cref="IArray"/>: that interface is <c>IEnumerable</c>, which would let a C# <c>foreach</c>
/// over a member compile, and a member exposes no enumeration (I0's rule that an unanalysed face is a compile error). A
/// member implements it explicitly, so nothing but a boxed member reaches it.
/// <para>
/// The two array faces were added after a release carried this interface, so each has a default: null, the answer a member
/// without such a form gives. A member compiled against that release then reflects as it did there, and still loads.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public interface IGoInlineArray
{
    /// <summary>The Go array's length.</summary>
    nint Length { get; }

    /// <summary>A copy of the element at <paramref name="index"/>, boxed.</summary>
    object? this[nint index] { get; }

    /// <summary>
    /// The copy of the array in the one form interface space and reflection hold a Go <c>[N]T</c> in, golib's
    /// <see cref="array{T}"/>, boxed; or null for an array of inline arrays, which has no such form of its own here.
    /// </summary>
    object? ToGoArray() => null;

    /// <summary>
    /// The Go pointer to the array <paramref name="box"/> names, <c>*[N]T</c> as a <c>ж&lt;array&lt;T&gt;&gt;</c> over the
    /// member's own storage; or null where <see cref="ToGoArray"/> is null.
    /// </summary>
    /// <param name="box">A <c>ж&lt;TArray&gt;</c> of the member's own type.</param>
    object? GoArrayPointer(object box) => null;
}
