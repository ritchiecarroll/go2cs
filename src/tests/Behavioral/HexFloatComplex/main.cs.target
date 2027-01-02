namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct wave /*num:complex128*/;
partial struct small /*num:complex64*/;

partial struct sample {
    internal complex128 c;
    internal complex64 s;
    internal wave w;
}

internal static UntypedFloat half => 0.5;
internal static wave typed => /* 0x1p-3 */ 0.125D + 0D.i();
internal static small narrow => /* 0x1.8p1 */ 3F + 0F.i();
internal static UntypedComplex folded => /* 0x1p-2 + 1i */ 0.25D + 1D.i();

internal static complex128 global = 0.25D;

internal static complex128 echo(complex128 c) { return c; }

internal static @string classify(complex128 c) {
    switch (c) {
    case var ᴛ when ᴛ == 0.25D: {
        return "quarter";
    }
    case var ᴛ when ᴛ == -0.25D || ᴛ == 16D: {
        return "negative quarter or sixteen";
    }
    case var ᴛ when ᴛ == 0.25D + 1D.i(): {
        return "sum";
    }}

    return "other";
}

internal static (complex64, wave) give() { return (0.25F, -4D); }

internal static void main() {
    complex128 a = 0.25D;
    complex64 b = 0.25F;
    wave w = 1.5D;
    small s = 0.5F;
    fmt.Println(a, b, w, s, global);

    complex128 dot = 2D;
    complex64 dot64 = 100F;
    var dots = slice<complex128>([1D, -3D, 2D + 1D.i()]);
    fmt.Println(dot, dot64, dots, dot == 2D, dot * (complex128)3D, (wave)4D);

    var n = (complex128)(-0.25D);
    var sum = 0.25D + 1D.i();
    complex64 mixed = 0.25F + -2F.i();
    fmt.Println(n, sum, mixed, (float64)(half), typed, narrow, (complex128)(folded));

    fmt.Println(a == 0.25D, 0.25D == a, a != -0.25D, b == 0.25F, w == 1.5D, a + (complex128)0.25D, (complex128)2D * a, -a - 1D, w / 2D);
    fmt.Println(classify(0.25D), classify(-0.25D), classify(16D), classify(sum), classify(0D));
    fmt.Println(complex(0.25D, 2D), complex(a0(), 0.5D), real(a), (complex64)0.25F, (wave)8D);

    var v = new sample(c: 0.25D, s: 0.0625F, w: 32D);
    v.c += (complex128)0.25D;
    v.s = 0.03125F;
    v.w *= 0.5D;
    fmt.Println(v, echo(0.015625D), new sample(1D, (2F), 4D));

    var list = slice<complex128>([0.25D, 1D, 1D, 16D, 0.5D.i()]);
    list = append(list, (complex128)0.0078125D);
    var m = new map<complex128, complex64>{[0.25D] = 0.125F};
    m[0.125D] = 0.5F;
    fmt.Println(list, m[0.25D], m[0.125D], len(m), new array<wave>(2){[1] = 2D});
    var (ᴛ1, ᴛ2) = give();
    fmt.Println(ᴛ1, ᴛ2);

    any any1 = (complex128)0.25D;
    var ch = new channel<complex128>(1);
    ch.ᐸꟷ(0.001953125D);
    fmt.Println(AreEqual(any1, ((any)a)), ᐸꟷ(ch));
}

internal static float64 a0() { return 0.25D; }

} // end main_package
