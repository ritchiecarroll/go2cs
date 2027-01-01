namespace go;

using sha256 = crypto.sha256_package;
using fmt = fmt_package;
using hash = hash_package;
using big = math.big_package;
using crypto;
using math;
using Δio = io_package;
using ꓸꓸꓸжbigꓸInt = variadic<ж<math.big_package.Int>>;

partial class main_package {

internal static uint64 state = 88172645463325252UL;

internal static uint64 next() {
    state ^= (uint64)((state << 13));
    state ^= (uint64)((state >> 7));
    state ^= (uint64)((state << 17));
    return state;
}

internal static ж<big.Int> number(nint words) {
    var b = new slice<byte>(words * 8);
    for (nint w = 0; w < words; w++) {
        var v = next();
        switch (next() % 5) {
        case 0: {
            v = 0;
            break;
        }
        case 1: {
            v = ~(uint64)0;
            break;
        }
        case 2: {
            v = (uint64)1 << 63;
            break;
        }}

        for (nint i = 0; i < 8; i++) {
            b[w * 8 + i] = (byte)(v.Rsh((int64)(8 * i)));
        }
    }
    var x = @new<big.Int>().SetBytes(b);
    if (next() % 2 == 0) {
        x.Neg(x);
    }
    return x;
}

internal static void put(hash.Hash h, params ꓸꓸꓸжbigꓸInt xsʗp) {
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        fmt.Fprintf(h, "%x;"u8, x.OrTypedNil());
    }
}

internal static partial void main() {
    foreach (var (_, words) in range(slice<nint>([0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 39, 40, 41, 64, 70]))) {
        var h = sha256.New();
        for (nint round = 0; round < 12; round++) {
            var (xΔ1, y) = (number(words), number(words));
            if (round % 3 == 0) {
                y = number(words / 2 + 1);
            }
            nuint s = (nuint)(next() % 200);
            put(h, @new<big.Int>().Add(xΔ1, y), @new<big.Int>().Sub(xΔ1, y), @new<big.Int>().Mul(xΔ1, y), @new<big.Int>().Mul(xΔ1, xΔ1));
            put(h, @new<big.Int>().Lsh(xΔ1, s), @new<big.Int>().Rsh(xΔ1, s));
            if (y.Sign() != 0) {
                var (q, r) = @new<big.Int>().QuoRem(@new<big.Int>().Mul(xΔ1, xΔ1), y, @new<big.Int>());
                var (d, m) = @new<big.Int>().DivMod(xΔ1, y, @new<big.Int>());
                put(h, q, r, d, m);
                if (words < 20) {
                    put(h, @new<big.Int>().Exp(@new<big.Int>().Abs(xΔ1), big.NewInt((int64)(next() % 1000)), y));
                }
            }
            var z = @new<big.Int>().Set(xΔ1);
            put(h, z.Add(z, y), z.Sub(y, z), z.Mul(z, y), z.Lsh(z, s), z.Rsh(z, s / 2), z.Add(z, z), z.Sub(z, xΔ1), z.Mul(z, z));
        }
        fmt.Printf("%2d words %x\n"u8, words, h.Sum(default)[..12]);
    }

    var x = number(6);
    fmt.Println(x.OrTypedNil());
    fmt.Println(@new<big.Int>().Sub(x, x).OrTypedNil(), @new<big.Int>().Lsh(x, 64).OrTypedNil(), @new<big.Int>().Rsh(x, 300).OrTypedNil());
    var f = big.NewInt(1);
    for (var i = (int64)2; i <= 60; i++) {
        f.Mul(f, big.NewInt(i));
    }
    fmt.Println(f.OrTypedNil(), f.BitLen(), @new<big.Int>().Sqrt(f).OrTypedNil());
}

} // end main_package
