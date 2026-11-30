// GoInitImportsAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

/// <summary>
/// Lists, in Go's initialization order, the packages of the program that a converted package outside the standard
/// library imports. It marks that package's generated <c>ᴛᴛinit</c>, which first calls <c>ᴛᴛinitImports</c>: go2cs-gen
/// writes it from this list, calling each package's own <c>ᴛᴛinit</c>, or forcing its module where the package was
/// converted without one.
/// </summary>
/// <param name="packages">The imported package classes, in Go's initialization order.</param>
[AttributeUsage(AttributeTargets.Method)]
[EditorBrowsable(EditorBrowsableState.Never)] public class GoInitImportsAttribute(params Type[] packages) : Attribute
{
    /// <summary>
    /// Gets the imported package classes, in Go's initialization order.
    /// </summary>
    public Type[] Packages => packages;
}
