// IGoPointerAdapterSource.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The pointer adapters of a converted GENERIC struct that its package registers open
/// (<see cref="AdapterRegistry.RegisterOpen"/>), closed over the struct's own type arguments: implemented by go2cs-gen on a
/// generated part of the struct. Native AOT compiles an instantiation of the struct with its members, and so the adapters
/// that this member names, where closing them by reflection finds no code for a type argument that is not a pointer.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoPointerAdapterSource
{
    /// <summary>
    /// What wraps a pointer to this struct (its box) in the adapter that implements <paramref name="interfaceType"/>, or
    /// <c>null</c> when the struct has no such adapter.
    /// </summary>
    Func<object, object>? PointerAdapter(Type interfaceType);
}
