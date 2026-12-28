// GoInlineArrayNamedAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The Go type of an array field held inline that is of a defined type, or an array of such arrays: <c>Src addr</c>, with
/// <c>type addr [4]byte</c>, is a field of type <c>array4&lt;byte&gt;</c>, a member that knows no name. The converter writes
/// <c>[GoInlineArrayNamed&lt;addr&gt;]</c> on the field, and reflection (and <c>fmt</c> through it) reads and addresses the field
/// as an <c>addr</c>.
/// </summary>
[AttributeUsage(AttributeTargets.Field), EditorBrowsable(EditorBrowsableState.Never)]
public abstract class GoInlineArrayNamedAttribute : Attribute
{
    private protected GoInlineArrayNamedAttribute() {}

    /// <summary>The field's Go type.</summary>
    internal abstract Type GoType { get; }

    /// <summary>The Go value over <paramref name="copy"/>, a boxed copy of the field's elements.</summary>
    internal abstract object ValueOf(object copy);

    /// <summary>The pointer to the Go type from <paramref name="pointer"/>, the pointer to the field's array.</summary>
    internal abstract object PointerTo(object pointer);
}

/// <inheritdoc cref="GoInlineArrayNamedAttribute"/>
/// <typeparam name="T">The field's Go type.</typeparam>
[AttributeUsage(AttributeTargets.Field), EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoInlineArrayNamedAttribute<T> : GoInlineArrayNamedAttribute where T : struct
{
    internal override Type GoType => typeof(T);

    internal override object ValueOf(object copy) => GoArrayShape<T>.Of!.Named(copy);

    internal override object PointerTo(object pointer) => GoArrayShape<T>.Of!.NamedPointer(pointer);
}
