namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static UntypedFloat tenth => 0.1;
internal static UntypedInt six => 6;

partial struct wide /*num:complex128*/;
partial struct narrow /*num:complex64*/;

internal static void bits(@string name, complex128 z) {
    fmt.Printf("%s %x %x\n"u8, name, Δmath.Float64bits(real(z)), Δmath.Float64bits(imag(z)));
}

internal static void bits64(@string name, complex64 z) {
    fmt.Printf("%s %x %x\n"u8, name, Δmath.Float32bits(real(z)), Δmath.Float32bits(imag(z)));
}

internal static void writtenParts() {
    bits("sum", complex(/* 0.1 + 0.2 */ 0.3D, /* 1 - .999 */ 0.001D));
    bits("bits", complex(/* 0.1 * (6 &^ 2) */ 0.4D, /* 0.1 * (6 | 1) */ 0.7D));
    bits("bit integers", complex((UntypedInt)(6 & ~2), (UntypedInt)(6 | 1)));
    bits("wide integers", complex((float64)(((1 << 24) + 1) << 0), (float64)((UntypedInt)(((1 << 24) + 1) | 2))));
    bits("complement", complex(~0x1FFFFFF, ~0x1FFFFFF));
    bits("one wide integer", complex((float64)(((1 << 24) + 1) << 0), 0D));
    bits("shift 40", complex((float64)1099511627777L, (float64)1099511627777L));
    bits("shift 63", complex(/* 1 << 63 */ 9.223372036854776e+18D, /* 1 << 63 */ 9.223372036854776e+18D));
    bits("small integers", complex(1 << 3, 7 / 2));
    bits("zeros", complex(/* 0.0 * -(1 << 3) */ 0D, /* 0.0 * -8 */ 0D));
    bits("negated", complex(/* -(0.1 + 0.2) */ -0.3D, /* +(0.1 + 0.2) */ 0.3D));
    bits("negated zero", complex(/* -(0.0 * 8) */ 0D, /* -0.0 */ 0D));
    bits("exact", complex(1.5D * 2D, 0.5D + (1 << 2)));
    bits("named", complex(/* tenth * 3 */ 0.3D, /* tenth + 0.2 */ 0.3D));
    bits("named exact", complex((float64)(tenth * 2D), (float64)(Δmath.Pi / 2D)));
    bits("named integer", complex(/* tenth * six */ 0.6D, /* six * 0.7 */ 4.2D));
    bits("calls", complex(/* min(0.1+0.2, 5) */ 0.3D, /* real(0.1+0.2i) * 3 */ 0.3D));
    bits("nested", complex(/* real(complex(0.1+0.2, 0)) */ 0.3D, 0D));
    bits("rune", complex(/* 'a' * 0.1 */ 9.7D, (rune)'a' + 1D));
    bits("part of an operation", 0.6D + 1.002D.i());

    float64 x = 3D;
    bits("beside a variable", complex(/* 0.1 + 0.2 */ 0.3D, x));
    complex64 a = complex(/* 0.1 * 8 * 0.3 */ 0.24F, 0F);
    bits64("complex64", a);
    complex64 b = complex((((1 << 24) + 1) << 0), /* 0.1 * (6 | 1) */ 0.7F);
    bits64("complex64 integers", b);
    complex64 c = complex(/* tenth * 3 */ 0.3F, (float32)(1.0F / (1 << 24) + 1F));
    bits64("complex64 named", c);
    bits64("complex64 conversion", (complex64)complex(/* 0.1 * 8 * 0.3 */ 0.24F, /* tenth * 8 * 0.3 */ 0.24F));
    wide w = complex(/* 0.1 + 0.2 */ 0.3D, (float64)((UntypedInt)(((1 << 24) + 1) | 2)));
    bits("defined", (complex128)w);
    wide wn = complex((float64)(Δmath.MaxFloat32 * 2D), (float64)(Δmath.MaxFloat32 * 2D));
    bits("defined named", (complex128)wn);
    narrow n = complex(/* 0.1 * 8 * 0.3 */ 0.24F, /* tenth * 3 */ 0.3F);
    bits64("defined narrow", (complex64)n);
    var z = complex(/* 0.1 + 0.2 */ 0.3D, /* 0.0 * -8 */ 0D);
    bits("short", z);
    fmt.Println(/* real(complex(0.1+0.2, 0)) == 0.3 */ true, /* complex(0.1+0.2, 0) == 0.3 */ true, (any)complex(/* 0.1 + 0.2 */ 0.3D, 1D));
    fmt.Println(slice<complex128>([complex(/* 0.1 + 0.2 */ 0.3D, 0D)]), new map<@string, complex64>{["k"] = complex(/* 0.1 * 8 * 0.3 */ 0.24F, 1F)});
}

} // end main_package
