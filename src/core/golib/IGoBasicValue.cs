// IGoBasicValue.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// A value of a defined string, bool or numeric type, as an interface holds it: never an adapter over another value, and of
/// a type that Go can always compare and hash. A map with an interface key asks no further questions of one.
/// </summary>
/// <remarks>
/// The wrapper interfaces that go2cs-gen gives those types (<see cref="IGoStringWrapper{TSelf}"/> and its siblings) carry
/// this one, so no generated type has a member for it.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoBasicValue
{
    /// <summary>
    /// The hash of this value, equal for two values that Go's <c>==</c> calls equal. A numeric type has its own; a string or
    /// bool type has none, and .NET's is by reflection (<see cref="DefinedEquality"/>).
    /// </summary>
    int KeyHash() => GetHashCode();
}
