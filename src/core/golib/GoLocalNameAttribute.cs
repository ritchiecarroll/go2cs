// GoLocalNameAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

/// <summary>
/// Carries the ORIGINAL Go source name of a function-local type the converter lifted to package
/// scope under a function-prefixed C# name (<c>type Person struct</c> inside
/// <c>TestNoFixedSize</c> lifts to <c>TestNoFixedSize_Person</c>). The reflection bridge's
/// Go type naming (<c>GoReflect.GoTypeName</c> → <c>reflect.Type.String()</c>, <c>%T</c>)
/// prefers this name, so a lifted local type prints Go's <c>binary.Person</c>, never the lifted
/// C# identifier. Deliberately a SEPARATE attribute — the <c>[GoType]</c> definition slot is
/// parsed by exact match in the TypeGenerator and must not carry extra tokens (I2.R R-8).
/// </summary>
[AttributeUsage(AttributeTargets.Struct | AttributeTargets.Class | AttributeTargets.Interface | AttributeTargets.Delegate)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoLocalNameAttribute(string name) : Attribute
{
    /// <summary>The original Go source-local type name.</summary>
    public string Name { get; } = name;

    /// <summary>
    /// How many of the C# type's leading type parameters are the enclosing generic function's, for a type that has
    /// parameters of its own. Go writes those arguments before a semicolon: <c>type box[K any] struct{}</c> in
    /// <c>func f[T any]()</c> is <c>f_box&lt;T, K&gt;</c> here and <c>main.box[string;int]</c> in Go.
    /// </summary>
    public int Enclosing { get; init; }

    /// <summary>
    /// The number Go writes after the type's name where it is a type argument, <c>main.G[main.loc·1]</c>, or 0 where the
    /// converted package never uses the type as one.
    /// </summary>
    public int Number { get; init; }

    /// <summary>
    /// On the descriptor carrier of a defined type over an interface (<c>type Any interface{}</c>, <c>type Rd io.Reader</c>):
    /// the C# type the converter writes for a variable of that Go type, <c>object</c> or the named interface. No value is ever
    /// of the carrier, so reflection stores a value of this type for it (<see cref="GoReflect.StorageType"/>).
    /// </summary>
    public Type? Underlying { get; set; }
}
