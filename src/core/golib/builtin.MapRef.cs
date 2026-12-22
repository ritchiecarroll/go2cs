// builtin.MapRef.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// The map value <paramref name="map"/> as a variable, so an element of it can be updated where it stands:
    /// <c>builtin.MapRef(m[1])["a"]++</c> for Go's <c>m[1]["a"]++</c>.
    /// </summary>
    /// <remarks>
    /// A map is a C# struct over a shared backing store, and C# refuses to write through a struct that an indexer returned,
    /// as another map's does (CS1612). The reference is to the copy the caller holds, and the write reaches the backing
    /// every copy shares. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ref M MapRef<M>(in M map) where M : IMap => ref Unsafe.AsRef(in map);
}
