// GoSliceAt.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

/// <summary>
/// reflect.SliceAt's construction, asked of a slice type known only at run time: the slice type hands its element
/// type to <paramref name="builder"/>'s generic method. Implemented by <see cref="slice{T}"/>, so it is compiled for
/// every slice type the program has, as <see cref="IGoReflectMake"/> is for reflect.MakeSlice.
/// </summary>
/// <remarks>
/// ⚠ NATIVE AOT: this is why the call goes through the slice type rather than a generic method made at run time
/// with MakeGenericMethod, which a Native AOT image cannot do (reflect.SliceAt exited 2 for every element type).
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoReflectSliceAt
{
    /// <summary>
    /// <paramref name="builder"/>'s <see cref="IGoSliceAtBuilder.SliceAt{T}"/>, with T this slice type's element type.
    /// </summary>
    object ReflectSliceAt(IGoSliceAtBuilder builder, nint length);
}

/// <summary>
/// What reflect.SliceAt builds once the element type is known: <c>unsafe.Slice((*T)(p), length)</c>. The reflect
/// package implements it, because unsafe.Slice is in the unsafe package, which golib does not reference.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoSliceAtBuilder
{
    /// <summary>The slice, boxed: a <c>slice&lt;T&gt;</c>.</summary>
    object SliceAt<T>(nint length);
}
