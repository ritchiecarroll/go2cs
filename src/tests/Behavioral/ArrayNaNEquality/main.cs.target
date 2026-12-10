namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial struct point {
    internal float64 x;
}

partial struct holder {
    internal array<float64> arr = new(1);
}

partial struct pair {
    internal array<float32> a = new(2);
    internal array<float32> b = new(2);
}

internal static void main() {
    var nan = Δmath.NaN();
    var a = array<float64>([nan]);
    var b = a.Clone();
    fmt.Println("[1]float64: a==a", a == a, "a==copy", a == b, "a!=a", a != a);
    fmt.Println("[2]float64:", array<float64>([1D, nan]) == array<float64>([1D, nan]));
    fmt.Println("[1]float32:", array<float32>([(float32)nan]) == array<float32>([(float32)nan]));
    fmt.Println("[1]complex128:", array<complex128>([complex(nan, 0D)]) == array<complex128>([complex(nan, 0D)]));
    fmt.Println("[1]complex64:", array<complex64>([(complex64)complex(0D, nan)]) == array<complex64>([(complex64)complex(0D, nan)]));

    var pa = array<point>([new(nan)]);
    fmt.Println("[1]struct with a float: self", pa == pa);

    var ia = array<any>([nan]);
    fmt.Println("[1]any holding NaN: self", ia == ia);
    fmt.Println("array in an interface: self", AreEqual(((any)a.Clone()), ((any)a.Clone())));

    var h = new holder(a.Clone());
    fmt.Println("struct holding the array: self", h == h);

    var nested = new array<float64>[]{a.Clone(), a.Clone()}.array();
    fmt.Println("nested array: self", nested == nested);

    var p = new pair(array<float32>([1F, (float32)nan]), array<float32>([2F, 3F]));
    fmt.Println("struct of float arrays: self", p == p);

    var m = GoReflect.WithMapKeyDims(new map<array<float64>, nint>{}, 1);
    m[array<float64>([nan])] = 1;
    m[array<float64>([nan])] = 2;
    m[a] = 3;
    var (_, found) = m[a, ꟷ];
    fmt.Println("map[[1]float64] NaN keys: len", len(m), "found", found);

    var mh = new map<holder, nint>{};
    mh[h] = 1;
    mh[h] = 2;
    fmt.Println("map[struct holding the array] NaN keys: len", len(mh));

    fmt.Println("near: ints", array<nint>([1, 2, 3]) == array<nint>([1, 2, 3]), array<nint>([1, 2, 3]) == array<nint>([1, 2, 4]));
    fmt.Println("near: strings", array<@string>(["a", "b"]) == array<@string>(["a", "b"]), array<@string>(["a", "b"]) == array<@string>(["a", "c"]));
    fmt.Println("near: floats", array<float64>([1D, 2D]) == array<float64>([1D, 2D]), array<float64>([0D]) == array<float64>([Δmath.Copysign(0D, -1D)]));
    fmt.Println("near: any", array<any>([(nint)1, (@string)"x"]) == array<any>([(nint)1, (@string)"x"]), array<any>([(nint)1, (@string)"x"]) == array<any>([(nint)1, (nint)2]));
    fmt.Println("near: inf", array<float64>([Δmath.Inf(1)]) == array<float64>([Δmath.Inf(1)]));
    var mi = GoReflect.WithMapKeyDims(new map<array<nint>, nint>{[array<nint>([1, 2])] = 1}, 2);
    mi[array<nint>([1, 2])] = 2;
    var mz = GoReflect.WithMapKeyDims(new map<array<float64>, nint>{[array<float64>([0D])] = 1}, 1);
    mz[array<float64>([Δmath.Copysign(0D, -1D)])] = 2;
    fmt.Println("near: map keys", len(mi), mi[array<nint>([1, 2])], len(mz), mz[array<float64>([0D])]);
}

} // end main_package
