namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial struct phase /*num:complex64*/;

internal static T product<T>(T a, T b)
    where T : /* complex64 | complex128 | go2cs/Complex64Product.phase */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return a * b; }

internal static @string bits(complex64 z) {
    return fmt.Sprintf("%08x %08x"u8, Δmath.Float32bits(real(z)), Δmath.Float32bits(imag(z)));
}

internal partial struct main_v /*dyn*/ {
    internal complex64 z;
}

internal static partial void main() {
    var (a, b) = ((complex64)complex(0.1F, 0.7F), (complex64)complex(0.7F, 0.1F));
    fmt.Println(a * b, bits(a * b));
    var (c, d) = ((complex64)complex(1e30F, 1e30F), (complex64)complex(1e10F, 1e10F));
    fmt.Println(c * d, d * c);

    var step = (complex64)complex(Δmath.Cos(/* 2 * math.Pi / 30 */ 0.20943951023931956D), Δmath.Sin(/* 2 * math.Pi / 30 */ 0.20943951023931956D));
    var z = (complex64)1F;
    foreach (var _ᴛ1 in range(30)) {
        z *= step;
    }
    fmt.Println(z, bits(z));

    var p = ((phase)a) * ((phase)b);
    fmt.Println(p, product(a, b), product((phase)a, (phase)b), product((complex128)a, (complex128)b));
    var s = slice<complex64>([a, b]);
    s[0] *= s[1];
    var v = new main_v(b);
    v.z *= a;
    fmt.Println(s[0], v.z, a * 2F, 2F.i() * b, -a * b);

    var (inf, nan) = ((float32)Δmath.Inf(1), (float32)Δmath.NaN());
    fmt.Println(complex(0F, -imag(a)) * 0F, complex(inf, 1F) * complex(1F, 0F), complex(nan, 1F) * (complex64)1F.i());

    uint32 sum = 0, seed = 2463534242U;
    [GoFunc("main.func1")] float32 next() {
        seed ^= (uint32)((seed << 13));
        seed ^= (uint32)((seed >> 17));
        seed ^= (uint32)((seed << 5));
        return (float32)(int32)seed / (1 << 20);
    }
    foreach (var _ᴛ2 in range(100000)) {
        var r = complex(next(), next()) * complex(next(), next());
        sum = sum * 31 + Δmath.Float32bits(real(r));
        sum = sum * 31 + Δmath.Float32bits(imag(r));
    }
    fmt.Printf("%08x\n"u8, sum);
}

} // end main_package
