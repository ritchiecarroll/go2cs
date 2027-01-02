namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using time = time_package;
using ꓸꓸꓸcomplex128 = variadic<complex128>;

partial class main_package {

partial struct wave /*num:complex128*/;
partial struct small /*num:complex64*/;
partial struct level /*num:uint8*/;
partial struct ratio /*num:float32*/;

internal static UntypedFloat frac => 0.25;
internal static UntypedInt whole => 3;
internal static UntypedInt letter => /* 'a' */ 97;
internal static UntypedInt big => /* 1 << 40 */ 1099511627776;
internal static UntypedComplex square => /* 1i * 1i */ -1D + 0D.i();
internal static UntypedComplex plain => /* 3 + 0i */ 3D + 0D.i();
internal static UntypedComplex quarter => /* 0.25 + 0i */ 0.25D + 0D.i();
internal const float64 tf = 0.5;

partial struct sample {
    internal complex128 c;
    internal complex64 s;
    internal wave w;
    internal nint n;
    internal float32 f;
}

internal static complex128 global = (complex128)frac;
internal static nint globalN = /* square */ (-1);
internal static float64 globalF = /* quarter */ 0.25D;

internal static complex128 echo(complex128 c) { return c; }
internal static complex64 echo64(complex64 c) { return c; }
internal static nint echoN(nint n) { return n; }
internal static float64 echoF(float64 f) { return f; }

internal static complex128 all(params ꓸꓸꓸcomplex128 csʗp) {
    var cs = csʗp.sslice();

    return cs[0] + cs[len(cs) - 1];
}

internal static (complex128, wave, small) give() { return ((complex128)frac, Δmath.Pi, frac); }
internal static (nint, float32, level) giveReal() { return (/* square */ (-1), /* quarter */ 0.25F, /* plain */ 3); }

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst hugeᶜ = GoBigConst.Parse("1267650600228229401496703205376");

internal static void main() {
    ref var a = ref heap(new complex128(), out var Ꮡa);
    a = (complex128)frac;
    complex128 b = (complex128)Δmath.Pi;
    complex64 c = (complex64)frac;
    wave d = Δmath.E;
    small e = frac;
    complex128 f = whole;
    complex128 g = letter;
    complex64 h = big;
    complex128 i = (complex128)(-frac);
    complex128 j = /* frac * 2 */ 0.5D + 0D.i();
    complex128 k = ((complex128)Δmath.Pi);
    complex64 l = (complex64)(/* math.Pi / 2 */ 1.5707964F);
    fmt.Println(a, b, c, d, e, f, g, h, i, j, k, l);
    fmt.Println(global, globalN, globalF);

    a = (complex128)Δmath.Sqrt2;
    c = (complex64)Δmath.Sqrt2;
    d = frac;
    a += (complex128)frac;
    c *= (complex64)frac;
    fmt.Println(a, c, d);
    fmt.Println(echo((complex128)frac), echo((complex128)Δmath.Pi), echo64((complex64)Δmath.Pi), all((complex128)frac, 1D, (complex128)Δmath.Pi), echo(complex(frac, tf)));
    var (ᴛ1, ᴛ2, ᴛ3) = give();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    fmt.Println(new sample(c: (complex128)frac, s: (complex64)Δmath.Pi, w: frac, n: /* plain */ 3, f: /* quarter */ 0.25F), new sample((complex128)frac, (complex64)frac, frac, 3, 0.25F));
    fmt.Println(slice<complex128>([(complex128)frac, (complex128)Δmath.Pi]), new array<complex64>(2){[1] = (complex64)frac}, new map<complex128, complex64>{[(complex128)frac] = (complex64)Δmath.Pi}, new map<@string, wave>{["k"] = Δmath.Pi});
    fmt.Println((complex128)frac, (complex64)Δmath.Pi, (wave)frac, a == (complex128)frac, (complex128)frac != a, c == (complex64)Δmath.Pi, a + (complex128)frac, (complex128)frac * a, d - (wave)Δmath.Pi);
    var ch = new channel<complex128>(1);
    ch.ᐸꟷ((complex128)frac);
    var p = Ꮡa;
    p.Value = (complex128)Δmath.Pi;
    var evalᴛ1 = ᐸꟷ(ch);
    var evalᴛ2 = func([GoFunc("main.func1")] complex64 () => {
        return (complex64)frac;
    })();
    fmt.Println(evalᴛ1, a, evalᴛ2);
    switch (a) {
    case var ᴛ when ᴛ == (complex128)frac || ᴛ == (complex128)Δmath.Pi: {
        fmt.Println("pi");
        break;
    }}

    uint8 t = 3;
    nint n = -1;
    float64 o = 2.5D;
    float32 q = /* quarter */ 0.25F;
    level r = /* plain */ 3;
    ratio s = 1.5F;
    rune u = 97;
    nint v = 5;
    int64 w = /* plain * 2 */ 6;
    nint x = 1;
    var y = (float64)real(2D + 3D.i());
    nint z = (nint)(nint)(/* imag(2 + 3i) */ 3L);
    fmt.Println(t, n, o, q, r, s, u, v, w, x, y, z);
    n = /* plain */ 3;
    n += /* square */ (-1);
    o = -1D;
    o /= /* quarter */ 0.25D;
    fmt.Println(n, o, echoN(/* plain */ 3), echoN(-1), echoF(/* quarter */ 0.25D), echoF(-1D));
    var (ᴛ4, ᴛ5, ᴛ6) = giveReal();
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    fmt.Println(slice<nint>([/* plain */ 3, -1]), slice<float64>([/* quarter */ 0.25D, 2D]), new map<nint, float32>{[/* plain */ 3] = /* quarter */ 0.25F}, new nint[]{}.array(3), new golib.SparseArray<nint>{[/* plain */ 3] = 7}.slice());
    fmt.Println((nint)/* plain */ 3, (float64)/* quarter */ 0.25D, (uint8)(3), n == (nint)/* plain */ 3, o < /* quarter */ 0.25D, n + (nint)/* plain */ 3, n * (3), (nint)(1 << (int)(/* plain */ 3)), n << (int)(/* plain */ 3));
    var list = new slice<nint>(/* plain */ 3, 5);
    fmt.Println(len(list), list[1], list[..(int)(/* plain - 1 */ 2)]);
    switch (n) {
    case var ᴛ when ᴛ == 2: {
        fmt.Println("two");
        break;
    }
    case var ᴛ when ᴛ == (nint)/* plain */ 3: {
        fmt.Println("three");
        break;
    }}

    UntypedFloat tie = /* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000000596046448;
    UntypedFloat zero = 0.0;
    UntypedInt uns = /* 1<<63 + 1<<11 */ 9223372036854777856;
    GoBigConst huge = /* 1 << 100 */
            hugeᶜ;
    UntypedComplex exact = /* 1<<53 + 1 + 0i */ 9.007199254740992e+15D + 0D.i();
    UntypedComplex low = /* -7 + 0i */ -7D + 0D.i();
    complex64 once = /* tie */ 1.0000001F;
    complex128 neg = /* -zero */ 0D;
    complex128 past = uns;
    complex64 far = (complex64)huge;
    int64 i64 = unchecked((int64)(/* exact */ 9007199254740993L));
    uint64 u64 = unchecked((uint64)(9223372036854775808UL));
    uint32 u32 = unchecked((uint32)(4000000000L));
    uintptr up = unchecked((uintptr)(/* exact */ 9007199254740993L));
    level wide = 200;
    fmt.Println(once, (complex64)/* tie */ 1.0000001F, once == (complex64)/* tie */ 1.0000001F, neg, past, far, i64, u64, u32, up, wide, unchecked((nint)(/* exact */ 9007199254740993L)) + n, n - (nint)/* low */ (-7), (nint)/* low */ (-7), (nint)(/* -low */ 7) + n);
    fmt.Println((complex128)real((complex128)quarter), slice<complex128>([/* min(frac, 1) */ 0.25D, /* max(frac, math.Pi) */ 3.141592653589793D, imag(2D.i()), (complex128)(/* real(quarter) * 2 */ 0.5D), (complex128)(-Δmath.Pi)]));
    nint viaCall = 3;
    uint8 shifted = (uint8)(1 << (int)(2));
    any boxed = (int8)/* low */ (-7);
    fmt.Println(viaCall, shifted, boxed, (float32)/* low */ (-7F), (ratio)(float32)(/* quarter */ 0.25F), (time.Duration)(3000000000L), unchecked((time.Duration)(/* time.Second * plain */ 3000000000L)), (uint64)unchecked((uint64)(/* exact */ 9007199254740993L)));
    fmt.Println(real((complex128)quarter), imag((complex128)plain), real(-1D + 0D.i()), Δmath.Sqrt(4D), (complex128)(quarter), (complex128)(square), (complex128)(plain));
}

} // end main_package
