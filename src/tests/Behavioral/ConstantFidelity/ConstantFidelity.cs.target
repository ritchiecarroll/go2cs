namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static UntypedComplex cplx => /* 2 + 3i */ 2D + 3D.i();
internal static UntypedFloat ifloat => 1.5;
internal static UntypedInt iint => 7;
internal static UntypedInt irune => /* 'q' */ 113;

partial struct C128 /*num:complex128*/;
partial struct C64 /*num:complex64*/;

internal static void show(any v) { fmt.Printf("%v %T\n"u8, v, v); }

internal static void untypedComplexBoxing() {
    fmt.Println("== S4");
    fmt.Println((complex128)(cplx), (complex128)(-cplx), (complex128)(/* cplx * 2 */ 4D + 6D.i()));
    fmt.Printf("%v %T\n"u8, (complex128)(cplx), (complex128)(cplx));
    show((complex128)(cplx));
    any a = (complex128)(cplx);
    fmt.Println(a);
    fmt.Println(slice<any>([(complex128)(cplx), 1D.i()]), new map<@string, any>{["c"] = (complex128)(cplx)});
    show((float64)(ifloat));
    show((nint)(iint));
    show((int32)(irune));
    show(4D + -1D.i());
    complex64 typed = /* 1 + 1i */ 1F + 1F.i();
    show(typed);
}

internal static void complexDivision() {
    fmt.Println("== S5");
    complex128 z = default;
    var (one, i, oneI) = (complex(1D, 0D), complex(0D, 1D), complex(1D, 1D));
    var inf = complex(Δmath.Inf(1), 0D);
    fmt.Println(quo(one, z), quo(i, z), quo(oneI, z), quo(z, z));
    fmt.Println(quo(inf, one), quo(one, inf), quo(complex(Δmath.NaN(), 0D), z));
    fmt.Println(3D + 1D.i(), 2.2D + -0.4D.i(), (complex128)(/* complex(1e300, 1e300) / complex(1e300, 1e300) */ 1D));
    complex64 z64 = default;
    fmt.Println((complex64)one / z64, (complex64)oneI / (complex64)complex(1F, 2F));
    C128 nz = default;
    fmt.Println(((C128)one) / nz, ((C64)(complex64)one) / ((C64)z64), ((C128)complex(2D, 4D)) / ((C128)oneI));
    var x = one;
    x = quo(x, z);
    var s = slice<complex128>([one, i]);
    s[1] = quo(s[1], z);
    var m = new map<@string, complex128>{["k"] = oneI};
    m["k"] = quo(m["k"], z);
    var p = Ꮡ(s, 0);
    p.Value.QuoAssign(complex(2D, 0D));
    var nx = (C128)one;
    nx /= nz;
    fmt.Println(x, s, m["k"], nx);
}

internal static void exactFloatConstants() {
    fmt.Println("== S6");
    var x = /* -0.0 */ 0.0D;
    fmt.Println(x, 1D / x > 0D, Δmath.Signbit(x));
    const float64 negz = 0;
    float64 y = /* -0.0 */ 0.0D;
    fmt.Println((float64)(negz), y, Δmath.Signbit(negz), Δmath.Signbit(y), min(0.0D, /* -0.0 */ 0.0D), max(/* -0.0 */ 0.0D, 0.0D));
    var z = /* -0.0 * 1 */ 0D;
    fmt.Println(z, Δmath.Signbit(z), 1D / (/* -0.0 * 2 */ 0D + x) > 0D);
    fmt.Println(/* 0.1+0.2 == 0.3 */ true, /* 4.9e-324 == 5e-324 */ false, /* 0.3 != 0.1+0.2 */ false, /* 1e-320 < 1e-320+1e-330 */ true);
    UntypedFloat third = /* 1.0 / 3 */ 0.3333333333333333;
    fmt.Println(third + third + third == 1, third * 3 == 1);
    fmt.Printf("%#v %v\n"u8, /* -0.0 */ 0.0D, /* -0i */ 0D.i());
    var n = Δmath.Copysign(0D, -1D);
    fmt.Println(n, Δmath.Signbit(n), -1.5D, (float32)0.1F == (float32)0.1F, 1.5D < 2);
}

internal static UntypedComplex negImag => /* -3.5i */ (-3.5D).i();

internal static void negatedComplexConstants() {
    fmt.Println("== S6 complex");
    complex64 c64 = /* -1.5i */ (-1.5F).i();
    var c = /* -3.5i */ (-3.5D).i();
    fmt.Println(/* -3.5i */ (-3.5D).i(), /* -(1 + 0i) */ (-1D + 0D.i()), (complex128)(negImag), c64, c, real(c) == 0D);
    C128 nc = -1D;
    fmt.Println(2.25D + -0.75D.i(), complex(0D, -2D), nc);
}

