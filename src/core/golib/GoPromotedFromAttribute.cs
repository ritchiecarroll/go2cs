// GoPromotedFromAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

/// <summary>
/// Names the Go interface an unexported method was promoted from, on a converter-emitted forwarder whose
/// class is not that interface's package.
/// </summary>
/// <remarks>
/// <para>
/// An unexported Go method belongs to the package that declares it, and the run-time method-set probe reads
/// a candidate's package from the class it is declared in. A forwarder the converter writes into a struct's
/// method holder sits in the STRUCT's package, which is the wrong answer for a method the struct only reaches
/// through an embedded interface of another package (<c>partial{ ownOther; wrap }</c> with
/// <c>wrap{ ifacelib.Hidden }</c> has ifacelib's <c>tag()</c>, not its own). This attribute carries the
/// interface, so the probe reads the package class that nests it.
/// </para>
/// </remarks>
/// <param name="interface">The Go interface type that declares the promoted method.</param>
[AttributeUsage(AttributeTargets.Method)]
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoPromotedFromAttribute(Type @interface) : Attribute
{
    /// <summary>
    /// The Go interface type that declares the promoted method.
    /// </summary>
    public Type Interface { get; } = @interface;
}
