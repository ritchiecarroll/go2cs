// ReflectSliceAt.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.golib;

namespace go;

// reflect.SliceAt's construction (golib's IGoSliceAtBuilder, implemented in src/core/reflect/value_impl.cs). Kept in
// this file, as a part of the partial type it extends, so slice.cs keeps its line numbers.

public readonly partial struct slice<T> : IGoReflectSliceAt
{
    // Reached through a zero value of the slice type, so it reads nothing of this value.
    object IGoReflectSliceAt.ReflectSliceAt(IGoSliceAtBuilder builder, nint length) => builder.SliceAt<T>(length);
}
