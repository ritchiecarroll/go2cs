namespace go;

using fmt = fmt_package;
using fnv = hash.fnv_package;
using Δmath = math_package;
using rand = go.math.rand.v2.rand_package;
using runtime = runtime_package;
using go.math.rand.v2;
using hash;
using Δhash = hash_package;

partial class main_package {

internal static partial uint64 hash(Func<float64, float64> f, slice<float64> inputs) {
    var h = fnv.New64a();

    foreach (var (_, x) in range(inputs)) {
        var bits = Δmath.Float64bits(f(x));
        array<byte> b = new(8);

        foreach (var i in range(len(b))) {
            b[i] = (byte)(bits.Rsh((int64)(8 * i)));
        }

        h.Write(b[..]);
    }

    return h.Sum64();
}

internal static void main() {
    foreach (var (_, x) in range(slice<float64>([0D, Δmath.Copysign(0D, -1D), 1D, Δmath.Inf(1), Δmath.Inf(-1), Δmath.NaN(), -1D, -5e-324D, -1e300D]))) {
        fmt.Println(x, Δmath.Log(x));
    }

    if (runtime.GOARCH != "amd64"u8) {
        return;
    }

    foreach (var (_, x) in range(slice<float64>([5e-324D, 1e-323D, 1e-310D, 2.225073858507201e-308D, 2.2250738585072014e-308D, Δmath.Sqrt2 / 2D, Δmath.Sqrt2, Δmath.Nextafter(Δmath.Sqrt2 / 2D, 0D),
        Δmath.Nextafter(Δmath.Sqrt2 / 2D, 1D), Δmath.Nextafter(1D, 0D), Δmath.Nextafter(1D, 2D), 0.1D, 10D, 1e300D, Δmath.MaxFloat64]))) {
        fmt.Println(x, Δmath.Log(x), Δmath.Log10(x), Δmath.Log2(x), Δmath.Log1p(x), Δmath.Pow(x, 1.0D / 3D));
    }

    foreach (var (_, bits) in range(slice<uint64>([0x7FF8000000000001UL, 0xFFF8000000000001UL, 0x7FF8000000000123UL, 0xFFF8000000000123UL]))) {
        fmt.Printf("%x\n"u8, Δmath.Float64bits(Δmath.Log(Δmath.Float64frombits(bits))));
    }

    var random = rand.New(new rand.PCGжSource(rand.NewPCG(1, 2)));
    var (near, all, denormal) = (new slice<float64>(50000), new slice<float64>(50000), new slice<float64>(50000));

    foreach (var i in range(len(near))) {
        near[i] = random.Float64() * 40D;
        all[i] = Δmath.Float64frombits(random.Uint64N(0x7FF0000000000000UL));
        denormal[i] = Δmath.Float64frombits(random.Uint64N(((uint64)1).Lsh((1 + random.UintN(52)))));
    }

    var lgamma = [GoFunc("main.func1")] (float64 x) => {
        var (v, _) = Δmath.Lgamma(x);
        return v;
    };
    var cubeRoot = [GoFunc("main.func2")] (float64 x) => Δmath.Pow(x, 1.0D / 3D);

    foreach (var (_, f) in range(slice<Func<float64, float64>>([Δmath.Log, Δmath.Log10, Δmath.Log2, Δmath.Log1p, Δmath.Asinh, Δmath.Acosh, lgamma, cubeRoot]))) {
        fmt.Printf("%x %x %x\n"u8, hash(f, near), hash(f, all), hash(f, denormal));
    }
}

} // end main_package
