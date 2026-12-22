// GoForeignPromotionAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

/// <summary>
/// Records an unexported method of another package that <paramref name="type"/> has by promotion, or as its own, so
/// go2cs-gen can implement an interface with it.
/// </summary>
/// <param name="type">The type that has the method; a generic type is named by its open definition.</param>
/// <param name="method">The method's Go name.</param>
/// <param name="path">The embedded fields that lead from the type to the one that declares the method, joined by dots; empty for
/// the type's own method.</param>
/// <remarks>
/// <para>
/// Go qualifies an unexported name by its package, so a package outside grpc implements grpc's <c>CallOption</c>, whose
/// methods are unexported, by embedding a type of grpc's that has them:
/// <c>type retryOption struct { grpc.EmptyCallOption; max int }</c>. The converted method is <c>internal</c> to grpc's
/// assembly, where go2cs-gen, writing <c>retryOption</c>'s implementation in another one, neither sees it nor can name it.
/// </para>
/// <para>
/// The converter writes the record in the package's <c>package_info.cs</c>, and go2cs-gen implements the interface member
/// from it: it follows <paramref name="path"/> to the embedded value and calls the method through
/// <see cref="System.Runtime.CompilerServices.UnsafeAccessorAttribute"/>.
/// </para>
/// </remarks>
[AttributeUsage(AttributeTargets.Assembly, AllowMultiple = true)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoForeignPromotionAttribute(Type type, string method, string path) : Attribute
{
    /// <summary>
    /// Gets the type that has the method.
    /// </summary>
    public Type Type => type;

    /// <summary>
    /// Gets the method's Go name.
    /// </summary>
    public string Method => method;

    /// <summary>
    /// Gets the embedded fields that lead to the type that declares the method, joined by dots.
    /// </summary>
    public string Path => path;

    /// <summary>
    /// Gets or sets whether the method has a pointer receiver.
    /// </summary>
    public bool PointerReceiver { get; set; }
}
