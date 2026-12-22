// SliceHeaderViewRegistrations.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The header types the number conversion may read a slice through, registered by the compilation that spells each
/// (golib's SliceHeaderViews, ж.SliceHeaderBox.cs).
/// </summary>
/// <remarks>
/// go2cs-gen registers, from a package's module initializer deferred to the first miss
/// (<see cref="GoDeferredRegistrations.SliceHeaderViews"/>), every struct the package reads fields of through a pointer
/// (its <c>GoFieldAccess</c> records) that is shaped as a Go slice header: a pointer word, an <c>unsafe.Pointer</c> or a
/// <c>uintptr</c>, then two <c>int</c> fields, as reflect2's <c>sliceHeader</c> and reflect's <c>SliceHeader</c> are.
/// A pointer to such a struct converted from a pointer to a slice field, an interface's data word or a carried slice
/// pointer then reads the slice's words, as the direct conversion of a slice variable's address does. The header view
/// is compiled only for the types registered here: naming it from the generic number conversion compiled it, under
/// Native AOT, for every pointee type a program converts to.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class SliceHeaderViewRegistrations
{
    /// <summary>
    /// Registers <typeparamref name="H"/> as a header a slice, or an interface variable, can be read through. Idempotent; a
    /// type that is neither header's shape is not registered.
    /// </summary>
    public static void Register<H>() where H : struct => SliceHeaderViews.Register<H>();
}
