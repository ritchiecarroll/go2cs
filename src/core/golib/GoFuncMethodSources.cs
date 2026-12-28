// GoFuncMethodSources.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The method sources (<see cref="IGoMethodSource"/>) of generic func types, by closed delegate type. A struct implements its
/// own and golib reads it through the zero value; a delegate cannot, so go2cs-gen writes the source of
/// <c>type Fn[V any] func(V)</c> as a class beside the delegate, and the escape registry of a package that converts an
/// <c>Fn[int]</c> to an interface registers it here.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoFuncMethodSources
{
    private static readonly ConcurrentDictionary<Type, IGoMethodSource> s_sources = new();

    /// <summary>Called by go2cs-gen's generated code only: registers the source of the closed func type <typeparamref name="TFunc"/>.</summary>
    public static void Register<TFunc>(IGoMethodSource source) where TFunc : Delegate => s_sources.TryAdd(typeof(TFunc), source);

    // The source of a closed func type, or null when no package registered one. A miss first runs the escape registries that
    // loaded assemblies deferred, which hold the registrations.
    internal static IGoMethodSource? Find(Type func) =>
        s_sources.TryGetValue(func, out IGoMethodSource? source) ||
        GoDeferredRegistrations.EscapeRegistry.RunFor(func) && s_sources.TryGetValue(func, out source)
            ? source
            : null;
}
