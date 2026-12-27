// Copyright (c) 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io.edwards25519;

using errors = errors_package;

partial class field_package {

internal static (ж<Element>, error) SetWideBytes⁔(/*this*/ ж<Element> Ꮡv, slice<byte> x) {
    ref var v = ref Ꮡv.DerefOrNull();

    if (len(x) != 64) {
        return (default, errors.New("edwards25519: invalid SetWideBytes input size"));
    }

    var (lo, _) = @new<Element>().SetBytes(x[..32]);
    var loMSB = (uint64)(x[31] >> 7);
    var (hi, _) = @new<Element>().SetBytes(x[32..]);
    var hiMSB = (uint64)(x[63] >> 7);

    v.l0 = lo.l0 + loMSB * 19 + hi.l0 * 2 * 19 + hiMSB * 2 * 19 * 19;
    v.l1 = lo.l1 + hi.l1 * 2 * 19;
    v.l2 = lo.l2 + hi.l2 * 2 * 19;
    v.l3 = lo.l3 + hi.l3 * 2 * 19;
    v.l4 = lo.l4 + hi.l4 * 2 * 19;

    return (Ꮡv.carryPropagate(), default);
}

} // end field_package
