namespace go;

using fmt = fmt_package;
using fnv = hash.fnv_package;
using Δmath = math_package;
using rand = go.math.rand.v2.rand_package;
using go.math.rand.v2;
using hash;
using Δhash = hash_package;

partial class main_package {

internal static partial uint64 hash(Func<float64, float64, float64> f, slice<float64> inputs) {
    var h = fnv.New64a();

    foreach (var (i, x) in range(inputs)) {
        var bits = Δmath.Float64bits(f(x, inputs[len(inputs) - 1 - i]));
        array<byte> b = new(8);

        foreach (var iΔ1 in range(len(b))) {
            b[iΔ1] = (byte)(bits.Rsh((int64)(8 * iΔ1)));
        }

        h.Write(b[..]);
    }

    return h.Sum64();
}

internal partial struct main_type /*dyn*/ {
    internal @string name;
    internal Func<float64, float64, float64> call;
}

internal static void main() {
    var special = slice<float64>([0D, Δmath.Copysign(0D, -1D), 1D, -1D, Δmath.Inf(1), Δmath.Inf(-1), Δmath.NaN(), 5e-324D, 1e-310D, 2.2250738585072014e-308D, 1e-9D, -1e-9D, 3.725290298461914e-09D,
        709.782712893384D, 709.78271289338397D, 710D, -708.4D, -744.44D, -745.1332191019411D, -745.1332191019412D, 1023.9999999999999D, 1024D, -1022.5D, -1074D, -1074.5D, 1e300D, Δmath.MaxFloat64]);

    foreach (var (_, x) in range(special)) {
        fmt.Println(x, Δmath.Exp(x), Δmath.Exp2(x), Δmath.Log(x), Δmath.Hypot(x, 3D), Δmath.Hypot(-2D, x), Δmath.Hypot(x, x));
    }

    fmt.Println(Δmath.Hypot(2D, 5D), Δmath.Hypot(515.2126285020654D, 813.6399609900968D), Δmath.Log(176D), Δmath.Log(0.64D), Δmath.Log(1.435654951192872D));
    fmt.Println(Δmath.Exp(1.2009861519613594D), Δmath.Exp2(23.640930060960386D));

    var random = rand.New(new rand.PCGжSource(rand.NewPCG(1, 2)));
    var (near, far, all, whole) = (new slice<float64>(50000), new slice<float64>(50000), new slice<float64>(50000), new slice<float64>(50000));

    foreach (var i in range(len(near))) {
        near[i] = (random.Float64() - 0.5D) * 40D;
        far[i] = (random.Float64() - 0.5D) * 2200D;
        all[i] = Δmath.Float64frombits(random.Uint64N(0x7FF0000000000000UL));
        whole[i] = (float64)(1 + random.IntN(1000));
    }

    foreach (var (_, f) in range(new main_type[]{
        new("Exp", [GoFunc("main.func1")] (float64 a, float64 _) => Δmath.Exp(a)),
        new("Exp2", [GoFunc("main.func2")] (float64 a, float64 _) => Δmath.Exp2(a)),
        new("Log", [GoFunc("main.func3")] (float64 a, float64 _) => Δmath.Log(Δmath.Abs(a))),
        new("Hypot", Δmath.Hypot)
    }.slice())) {
        fmt.Printf("%s %x %x %x %x\n"u8, f.name, hash(f.call, near), hash(f.call, far), hash(f.call, all), hash(f.call, whole));
    }
}

} // end main_package
