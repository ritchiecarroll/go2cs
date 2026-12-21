// GoTypeArgsAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go;

/// <summary>
/// Carries the Go type parameter list of a generic type whose C# type parameters differ from it. The
/// pointer-method idiom (<c>type Box[T any, PT interface{ *T; M() }]</c>) erases <c>PT</c>: the C# type
/// either drops it (<c>Tagged&lt;T&gt;</c>) or puts a shape witness in its place
/// (<c>Box&lt;T, PTΔSetter&gt;</c>), so the type's own arguments do not spell Go's instantiation. Each
/// entry names one Go type argument in order: a C# type parameter of the type by name (<c>"T"</c>), or
/// a pointer to one (<c>"*T"</c>). Golib reads the stamp when it prints an instantiated type's name, so
/// <c>Box&lt;Label, LabelжSetterΔshape&gt;</c> prints as Go's <c>Box[main.Label,*main.Label]</c>.
/// </summary>
[AttributeUsage(AttributeTargets.Struct | AttributeTargets.Class | AttributeTargets.Interface | AttributeTargets.Delegate, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoTypeArgsAttribute(params string[] args) : Attribute
{
    /// <summary>The Go type arguments, in order: a C# type parameter's name, or <c>*</c> before one.</summary>
    public string[] Args { get; } = args;
}
