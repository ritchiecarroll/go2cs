namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static float64 negative = -1.0D;
internal static float64 zero = 0.0D;
internal static float64 one = 1.0D;
internal static float64 inf = Δmath.Inf(1);
internal static float64 signaling = Δmath.Float64frombits(0x7ff0000000001234UL);
internal static float64 quiet = Δmath.Float64frombits(0xfff8000000004321UL);

internal static void bits(@string name, float64 x) {
    fmt.Printf("%-24s %016x\n"u8, name, Δmath.Float64bits(x));
}

internal static partial void nans() {
    bits("Sqrt(-1)", Δmath.Sqrt(negative));
    bits("Sqrt(-Inf)", Δmath.Sqrt(-inf));
    bits("Sqrt(signaling)", Δmath.Sqrt(signaling));
    bits("Sqrt(quiet)", Δmath.Sqrt(quiet));

    var f = Δmath.Sqrt;
    bits("a func value of Sqrt", f(negative));
    bits("Pow(-1, 0.5)", Δmath.Pow(negative, 0.5D));
    fmt.Printf("%-24s %08x\n"u8, "float32(Sqrt(-1))", Δmath.Float32bits((float32)Δmath.Sqrt((float64)(float32)negative)));

    bits("Floor(signaling)", Δmath.Floor(signaling));
    bits("Floor(quiet)", Δmath.Floor(quiet));
    bits("Ceil(signaling)", Δmath.Ceil(signaling));
    bits("Ceil(quiet)", Δmath.Ceil(quiet));
    bits("Trunc(signaling)", Δmath.Trunc(signaling));
    bits("Trunc(quiet)", Δmath.Trunc(quiet));
    bits("RoundToEven(signaling)", Δmath.RoundToEven(signaling));
    bits("RoundToEven(quiet)", Δmath.RoundToEven(quiet));
    bits("FMA(signaling, 1, 1)", Δmath.FMA(signaling, one, one));
    bits("FMA(1, 1, quiet)", Δmath.FMA(one, one, quiet));
    bits("FMA(Inf, 0, 1)", Δmath.FMA(inf, zero, one));
}

internal static void numbers() {
    var values = slice<float64>([
        0D, Δmath.Copysign(0D, -1D), 0.25D, -0.25D, 0.5D, -0.5D, 1.5D, -1.5D, 2.5D, -2.5D, 3.5D, 0.49999999999999994D, 4503599627370495.5D,
        -4503599627370497.5D, 9007199254740992D, 1e300D, -1e300D, Δmath.SmallestNonzeroFloat64, Δmath.MaxFloat64, inf, -inf
    ]);

    foreach (var (_, x) in range(values)) {
        fmt.Printf("%g: %g %g %g %g %g\n"u8, x, Δmath.Sqrt(Δmath.Abs(x)), Δmath.Floor(x), Δmath.Ceil(x), Δmath.Trunc(x), Δmath.RoundToEven(x));
    }

    foreach (var (i, x) in range(values)) {
        var (y, z) = (values[(i * 5 + 3) % len(values)], values[(i * 7 + 1) % len(values)]);
        var r = Δmath.FMA(x, y, z); if (r == r) {
            fmt.Printf("FMA(%g, %g, %g) = %g\n"u8, x, y, z, r);
        }
    }

    fmt.Println(Δmath.FMA(0.1D, 10D, -1D), Δmath.FMA(1D + 9.313225746154785e-10D, 1D + 9.313225746154785e-10D, -1D - 1.862645149230957e-09D) == 8.673617379884035e-19D);
    fmt.Println(Δmath.FMA(5e-324D, 0.5D, 0D), Δmath.FMA(2.2250738585072014e-308D, 2.220446049250313e-16D, -5e-324D), Δmath.FMA(Δmath.MaxFloat64, 2D, -Δmath.MaxFloat64));
    fmt.Println(Δmath.Hypot(3D, 4D), Δmath.Sqrt2 == Δmath.Sqrt(2D), Δmath.Sqrt(5e-324D));
}

internal static void main() {
    nans();
    numbers();
}

} // end main_package
