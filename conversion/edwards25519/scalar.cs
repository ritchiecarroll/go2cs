// Copyright (c) 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io;

using binary = encoding.binary_package;
using errors = errors_package;
using bits = math.bits_package;
using encoding;
using math;

partial class edwards25519_package {

partial struct Scalar {
    internal fiatScalarMontgomeryDomainFieldElement s;
}

public static ж<Scalar> NewScalar() {
    return Ꮡ(new Scalar());
}

internal static ж<Scalar> MultiplyAdd⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> x, ж<Scalar> y, ж<Scalar> z) {
    var zCopy = @new<Scalar>().Set(z);
    return Ꮡs.Multiply(x, y).Add(Ꮡs, zCopy);
}

internal static ж<Scalar> Add⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡx, ж<Scalar> Ꮡy) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();
    ref var y = ref Ꮡy.DerefOrNull();

    fiatScalarAdd(ref builtin.nonnil(ref s).s, ref builtin.nonnil(ref x).s, ref builtin.nonnil(ref y).s);
    return Ꮡs;
}

internal static ж<Scalar> Subtract⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡx, ж<Scalar> Ꮡy) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();
    ref var y = ref Ꮡy.DerefOrNull();

    fiatScalarSub(ref builtin.nonnil(ref s).s, ref builtin.nonnil(ref x).s, ref builtin.nonnil(ref y).s);
    return Ꮡs;
}

internal static ж<Scalar> Negate⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡx) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();

    fiatScalarOpp(ref builtin.nonnil(ref s).s, ref builtin.nonnil(ref x).s);
    return Ꮡs;
}

internal static ж<Scalar> Multiply⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡx, ж<Scalar> Ꮡy) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();
    ref var y = ref Ꮡy.DerefOrNull();

    fiatScalarMul(ref builtin.nonnil(ref s).s, ref builtin.nonnil(ref x).s, ref builtin.nonnil(ref y).s);
    return Ꮡs;
}

internal static ж<Scalar> Set⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡx) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();

    s.AssignFrom(x);
    return Ꮡs;
}

internal static (ж<Scalar>, error) SetUniformBytes⁔(/*this*/ ж<Scalar> Ꮡs, slice<byte> x) {
    if (len(x) != 64) {
        return (default, errors.New("edwards25519: invalid SetUniformBytes input length"));
    }

    Ꮡs.setShortBytes(x[..21]);
    var t = @new<Scalar>().setShortBytes(x[21..42]);
    Ꮡs.Add(Ꮡs, t.Multiply(t, scalarTwo168));
    t.setShortBytes(x[42..]);
    Ꮡs.Add(Ꮡs, t.Multiply(t, scalarTwo336));

    return (Ꮡs, default);
}

internal static ж<Scalar> scalarTwo168 = Ꮡ(new Scalar(s: array<uint64>([0x5b8ab432eac74798UL, 0x38afddd6de59d5d7UL,
    0xa2c131b399411b7cUL, 0x6329a7ed9ce5a30UL])
));
internal static ж<Scalar> scalarTwo336 = Ꮡ(new Scalar(s: array<uint64>([0xbd3d108e2b35ecc5UL, 0x5c3a3718bdf9c90bUL,
    0x63aa97a331b4f2eeUL, 0x3d217f5be65cb5cUL])
));

internal static ж<Scalar> setShortBytes⁔(/*this*/ ж<Scalar> Ꮡs, slice<byte> x) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (len(x) >= 32) {
        throw panic("edwards25519: internal error: setShortBytes called with a long string");
    }
    ref var buf = ref heap(new array<byte>(32), out var Ꮡbuf);
    copy(buf[..], x);
    var ᴛ1 = builtin.nonnil(ref s).s.Value;
    fiatScalarFromBytes(ref ᴛ1, Ꮡbuf);
    var ᴛ2 = (fiatScalarNonMontgomeryDomainFieldElement)((builtin.nonnil(ref s).s).Value);
    fiatScalarToMontgomery(ref builtin.nonnil(ref s).s, ref ᴛ2);
    return Ꮡs;
}

internal static (ж<Scalar>, error) SetCanonicalBytes⁔(/*this*/ ж<Scalar> Ꮡs, slice<byte> x) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (len(x) != 32) {
        return (default, errors.New("invalid scalar length"));
    }
    if (!isReduced(x)) {
        return (default, errors.New("invalid scalar encoding"));
    }

    var ᴛ3 = builtin.nonnil(ref s).s.Value;
    fiatScalarFromBytes(ref ᴛ3, Ꮡ(array<byte>.Alias(x, 32)));
    var ᴛ4 = (fiatScalarNonMontgomeryDomainFieldElement)((builtin.nonnil(ref s).s).Value);
    fiatScalarToMontgomery(ref builtin.nonnil(ref s).s, ref ᴛ4);

    return (Ꮡs, default);
}

[GoLazy] partial class lazyᴛscalarMinusOneBytes { internal static array<byte> scalarMinusOneBytes = array<byte>([236, 211, 245, 92, 26, 99, 18, 88, 214, 156, 247, 162, 222, 249, 222, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 16]); }

