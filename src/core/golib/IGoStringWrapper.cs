// IGoStringWrapper.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The conversion a NAMED Go string type takes through a type parameter, which go2cs-gen implements on every wrapper it
/// generates for a defined string type: <c>T(s)</c>, and an untyped string constant used as <c>T</c>, where <c>T</c> is a
/// <c>~string</c> type parameter instantiated with <c>type Mode string</c>.
/// </summary>
/// <remarks>
/// <para>
/// <see cref="builtin.StringToType{T}(@string)"/> answers <c>@string</c> itself directly; a defined string type is a
/// struct wrapper over one, and golib reaches its constructor through this interface, with no reflection, so a trimmed
/// or Native AOT program keeps the conversion. It is <see cref="IGoNumericWrapper{TSelf}"/>'s string counterpart.
/// </para>
/// <para>
/// The member takes its operand as an argument and ignores the receiver: golib calls it on one boxed
/// <c>default(TSelf)</c> per type, because a type parameter that is only <c>new()</c>-constrained cannot reach a static
/// member. Go has no such member, so the wrapper implements the interface explicitly and no Go method name is taken.
/// </para>
/// </remarks>
/// <typeparam name="TSelf">The implementing wrapper.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoStringWrapper<TSelf> : IGoBasicValue
{
    int IGoBasicValue.KeyHash() => HashCode.Of((TSelf)this);

    /// <summary>Go's <c>T(s)</c> of a string <paramref name="value"/>, as <see cref="builtin.StringToType{T}(@string)"/> converts it.</summary>
    TSelf FromString(@string value);
}
