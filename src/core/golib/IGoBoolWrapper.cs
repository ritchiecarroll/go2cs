// IGoBoolWrapper.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The conversions a NAMED Go bool type takes through a type parameter, which go2cs-gen implements on every wrapper it
/// generates for a defined bool type: <c>T(b)</c>, a bool constant or comparison used as <c>T</c>, and a <c>T</c> read as a
/// condition, where <c>T</c> is a <c>~bool</c> type parameter instantiated with <c>type Flag bool</c>.
/// </summary>
/// <remarks>
/// <see cref="builtin.BoolToType{T}(bool)"/> and <see cref="builtin.TypeToBool{T}(T)"/> answer for <c>bool</c> itself, and
/// reach a defined type through this interface with no reflection. Like <see cref="IGoStringWrapper{TSelf}"/>, the
/// members ignore the receiver, and the wrapper implements them explicitly, so no Go method name is taken.
/// </remarks>
/// <typeparam name="TSelf">The implementing wrapper.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoBoolWrapper<TSelf> : IGoBasicValue
{
    int IGoBasicValue.KeyHash() => HashCode.Of((TSelf)this);

    /// <summary>Go's <c>T(b)</c> of a bool <paramref name="value"/>.</summary>
    TSelf FromBool(bool value);

    /// <summary>Go's <c>bool(t)</c> of <paramref name="value"/>.</summary>
    bool ToBool(TSelf value);
}