internal static bool isReduced(slice<byte> s) {
    if (len(s) != 32) {
        return false;
    }

    var s0 = binary.LittleEndian.Uint64(s[..8]);
    var s1 = binary.LittleEndian.Uint64(s[8..16]);
    var s2 = binary.LittleEndian.Uint64(s[16..24]);
    var s3 = binary.LittleEndian.Uint64(s[24..]);

    var l0 = binary.LittleEndian.Uint64(scalarMinusOneBytes[..8]);
    var l1 = binary.LittleEndian.Uint64(scalarMinusOneBytes[8..16]);
    var l2 = binary.LittleEndian.Uint64(scalarMinusOneBytes[16..24]);
    var l3 = binary.LittleEndian.Uint64(scalarMinusOneBytes[24..]);

    var (_, b) = bits.Sub64(l0, s0, 0);
    (_, b) = bits.Sub64(l1, s1, b);
    (_, b) = bits.Sub64(l2, s2, b);
    (_, b) = bits.Sub64(l3, s3, b);
    return b == 0;
}

internal static (ж<Scalar>, error) SetBytesWithClamping⁔(/*this*/ ж<Scalar> Ꮡs, slice<byte> x) {
    if (len(x) != 32) {
        return (default, errors.New("edwards25519: invalid SetBytesWithClamping input length"));
    }

    array<byte> wideBytes = new(64);
    copy(wideBytes[..], x[..]);
    wideBytes[0] &= (byte)(248);
    wideBytes[31] &= (byte)(63);
    wideBytes[31] |= (byte)(64);
    return Ꮡs.SetUniformBytes(wideBytes[..]);
}

internal static slice<byte> Bytes⁔(/*this*/ ж<Scalar> Ꮡs) {
    ref var encoded = ref heap(new array<byte>(32), out var Ꮡencoded);
    return Ꮡs.bytes(Ꮡencoded);
}

internal static slice<byte> bytes⁔(/*this*/ ж<Scalar> Ꮡs, /*[32]*/ ж<array<byte>> Ꮡout) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var @out = ref Ꮡout.DerefOrNull();

    fiatScalarNonMontgomeryDomainFieldElement ss = default;
    fiatScalarFromMontgomery(ref ss, ref builtin.nonnil(ref s).s);
    var ᴛ5 = ss.Value;
    fiatScalarToBytes(ref (Ꮡout).DerefOrNull(), ref ᴛ5);
    return @out[..];
}

internal static nint Equal⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡt) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var t = ref Ꮡt.DerefOrNull();

    fiatScalarMontgomeryDomainFieldElement diff = default;
    fiatScalarSub(ref diff, ref builtin.nonnil(ref s).s, ref builtin.nonnil(ref t).s);
    uint64 nonzero = default;
    var ᴛ6 = diff.Value;
    fiatScalarNonzero(ref nonzero, ref ᴛ6);
    nonzero |= (uint64)((nonzero >> 32));
    nonzero |= (uint64)((nonzero >> 16));
    nonzero |= (uint64)((nonzero >> 8));
    nonzero |= (uint64)((nonzero >> 4));
    nonzero |= (uint64)((nonzero >> 2));
    nonzero |= (uint64)((nonzero >> 1));
    return (nint)(~nonzero) & 1;
}

internal static /*[256]*/ array<int8> nonAdjacentForm⁔(/*this*/ ж<Scalar> Ꮡs, nuint w) {
    var b = Ꮡs.Bytes();
    if (b[31] > 127) {
        throw panic("scalar has high bit set illegally");
    }
    if (w < 2) {
        throw panic("w must be at least 2 by the definition of NAF");
    } else if (w > 8) {
        throw panic("NAF digits must fit in int8");
    }

    array<int8> naf = new(256);
    array<uint64> digits = new(5);

    for (nint i = 0; i < 4; i++) {
        digits[i] = binary.LittleEndian.Uint64(b.slice(i * 8));
    }

    var width = (uint64)(((uint64)1).Lsh(w));
    var windowMask = (uint64)(width - 1);

    nuint pos = (nuint)0;
    var carry = (uint64)0;
    while (pos < 256) {
        nuint indexU64 = pos / 64;
        nuint indexBit = pos % 64;
        uint64 bitBuf = default;
        if (indexBit < 64 - w) {
            bitBuf = digits[indexU64].Rsh(indexBit);
        } else {
            bitBuf = (digits[indexU64].Rsh(indexBit)) | (digits[1 + indexU64].Lsh((64 - indexBit)));
        }

        var window = carry + (bitBuf & windowMask);

        if ((window & 1) == 0) {
            pos += 1;
            continue;
        }

        if (window < width / 2) {
            carry = 0;
            naf[pos] = (int8)window;
        } else {
            carry = 1;
            naf[pos] = (int8)((int8)window - (int8)width);
        }

        pos += w;
    }
    return naf.Clone();
}

internal static /*[64]*/ array<int8> signedRadix16⁔(/*this*/ ж<Scalar> Ꮡs) {
    var b = Ꮡs.Bytes();
    if (b[31] > 127) {
        throw panic("scalar has high bit set illegally");
    }

    array<int8> digits = new(64);

    for (nint i = 0; i < 32; i++) {
        digits[2 * i] = (int8)((byte)(b[i] & 15));
        digits[2 * i + 1] = (int8)((byte)((b[i] >> 4) & 15));
    }

    for (nint i = 0; i < 63; i++) {
        var carry = (int8)(((int8)(digits[i] + 8) >> 4));
        digits[i] -= (int8)(carry << 4);
        digits[i + 1] += carry;
    }

    return digits.Clone();
}

} // end edwards25519_package
