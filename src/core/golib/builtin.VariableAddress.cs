// builtin.VariableAddress.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using go.golib;

namespace go.golib
{
    /// <summary>Names a variable of another package: <c>static () =&gt; ref lib.Err</c>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public delegate ref T VariableRef<T>();
}

namespace go
{
    public static partial class builtin
    {
        /// <summary>
        /// Go's <c>&amp;lib.Err</c>: the address of another package's variable that its package declares as a plain static field,
        /// one whose type is a pointer or an interface. The pointer reads and writes that field. (A variable of any other type
        /// has a <see cref="StaticBox{T}"/> of its own, <c>lib.ᏑN</c>.)
        /// </summary>
        /// <remarks>
        /// One variable has one address, so every site that names it gets the same pointer: a site the one it got before, and a
        /// new site the one whose reference is to the same storage. The name is one no box of a Go variable can have, `var` being a
        /// keyword there; an overload of <c>Ꮡ</c> made <c>Ꮡ&lt;T&gt;(default!)</c> ambiguous.
        /// </remarks>
        public static ж<T> Ꮡvar<T>(VariableRef<T> variable) => VariableAddresses<T>.Of(variable);

        private static class VariableAddresses<T>
        {
            private static readonly ConcurrentDictionary<VariableRef<T>, ж<T>> s_bySite = new();
            private static readonly List<(VariableRef<T> Variable, ж<T> Box)> s_known = [];

            internal static ж<T> Of(VariableRef<T> variable)
            {
                if (s_bySite.TryGetValue(variable, out ж<T>? box))
                    return box;

                // Read ahead of the lock: the first reference to a variable can run its package's initializer, which can ask for
                // an address of its own, on another thread too. The known ones have run theirs.
                ref T storage = ref variable();

                lock (s_known)
                {
                    foreach ((VariableRef<T> known, ж<T> knownBox) in s_known)
                    {
                        if (Unsafe.AreSame(ref known(), ref storage))
                            return s_bySite.GetOrAdd(variable, knownBox);
                    }

                    // A field reference whose source is package-level storage, so it counts as such (AddCleanup, synctest).
                    box = new FieldRefBox<T>(new StaticBox<nint>(0), _ => ref variable());
                    s_known.Add((variable, box));

                    return s_bySite.GetOrAdd(variable, box);
                }
            }
        }
    }
}
