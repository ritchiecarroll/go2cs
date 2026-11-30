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
    fmt.Println(3D + 1D.i(), 2.2D + -0.4D.i(), 1D + 0D.i());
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
    fmt.Println(/* third+third+third == 1 */ true, /* third*3 == 1 */ true);
    fmt.Printf("%#v %v\n"u8, /* -0.0 */ 0.0D, /* -0i */ 0D.i());
    var n = Δmath.Copysign(0D, -1D);
    fmt.Println(n, Δmath.Signbit(n), -1.5D, (float32)0.1F == (float32)0.1F, 1.5D < 2);
}

internal static UntypedComplex negImag => /* -3.5i */ (-3.5D).i();

internal static void negatedComplexConstants() {
    fmt.Println("== S6 complex");
    complex64 c64 = /* -1.5i */ (-1.5F).i();
    var c = /* -3.5i */ (-3.5D).i();
    fmt.Println(/* -3.5i */ (-3.5D).i(), /* -(1 + 0i) */ -1D + 0D.i(), (complex128)(negImag), c64, c, real(c) == 0D);
    C128 nc = -1D;
    fmt.Println(2.25D + -0.75D.i(), complex(0D, -2D), nc);
}

internal static void main() {
    untypedComplexBoxing();
    complexDivision();
    exactFloatConstants();
    negatedComplexConstants();
}

} // end main_package
