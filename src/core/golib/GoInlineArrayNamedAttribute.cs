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
/// as an <c>addr</c>. An array of arrays has it with no defined type in it too, <c>[GoInlineArrayNamed&lt;array&lt;array&lt;int&gt;&gt;&gt;]</c>:
/// it puts the type in a Native AOT program, which nothing else there may use.
/// </summary>
[AttributeUsage(AttributeTargets.Field), EditorBrowsable(EditorBrowsableState.Never)]
public abstract class GoInlineArrayNamedAttribute : Attribute
{
    private protected GoInlineArrayNamedAttribute() {}

    /// <summary>The field's Go type.</summary>
    internal abstract Type GoType { get; }

    /// <summary>
    /// Names the operations of the field's Go type (<see cref="GoTypeOps{T}"/>): a program gets that type from reflection alone,
    /// <c>reflect.New(v.Field(0).Type())</c>, where the escape registry of its package has nothing for it.
    /// </summary>
    internal abstract void RegisterOps();

    /// <summary>The shape of the field's Go type.</summary>
    internal abstract GoArrayShape Shape { get; }

    /// <summary>Go's <c>&amp;x.f</c>, a pointer to the field's Go type, from <paramref name="fieldBox"/>, the pointer to the member.</summary>
    internal abstract object PointerTo(GoInlineArrayDoor door, object fieldBox);
}

/// <inheritdoc cref="GoInlineArrayNamedAttribute"/>
/// <typeparam name="T">The field's Go type.</typeparam>
[AttributeUsage(AttributeTargets.Field), EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoInlineArrayNamedAttribute<T> : GoInlineArrayNamedAttribute where T : struct
{
    internal override Type GoType => typeof(T);

    internal override void RegisterOps() => GoTypeOps.Register(GoTypeOps<T>.Instance);

    internal override GoArrayShape Shape => GoArrayShape<T>.Of!;

    // An array of arrays is made of its rows, each of the type that it has in Go: no array of unnamed ones is between, which a Native AOT
    // program may have no code for.
    internal override object PointerTo(GoInlineArrayDoor door, object fieldBox) => GoArrayShape<T>.Of! is { ElementShape: null } shape
        ? shape.NamedPointer(door.PointerTo(fieldBox))
        : door.PointerAs(typeof(T), Shape, fieldBox);
}
