// ж.NilFuncBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System.ComponentModel;
using go.golib;

namespace go;

/// <summary>
/// A nil pointer to a func type that carries the array lengths and channel directions of its signature, as
/// <see cref="IGoChanPointer"/> carries a channel's direction.
/// </summary>
internal interface IGoFuncPointer
{
    /// <summary>The func type's signature.</summary>
    GoSigDims Signature { get; }
}

/// <summary>A nil <see cref="StandardBox{T}"/> with the signature of the func type it points at.</summary>
/// <typeparam name="T">Pointee type: the delegate of an unnamed func type.</typeparam>
internal sealed class NilFuncBox<T>(GoSigDims signature) : StandardBox<T>(nil), IGoFuncPointer
{
    /// <inheritdoc />
    public GoSigDims Signature => signature;
}

public static partial class PointerExtensions
{
    /// <summary>
    /// The pointer's <c>OrTypedNil()</c> for a pointer to a func type with an array or a one-way channel in it: the pointer
    /// carries <paramref name="signature"/> (<see cref="GoSigDims"/>), the lengths and directions of its static type.
    /// </summary>
    public static ж<T> OrTypedNil<T>(this ж<T>? box, string signature) where T : Delegate
    {
        if (box is null || box.IsNilPointer)
            return ж<T>.NilBoxOfFunc(signature);

        GoReflect.CarryPointeeSignature(box, GoSigDims.Parse(signature));
        return box;
    }
}

public abstract partial class ж<T>
{
    /// <summary>
    /// The canonical typed nil for a pointer to a func type with an array or a one-way channel in it, what
    /// <c>(*func() [4]byte)(nil)</c> is: one instance for each <typeparamref name="T"/> and signature.
    /// </summary>
    /// <param name="signature">The signature's text (<see cref="GoSigDims"/>).</param>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<T> NilBoxOfFunc(string signature) =>
        (ж<T>)GoBoxTables.NilChanBoxes.GetOrAdd((typeof(T), signature), static (key, _) => new NilFuncBox<T>(GoSigDims.Parse(key.Item2)), 0);
}
