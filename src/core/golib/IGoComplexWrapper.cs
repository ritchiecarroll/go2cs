// IGoComplexWrapper.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The conversion a DEFINED Go complex type (<c>type Phase complex128</c>) takes through a type parameter, which
/// go2cs-gen implements on every <c>[GoType("num:complex…")]</c> wrapper it generates: an untyped constant that meets
/// <c>T</c>, such as the 1 of <c>v == 1</c>. It is <see cref="IGoNumericWrapper{TSelf}"/>'s complex counterpart, reached
/// the same way and with no reflection.
/// </summary>
/// <remarks>
/// The member takes its operand as an argument and ignores the receiver, and the wrapper implements it explicitly, for
/// the reasons <see cref="IGoNumericWrapper{TSelf}"/> gives.
/// </remarks>
/// <typeparam name="TSelf">The implementing wrapper.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoComplexWrapper<TSelf> : IGoBasicValue
{
    /// <summary>
    /// The wrapper over the constant given at both precisions: a complex128 kind takes <paramref name="value"/> and a
    /// complex64 kind <paramref name="complex64Value"/>, so neither is rounded twice.
    /// </summary>
    TSelf FromComplex(complex128 value, complex64 complex64Value);
}
