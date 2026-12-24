// GoSigDimsAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go;

/// <summary>
/// Carries the signature dims (<see cref="golib.GoSigDims"/>) of a func-typed PARAMETER whose own signature holds a fixed-size
/// array: <c>[GoSigDims("func([5])")] Func&lt;array&lt;byte&gt;, bool&gt; yield</c>. The attribute is the carrier where
/// no go2cs-gen record can key the method (a lambda or a local function); a declaration carries the same text as a
/// comment before the type, recorded as <see cref="GoParamSigDimsAttribute"/>. On a RETURN value it carries the
/// function's own array results as <c>func()(</c> slots <c>)</c>: <c>[return: GoSigDims("func()([3])")] array&lt;nint&gt; () =&gt; …</c>
/// (ReturnValue target, COORD ruling 2026-12-06T21:45Z); only the out half of that text is read.
/// </summary>
[AttributeUsage(AttributeTargets.Parameter | AttributeTargets.ReturnValue | AttributeTargets.Field, AllowMultiple = false, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoSigDimsAttribute(string signature) : Attribute
{
    /// <summary>The signature dims text.</summary>
    public string Signature { get; } = signature;
}

/// <summary>
/// The go2cs-gen record of a declaration's <c>/*func(…)*/</c> comment: the signature dims of one func-typed PARAMETER
/// of one method of the decorated type, keyed as <see cref="GoParamDimsAttribute"/> keys its method. At position -1 it
/// is the method's own RESULTS, read from the dims comments before its result types, as <c>func()(</c> slots
/// <c>)</c> (<c>/*[4]*/ array&lt;int32&gt; retArr()</c> records <c>func()([4])</c>; COORD ruling 2026-12-06T21:45Z).
/// </summary>
[AttributeUsage(AttributeTargets.Class | AttributeTargets.Struct | AttributeTargets.Interface, AllowMultiple = true, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoParamSigDimsAttribute(string method, Type?[] parameterTypes, int position, string signature) : Attribute
{
    /// <summary>The C# method name.</summary>
    public string Method { get; } = method;

    /// <summary>The C# parameter types, keyed as <see cref="GoParamDimsAttribute.ParameterTypes"/>.</summary>
    public Type?[] ParameterTypes { get; } = parameterTypes;

    /// <summary>The C# parameter position the signature belongs to, or -1 for the method's own results.</summary>
    public int Position { get; } = position;

    /// <summary>The signature dims text.</summary>
    public string Signature { get; } = signature;

    /// <summary>The type a <c>ж&lt;&gt;</c> receiver holds, as <see cref="GoParamDimsAttribute.Receiver"/>.</summary>
    public Type? Receiver { get; init; }
}
