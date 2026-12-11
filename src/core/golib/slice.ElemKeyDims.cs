// slice.ElemKeyDims.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go;

// reflect.MakeSlice's record of the key length of the map a slice's element chain reaches (P1-FIELD-ELEM-MAPKEY-DIMS),
// the ReflectWithElemDims twin (slice.cs), so a slice made with no map in hand names the type its struct field has.
public partial interface IGoReflectSlice
{
    /// <summary>This slice with its element chain's map-key dims recorded (<c>GoReflect.WithElemKeyDims</c>); this value where no record can be made.</summary>
    // A member with a default body, as ReflectWithElemDims: what an implementer compiled before it existed does, it
    // records nothing. ISlice<T> implements it.
    object ReflectWithElemKeyDims(nint[] dims) => this;
}

public partial interface ISlice<T>
{
    // Only an unnamed slice<T> carries the record: a named slice answers its key off its own stamp.
    object IGoReflectSlice.ReflectWithElemKeyDims(nint[] dims) => this is slice<T> raw ? GoReflect.WithElemKeyDims(raw, dims) : this;
}
