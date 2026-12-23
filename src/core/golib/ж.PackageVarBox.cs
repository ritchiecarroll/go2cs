// ж.PackageVarBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// Delegate that returns a <c>ref</c> to a package-level variable.
/// </summary>
/// <typeparam name="T">Type of the variable.</typeparam>
/// <returns>A <c>ref</c> to the variable itself.</returns>
[EditorBrowsable(EditorBrowsableState.Never)] public delegate ref T PackageVarRef<T>();

/// <summary>
/// A pointer to ANOTHER package's variable that its own package keeps in a plain static field: Go's
/// <c>&amp;http.DefaultServeMux</c>.
/// </summary>
/// <remarks>
/// <para>
/// A package gives a variable a box (<see cref="StaticBox{T}"/>) when it takes the variable's address itself, or when
/// the variable is exported and holds a value. An exported pointer or interface (<c>io.EOF</c>) keeps its plain field,
/// because its readers far outnumber the few programs that take its address. This pointer reads and writes that field
/// through the accessor its caller hands over, so nothing changes in the package that declares it.
/// </para>
/// <para>
/// One variable has ONE pointer for the life of the process, found by the variable's Go name
/// (<c>net/http.DefaultServeMux</c>): two <c>&amp;http.DefaultServeMux</c> are equal, as in Go, wherever they are written.
/// </para>
/// </remarks>
/// <typeparam name="T">Type of the variable.</typeparam>
internal sealed class PackageVarBox<T> : ж<T>, IPackageLevelStorage
{
    private static readonly ConcurrentDictionary<string, PackageVarBox<T>> s_pointers = new(StringComparer.Ordinal);

    private static readonly bool s_valueCanBeNull =
        !typeof(T).IsValueType || Nullable.GetUnderlyingType(typeof(T)) is not null;

    private readonly PackageVarRef<T> m_variable;

    private PackageVarBox(PackageVarRef<T> variable)
    {
        m_variable = variable;
    }

    // Go's pointer to a package variable is a constant and allocates nothing, so no allocation is charged.
    internal static PackageVarBox<T> Of(PackageVarRef<T> variable, string name) =>
        s_pointers.TryGetValue(name, out PackageVarBox<T>? pointer) ? pointer : s_pointers.GetOrAdd(name, new PackageVarBox<T>(variable));

    /// <inheritdoc/>
    // As a heap box's (StandardBox<T>.Value): a held nil refuses here, and ValueSlot is how a pointer is read or replaced.
    public override ref T Value
    {
        get
        {
            ref T value = ref m_variable();

            if (s_valueCanBeNull && value is null)
                throw RuntimeErrorPanic.NilPointerDereference();

            return ref value;
        }
    }

    /// <inheritdoc/>
    public override ref T ValueSlot => ref m_variable();

    /// <inheritdoc/>
    public override bool IsNull => s_valueCanBeNull && m_variable() is null;

    bool IPackageLevelStorage.IsPackageLevel => true;

    /// <inheritdoc/>
    public override nuint PointerOrderToken => AllocationBase(AllocationId);

    /// <inheritdoc/>
    // One variable, one pointer (Of). A pointer moved away and back may name it too (DerivedPlaces.cs).
    public override bool Equals(ж<T>? other) =>
        ReferenceEquals(this, other) || other is not null && TryNativeIdentityEquals(other, out bool place) && place;

    /// <inheritdoc/>
    public override int GetHashCode() => RuntimeHelpers.GetHashCode(this);

    /// <inheritdoc/>
    // The field is the runtime's, which may move it, so there is no address to hand out: the order token stands for it.
    public override PointerStorage StorageKind => PointerStorage.None;
}
