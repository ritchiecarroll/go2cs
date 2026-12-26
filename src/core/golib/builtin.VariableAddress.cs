// builtin.VariableAddress.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;

namespace go;

/// <summary>Names a variable of another package: <c>static () =&gt; ref lib.Err</c>.</summary>
public delegate ref T VariableRef<T>();

public static partial class builtin
{
    /// <summary>
    /// Go's <c>&amp;lib.Err</c>: the address of another package's variable whose type is a pointer or an interface, which its
    /// package declares as a plain static field. The pointer reads and writes that field.
    /// </summary>
    /// <remarks>
    /// One variable has one address, so every site that names it gets the same box: a site the box it got before, and a new
    /// site the one whose reference is to the same storage.
    /// </remarks>
    public static ж<T> Ꮡ<T>(VariableRef<T> variable) => VariableAddresses<T>.Of(variable);

    private static class VariableAddresses<T>
    {
        private static readonly ConcurrentDictionary<VariableRef<T>, ж<T>> s_bySite = new();
        private static readonly List<(VariableRef<T> Variable, ж<T> Box)> s_known = [];

        internal static ж<T> Of(VariableRef<T> variable)
        {
            if (s_bySite.TryGetValue(variable, out ж<T>? box))
                return box;

            lock (s_known)
            {
                foreach ((VariableRef<T> known, ж<T> knownBox) in s_known)
                {
                    if (Unsafe.AreSame(ref known(), ref variable()))
                        return s_bySite.GetOrAdd(variable, knownBox);
                }

                box = new FieldRefBox<T>(new StaticBox<nint>(0), _ => ref variable());
                s_known.Add((variable, box));

                return s_bySite.GetOrAdd(variable, box);
            }
        }
    }
}
