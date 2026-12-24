// IgnoresAccessChecksToAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace System.Runtime.CompilerServices;

/// <summary>
/// On an assembly, lets it use the types and members of the named one that are not public. The .NET runtime recognizes the
/// attribute by this full name, wherever it is declared; <c>DispatchProxy</c> declares one of its own in the same way.
/// </summary>
/// <remarks>
/// <see cref="go.GoStructSynthesis"/> puts it on the assembly of the types <c>reflect.StructOf</c> and <c>reflect.FuncOf</c> make.
/// </remarks>
[AttributeUsage(AttributeTargets.Assembly, AllowMultiple = true)]
internal sealed class IgnoresAccessChecksToAttribute(string assemblyName) : Attribute
{
    public string AssemblyName { get; } = assemblyName;
}
