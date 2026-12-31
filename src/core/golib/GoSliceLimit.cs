// GoSliceLimit.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace

using System;

namespace go;

/// <summary>
/// The ONE definition of the most elements this runtime can span. A slice over a CLR array is never longer than
/// <see cref="Array.MaxLength"/>, and neither is a string. A slice over native memory (a mapped file) can be: its length is
/// 64 bits wide, and an operation that needs a span over more elements than this at once is refused by name where it asks
/// for the span (<c>slice&lt;T&gt;.SpanOf</c>). A zero-size element never spans its storage and keeps Go's own length rules.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoSliceLimit
{
    /// <summary>Whether <paramref name="length"/> is longer than any managed span can hold.</summary>
    public static bool LongerThanAnySpan(long length) => length > Array.MaxLength;

    /// <summary>Whether <typeparamref name="T"/> occupies no storage in Go (see <c>GoZeroSizeFacts</c>).</summary>
    public static bool IsZeroSize<T>() => GoZeroSizeFacts<T>.IsZeroSize;

    /// <summary>
    /// Whether a window of <paramref name="length"/> elements of <typeparamref name="T"/> is refused: it
    /// is longer than any managed span and the element has storage to span.
    /// </summary>
    public static bool ExceedsManagedSpan<T>(long length) => LongerThanAnySpan(length) && !GoZeroSizeFacts<T>.IsZeroSize;
}
