// GoFuncValue.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The one delegate a Go function VALUE stands for, where the converter has to render the value as a lambda.
/// </summary>
/// <remarks>
/// <para>
/// A generic function instantiated at a pointer under a method-set constraint (<c>h := lib.One[*item]</c>) has no
/// method group C# can convert to the delegate: the written instantiation fails the nominal constraint, so the
/// converter renders the value as a lambda that makes the call its call sites make. A lambda is a method per SITE,
/// and a func value's identity is its method (<see cref="GoSyntheticPC"/>), so two sites would answer two PCs where Go
/// answers one: <c>reflect.ValueOf(f).Pointer()</c> equal across sites and across packages, distinct between
/// <c>lib.One[*item]</c> and <c>lib.One[*other]</c>.
/// </para>
/// <para>
/// So every site passes its lambda here with the instantiation's Go name, and the first lambda registered under that
/// name is the delegate every site returns: one method per instantiation in the process, whichever package took the
/// value first. The table is keyed by delegate type as well as by name, so two instantiations that spell alike (a
/// function-local type in two functions) cannot share a delegate of the wrong type. It is ONE table for every delegate
/// type, not a static per type argument, for the reason <see cref="GoBoxTables"/> gives: a per-type table is a new
/// instantiation of its whole method set for every delegate type a program reaches.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoFuncValue
{
    /// <summary>
    /// The delegate for the instantiation <paramref name="goName"/>: <paramref name="value"/> when it is the first
    /// one registered under that name, otherwise the one that was.
    /// </summary>
    public static TFunc Of<TFunc>(string goName, TFunc value) where TFunc : Delegate
    {
        return (TFunc)s_values.GetOrAdd((typeof(TFunc), goName), value);
    }

    // A ConcurrentDictionary rather than a lock: every site reads the table each time it evaluates the value, and
    // GetOrAdd reads without locking once the entry exists. Two threads registering one name at once may both run
    // the add, but only one value is stored and both callers get that one, which is the only property Of needs.
    private static readonly ConcurrentDictionary<(Type, string), Delegate> s_values = new();
}
