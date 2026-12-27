// IGoPromotedMethodSource.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Reflection;

namespace go.golib;

/// <summary>
/// The methods a converted GENERIC struct promotes from an embedded INTERFACE, closed over its own type arguments:
/// implemented by go2cs-gen on a generated part of the struct, for the reason <see cref="IGoMethodSource"/> is. Each such
/// method is an extension method in a static class of its own, one for each interface the struct promotes.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoPromotedMethodSource
{
    /// <summary>
    /// The method named <paramref name="name"/> (its metadata name) that the static class <paramref name="host"/> declares,
    /// closed over this struct's type arguments, or <c>null</c> when it is not one of the struct's promoted methods.
    /// </summary>
    MethodInfo? PromotedGoMethod(Type host, string name);
}
