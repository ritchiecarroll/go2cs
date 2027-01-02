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
    foreach (var (_, x) in range(slice<float64>([0D, Δmath.Copysign(0D, -1D), Δmath.Inf(1), Δmath.Inf(-1), Δmath.NaN(), 710D, -746D, -1e10D, -1e300D, Δmath.MaxFloat64]))) {
        fmt.Println(x, Δmath.Exp(x));
    }

    if (runtime.GOARCH != "amd64"u8) {
        return;
    }

    foreach (var (_, x) in range(slice<float64>([1D, -1D, 0.5D, 10D, 100.25D, 1e-300D, 5e-324D, 709.782712893384D, 709.78271289338397D, -708.4D, -744.44D, -745.1332191019411D, -745.1332191019412D]))) {
        fmt.Println(x, Δmath.Exp(x));
    }

    var random = rand.New(new rand.PCGжSource(rand.NewPCG(1, 2)));
    var (near, far) = (new slice<float64>(50000), new slice<float64>(50000));

    foreach (var i in range(len(near))) {
        near[i] = (random.Float64() - 0.5D) * 40D;
        far[i] = (random.Float64() - 0.5D) * 1500D;
    }

    fmt.Printf("%x %x\n"u8, hash(Δmath.Exp, near), hash(Δmath.Exp, far));

    foreach (var (_, f) in range(new Func<float64, float64>[]{Δmath.Sinh, Δmath.Cosh, Δmath.Tanh, Δmath.Erf, Δmath.Gamma, [GoFunc("main.func1")] (float64 x) => Δmath.Pow(Δmath.Abs(x), 1.7D)}.slice())) {
        fmt.Printf("%x\n"u8, hash(f, near));
    }

    var normal = rand.New(new rand.PCGжSource(rand.NewPCG(3, 4)));
    var normalʗ1 = normal;
    fmt.Printf("%x\n"u8, hash([GoFunc("main.func2")] (float64 _) => normalʗ1.ExpFloat64() + normalʗ1.NormFloat64(), near));
}

} // end main_package
