// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build purego
namespace go.hash;

using rand = crypto.rand_package;
using errors = errors_package;
using byteorder = @internal.byteorder_package;
using math = math_package;
using bits = go.math.bits_package;
using reflect = reflect_package;
using @internal;
using crypto;
using go.math;

partial class maphash_package {

internal const bool purego = true;

internal static array<uint64> hashkey = new(4);

[GoInit] internal static void init() {
    foreach (var i in range(len(hashkey))) {
        hashkey[i] = randUint64();
    }
}

internal static uint64 rthash(slice<byte> buf, uint64 seed) {
    if (len(buf) == 0) {
        return seed;
    }
    return wyhash(buf, seed, (uint64)len(buf));
}

internal static uint64 rthashString(@string s, uint64 state) {
    return rthash(slice<byte>(s), state);
}

internal static uint64 randUint64() {
    var buf = new slice<byte>(8);
    (_, _) = rand.Read(buf);
    return byteorder.LEUint64(buf);
}

// This is a port of wyhash implementation in runtime/hash64.go,
// without using unsafe for purego.
internal static UntypedInt m5 => 0x1d8e4e27c47d124f;

internal static uint64 wyhash(slice<byte> key, uint64 seed, uint64 len) {
    var p = key;
    var i = len;
    uint64 a = default, b = default;
    seed ^= (uint64)(hashkey[0]);

    if (i > 16) {
        if (i > 48) {
            var seed1 = seed;
            var seed2 = seed;
            for (; i > 48; i -= 48) {
                var evalᴛ1 = r8(p);
                var evalᴛ2 = p[8..];
                var evalᴛ3 = r8(evalᴛ2);
                seed = mix(evalᴛ1 ^ hashkey[1], evalᴛ3 ^ seed);
                var evalᴛ4 = p[16..];
                var evalᴛ5 = r8(evalᴛ4);
                var evalᴛ6 = p[24..];
                var evalᴛ7 = r8(evalᴛ6);
                seed1 = mix(evalᴛ5 ^ hashkey[2], evalᴛ7 ^ seed1);
                var evalᴛ8 = p[32..];
                var evalᴛ9 = r8(evalᴛ8);
                var evalᴛ10 = p[40..];
                var evalᴛ11 = r8(evalᴛ10);
                seed2 = mix(evalᴛ9 ^ hashkey[3], evalᴛ11 ^ seed2);
                p = p[48..];
            }
            seed ^= (uint64)((seed1 ^ seed2));
        }
        for (; i > 16; i -= 16) {
            var evalᴛ12 = r8(p);
            var evalᴛ13 = p[8..];
            var evalᴛ14 = r8(evalᴛ13);
            seed = mix(evalᴛ12 ^ hashkey[1], evalᴛ14 ^ seed);
            p = p[16..];
        }
    }
    switch (ᐧ) {
    case {} when i is 0: {
        return seed;
    }
    case {} when i is < 4: {
        a = r3(p, i);
        break;
    }
    default: {
        var n = (i >> 3) << 2;
        a = r4(p) << 32 | r4(p.slice((nint)(n)));
        b = r4(p.slice((nint)(i - 4))) << 32 | r4(p.slice((nint)(i - 4 - n)));
        break;
    }}
    return mix((uint64)m5 ^ len, mix(a ^ hashkey[1], b ^ seed));
}

internal static uint64 r3(slice<byte> p, uint64 k) {
    return ((uint64)p[0] << 16) | ((uint64)p[(k >> 1)] << 8) | (uint64)p[k - 1];
}

internal static uint64 r4(slice<byte> p) {
    return (uint64)byteorder.LEUint32(p);
}

internal static uint64 r8(slice<byte> p) {
    return byteorder.LEUint64(p);
}

internal static uint64 mix(uint64 a, uint64 b) {
    var (hi, lo) = bits.Mul64(a, b);
    return hi ^ lo;
}

internal static uint64 comparableHash<T, Tᴀ>(T v, Seed seed)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    ref var h = ref heap(new Hash(), out var Ꮡh);
    h.SetSeed(seed);
    writeComparable<T, Tᴀ>(Ꮡh, v);
    return h.Sum64();
}

internal static void writeComparable<T, Tᴀ>(ж<Hash> h, T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var vv = reflect.ValueOf((v).OrTypedNilOf<T, Tᴀ>());
    appendT(h, vv);
}

// appendT hash a value.
internal static void appendT(ж<Hash> Ꮡh, reflect.Value v) {
    ref var h = ref Ꮡh.DerefOrNull();

    h.WriteString(v.Type().String());
    switch (v.Kind()) {
    case var ᴛ when ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Int: {
        array<byte> buf = new(8);
        byteorder.LEPutUint64(buf[..], (uint64)v.Int());
        h.Write(buf[..]);
        return;
    }
    case var ᴛ when ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uint || ᴛ == reflect.Uintptr: {
        array<byte> buf = new(8);
        byteorder.LEPutUint64(buf[..], v.Uint());
        h.Write(buf[..]);
        return;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        array<byte> buf = new(8);
        foreach (var i in range<uint64>((uint64)v.Len())) {
            byteorder.LEPutUint64(buf[..], i);
            // do not want to hash to the same value,
            // [2]string{"foo", ""} and [2]string{"", "foo"}.
            h.Write(buf[..]);
            appendT(Ꮡh, v.Index((nint)i));
        }
        return;
    }
    case var ᴛ when ᴛ == reflect.String: {
        h.WriteString(v.String());
        return;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        array<byte> buf = new(8);
        foreach (var i in range(v.NumField())) {
            var f = v.Field(i);
            byteorder.LEPutUint64(buf[..], (uint64)i);
            // do not want to hash to the same value,
            // struct{a,b string}{"foo",""} and
            // struct{a,b string}{"","foo"}.
            h.Write(buf[..]);
            appendT(Ꮡh, f);
        }
        return;
    }
    case var ᴛ when ᴛ == reflect.Complex64 || ᴛ == reflect.Complex128: {
        var c = v.Complex();
        h.float64(real(c));
        h.float64(imag(c));
        return;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        h.float64(v.Float());
        return;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        h.WriteByte(btoi(v.Bool()));
        return;
    }
    case var ᴛ when ᴛ == reflect.UnsafePointer || ᴛ == reflect.Pointer || ᴛ == reflect.Chan: {
        array<byte> buf = new(8);
        // because pointing to the abi.Escape call in comparableReady,
        // So this is ok to hash pointer,
        // this way because we know their target won't be moved.
        byteorder.LEPutUint64(buf[..], (uint64)v.Pointer());
        h.Write(buf[..]);
        return;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        appendT(Ꮡh, v.Elem());
        return;
    }}
    throw panic(errors.New("maphash: hash of unhashable type "u8 + v.Type().String()));
}

internal static void float64⁔(/*this*/ ref Hash h, float64 f) {
    if (f == 0D) {
        h.WriteByte(0);
        return;
    }
    array<byte> buf = new(8);
    if (f != f) {
        byteorder.LEPutUint64(buf[..], randUint64());
        h.Write(buf[..]);
        return;
    }
    byteorder.LEPutUint64(buf[..], math.Float64bits(f));
    h.Write(buf[..]);
}

internal static byte btoi(bool b) {
    if (b) {
        return 1;
    }
    return 0;
}

} // end maphash_package
