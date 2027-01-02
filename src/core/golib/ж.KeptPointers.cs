// ж.KeptPointers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.golib;

namespace go;

public abstract partial class ж<T> : IKeptPointer
{
    object? IKeptPointer.ViewSource => ViewSource;

    private protected virtual object? ViewSource => null;

    object IKeptPointer.CopyOver(object? source, nuint address) => CopyOver(source, address);

    private protected virtual object CopyOver(object? source, nuint address)
    {
        ж<T> copy = (ж<T>)MemberwiseClone();
        copy.m_pin = null;
        return copy;
    }
}
