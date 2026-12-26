namespace go;

using fmt = fmt_package;

partial class main_package {

internal static (Δany, Δstring) tp<Δany, Δstring>(Δany a, Δstring b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (a, b);
}

internal static Δint tp2<Δint>(Δint v) {
    v = v.ΔCopy();

    return v;
}

internal static (Δlen, Δcap) tp3<Δlen, Δcap>(Δlen a, Δcap b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (a, b);
}

partial interface number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

internal static Δfloat64 /*total*/ sum<Δfloat64>(params variadic<Δfloat64> vsʗp)
    where Δfloat64 : /* number */ IAdditionOperators<Δfloat64, Δfloat64, Δfloat64>, ISubtractionOperators<Δfloat64, Δfloat64, Δfloat64>, IMultiplyOperators<Δfloat64, Δfloat64, Δfloat64>, IDivisionOperators<Δfloat64, Δfloat64, Δfloat64>, IIncrementOperators<Δfloat64>, IDecrementOperators<Δfloat64>, IUnaryNegationOperators<Δfloat64, Δfloat64>, IEqualityOperators<Δfloat64, Δfloat64, bool>, IComparisonOperators<Δfloat64, Δfloat64, bool>, new()
{
    Δfloat64 total = builtin.GoZero<Δfloat64>();
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        total += v;
    }
    return total;
}

partial struct holder<Δstring> {
    internal Δstring v;
    internal slice<byte> name;
}

internal static Δstring get<Δstring>(this holder<Δstring> h) { return h.v.ΔCopy(); }

internal static void set<Δstring>(this ref holder<Δstring> h, Δstring v) { global::go.golib.GoValueAssign.CopyInto(ref h.v, v); }

partial struct pair<Δerror, Δnil> {
    internal Δerror error;
    internal Δnil b;
}

internal static pair<Δerror, Δnil> newPair<Δerror, Δnil>(Δerror e, Δnil n) {
    return new pair<Δerror, Δnil>(error: e.ΔCopy(), b: n.ΔCopy());
}

internal static Δbool first<Δbool, _Δt1>(this pair<Δbool, _Δt1> p) { return p.error.ΔCopy(); }

internal static @string outside(nint v) { return fmt.Sprint(len("abc"), v, (any)v); }

internal static nint inner<Δstring>(Δstring v) {
    v = v.ΔCopy();

    [GoFunc("inner[...].func1")] slice<Δstring> keep(Δstring x) => slice<Δstring>([x.ΔCopy(), v.ΔCopy()]);
    map<nint, Δstring> m = default;
    m = new map<nint, Δstring>{[1] = v.ΔCopy()};
    return len(keep(v)) + len(m);
}

internal static Δbyte convert<Δrune, Δbyte>(Δrune r)
    where Δrune : /* ~int32 | ~int64 */ IAdditionOperators<Δrune, Δrune, Δrune>, ISubtractionOperators<Δrune, Δrune, Δrune>, IMultiplyOperators<Δrune, Δrune, Δrune>, IDivisionOperators<Δrune, Δrune, Δrune>, IIncrementOperators<Δrune>, IDecrementOperators<Δrune>, IUnaryNegationOperators<Δrune, Δrune>, IModulusOperators<Δrune, Δrune, Δrune>, IBitwiseOperators<Δrune, Δrune, Δrune>, IShiftOperators<Δrune, int, Δrune>, IEqualityOperators<Δrune, Δrune, bool>, IComparisonOperators<Δrune, Δrune, bool>, new()
    where Δbyte : /* ~int32 | ~int64 */ IAdditionOperators<Δbyte, Δbyte, Δbyte>, ISubtractionOperators<Δbyte, Δbyte, Δbyte>, IMultiplyOperators<Δbyte, Δbyte, Δbyte>, IDivisionOperators<Δbyte, Δbyte, Δbyte>, IIncrementOperators<Δbyte>, IDecrementOperators<Δbyte>, IUnaryNegationOperators<Δbyte, Δbyte>, IModulusOperators<Δbyte, Δbyte, Δbyte>, IBitwiseOperators<Δbyte, Δbyte, Δbyte>, IShiftOperators<Δbyte, int, Δbyte>, IEqualityOperators<Δbyte, Δbyte, bool>, IComparisonOperators<Δbyte, Δbyte, bool>, new()
{ return builtin.ConvertToType<Δbyte>(builtin.ConvertToUInt64<Δrune>(r)); }

internal static void typeParams() {
    var (ᴛ1, ᴛ2) = tp<nint, @string>(1, (@string)"x");
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(tp2((@string)"s"));
    var (ᴛ3, ᴛ4) = tp3(1.5D, true);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(sum<nint>(1, 2, 3), sum(1.5D, (float64)2D));
    var h = new holder<nint>(v: 3, name: slice<byte>("n"u8));
    h.set(4);
    fmt.Println(h.get(), len(h.name));
    var p = newPair<@string, nint>((@string)"e", 7);
    fmt.Println(p.first(), p.error, p.b);
    fmt.Println(outside(5), inner((@string)"q"), convert<int32, int64>(9));
}

} // end main_package
