// IUnsizedArray.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go;

/// <summary>
/// Tells reflection whether an array value was ever given a length.
/// </summary>
/// <remarks>
/// C# spells every Go <c>[N]T</c> as the one <c>array&lt;T&gt;</c>, so the length lives in the value. Every array the
/// conversion builds has a backing, an empty <c>[0]T</c> included; only a <c>default</c> one has none, and its length
/// of 0 was never recorded by anyone.
/// </remarks>
internal interface IUnsizedArray
{
    /// <summary>
    /// Gets whether this value is a <c>default</c> array, which no constructor sized.
    /// </summary>
    bool IsUnsized { get; }
}