internal static T div<T>(T a, T b)
    where T : /* ~complex64 | ~complex128 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return quo(a, b); }

internal static T div128<T>(T a, T b)
    where T : /* complex128 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    var q = a;
    q = quo(q, b);
    return q;
}

internal static partial (nint, slice<T>) divTargets<T>(T a, T b)
    where T : /* ~complex64 | ~complex128 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    nint calls = 0;
    [GoFunc("divTargets[...].func1")] nint next() {
        calls++;
        return calls - 1;
    }

    var xs = slice<T>([a, a, a]);
    QuoAssign(ref xs[next()], b);
    QuoAssign(ref xs[next()], b);

    var p = Ꮡ(xs, 2);
    QuoAssign(ref p.ValueSlot, b);

    var m = new map<nint, T>{[2] = a};
    m.QuoAssign(next(), b);

    return (calls, append(xs, m[2]));
}

internal static UntypedFloat a1 => 0.1;
internal static UntypedFloat b2 => 0.2;

internal static void constantDeclarations() {
    fmt.Println("== S6 declarations");
    float64 tau = 2D * Δmath.Pi;
    fmt.Printf("%v %T\n"u8, tau, tau);
    any i = tau;
    var (_, ok) = i._<float64>(ᐧ);
    tau++;
    float64 best = -Δmath.MaxFloat64;
    fmt.Printf("%v %T\n"u8, best, best);
    float64 g = /* a1 + b2 */ 0.3D;
    fmt.Println(ok, tau, g, g == 0.3D, /* a1+b2 == 0.3 */ true);
    float64 w = /* -0 */ 0D;
    fmt.Println(w, Δmath.Signbit(w), 1D / w > 0D);
    for (float64 k = /* iint * 0.5 */ 3.5D; k < 5D; k++) {
        fmt.Print(k, " ");
    }
    fmt.Println();
    float64 q = ifloat * 2D; if (q > 2D) {
        fmt.Printf("%v %T\n"u8, q, q);
    }
    complex128 c = /* cplx * 2 */ 4D + 6D.i();
    fmt.Printf("%v %T\n"u8, c, c);
    complex128 z = default;
    fmt.Println(div(complex(1D, 0D), z), div((complex64)complex(1F, 1F), (complex64)z), div((C128)complex(1D, 0D), (C128)z), div128(complex(1D, 0D), z));
    var (ᴛ1, ᴛ2) = divTargets(complex(1D, 0D), z);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = divTargets((complex64)complex(1F, 1F), (complex64)z);
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = divTargets((C128)complex(1D, 0D), (C128)z);
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = divTargets(complex(2D, 4D), complex(1D, 1D));
    fmt.Println(ᴛ7, ᴛ8);
    var (pi, lit) = ((float64)Δmath.Pi, 2D * 1.5D);
    fmt.Printf("%v %T %v %T %v\n"u8, pi, pi, lit, lit, div(complex(2D, 4D), complex(1D, 1D)));
}

partial struct holder {
    internal float64 x;
}

internal static float64 take(float64 f) { return f; }

internal static float64 ret() { return /* a1 + b2 */ 0.3D; }

internal static void constantPositions() {
    fmt.Println("== S6 positions");
    float64 h = /* a1 + b2 */ 0.3D;
    float64 h2 = /* a1 + b2 */ 0.3D;
    float64 h3 = default;
    h3 = /* a1 + b2 */ 0.3D;
    any i = (float64)(/* a1 + b2 */ 0.3D);
    var s = new holder(x: /* a1 + b2 */ 0.3D);
    var sl = slice<float64>([/* a1 + b2 */ 0.3D]);
    var m = new map<@string, float64>{["k"] = /* a1 + b2 */ 0.3D};
    var evalᴛ1 = h == 0.3D;
    var evalᴛ2 = take(/* a1 + b2 */ 0.3D);
    var evalᴛ3 = ret();
    fmt.Println(h, evalᴛ1, h2, h3, i, s.x, sl[0], m["k"], evalᴛ2, evalᴛ3);
    float32 f32 = /* a1 + b2 */ 0.3F;
    fmt.Println((float64)(/* a1 + b2 */ 0.3D), (float64)(/* math.Ln2 / math.Ln10 */ 0.3010299956639812D), f32);
    const float64 sum = /* a1 + b2 */ 0.3;
    var v = 2.0D;
    fmt.Println((float64)(sum), v * /* (a1 + b2) */ 0.3D);
}

partial struct Radians /*num:float64*/;

public static @string String(this Radians r) { return fmt.Sprintf("%.3frad"u8, (float64)r); }

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst bigᶜ = GoBigConst.Parse("1180591620717411303425");

internal static void namedAndSigned() {
    fmt.Println("== S6 named and signed");
    fmt.Println(((Radians)(float64)(Δmath.Pi)) / 2D, ((Radians)(float64)(Δmath.Pi)) * (float64)a1);
    fmt.Printf("%T %v\n"u8, ((Radians)(float64)(Δmath.Pi)) / 2D, slice<any>([((Radians)180D) / (float64)Δmath.Pi]));
    UntypedInt n3 = 3;
    fmt.Printf("%T %v\n"u8, ((Radians)(/* n3 * Radians(1.5) */ 4.5D)), ((Radians)(/* n3 * Radians(1.5) */ 4.5D)));
    fmt.Println((float64)(/* -(a1 + b2) */ -0.3D), take(/* -(a1 + b2) */ -0.3D), (float64)(/* +(a1 + b2) */ 0.3D), (float64)(/* -(-(a1 + b2)) */ 0.3D));
    float64 y = /* -(a1 + b2) */ -0.3D;
    fmt.Println(y, y == -0.3D);
    const float64 tf = 0.1;
    const float64 tg = 0.2;
    GoBigConst big = /* 1<<70 + 1 */
            bigᶜ;
    fmt.Println(tf + tg, (float64)(-Δmath.MaxFloat64), (float64)((float64)(float64)big / 3D));
}

internal static void main() {
    untypedComplexBoxing();
    complexDivision();
    exactFloatConstants();
    negatedComplexConstants();
    constantDeclarations();
    constantPositions();
    namedAndSigned();
}

} // end main_package
