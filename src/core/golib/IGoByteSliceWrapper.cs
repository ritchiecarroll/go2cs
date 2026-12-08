// IGoByteSliceWrapper.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The conversion a NAMED Go <c>[]byte</c> type takes through a type parameter, which go2cs-gen implements on every
/// wrapper it generates for a defined byte slice: <c>T(s)</c> and <c>T(b)</c>, where <c>T</c> is a type parameter of the
/// string-or-bytes union (<c>T ~string | ~[]byte</c>) instantiated with <c>type Raw []byte</c>.
/// </summary>
/// <remarks>
/// <para>
/// <see cref="builtin.ByteSeqToType{T}(slice{byte})"/> answers <c>@string</c> and <c>slice&lt;byte&gt;</c> directly; a
/// defined byte slice is a struct wrapper over one, and golib reaches its constructor through this interface, with no
/// reflection, so a trimmed or Native AOT program keeps the conversion. It is <see cref="IGoStringWrapper{TSelf}"/>'s
/// byte-slice counterpart. The wrapper's static <c>ISliceWrap</c> factory builds the same value, but a type parameter
/// that is only <c>new()</c>-constrained cannot reach a static member.
/// </para>
/// <para>
/// The member takes its operand as an argument and ignores the receiver: golib calls it on one boxed
/// <c>default(TSelf)</c> per type. The result shares <paramref name="value"/>'s backing array, as Go's identity
/// conversion of a <c>[]byte</c> does; the caller copies a string's bytes first. Go has no such member, so the wrapper
/// implements the interface explicitly and no Go method name is taken.
/// </para>
/// </remarks>
/// <typeparam name="TSelf">The implementing wrapper.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoByteSliceWrapper<TSelf>
{
    /// <summary>Go's <c>T(b)</c> of a byte slice <paramref name="value"/>, sharing its backing array.</summary>
    TSelf FromBytes(slice<byte> value);
}
