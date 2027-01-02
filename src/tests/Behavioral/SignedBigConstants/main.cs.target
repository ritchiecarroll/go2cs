namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct deg /*num:float64*/;
partial struct cel /*num:nint*/;

internal static UntypedFloat f => 0.25;
internal static UntypedInt i => 3;
internal static UntypedComplex c => /* 1 + 2i */ 1D + 2D.i();
internal static readonly GoBigConst b = /* 1 << 70 */
    GoBigConst.Parse("1180591620717411303424");
internal static UntypedInt r => /* 'a' */ 97;
internal static readonly GoBigConst odd = /* 1<<70 + 1<<18 - 1 */
    GoBigConst.Parse("1180591620717411565567");

internal static void show(float64 x, nint y) { fmt.Println(x, y); }

internal static void signs() {
    float64 a = +f;
    float32 d = +f;
    deg g = +f;
    nint n = +i;
    cel h = +i;
    uint8 u = +i;
    complex128 z = +c;
    float64 big = /* -b */ -1.1805916207174113e+21D;
    float64 big2 = /* +b */ 1.1805916207174113e+21D;
    float64 x = +f;
    nint y = +i;
    rune w = +r;
    fmt.Println(a, d, g, n, h, u, z, big, big2, x, y, w);
    show(+f, +i);
    float32 bf = /* -b */ -1.1805916e+21F;
    deg bg = /* -b */ -1.1805916207174113e+21D;
    complex128 bc = /* -b */ -1.1805916207174113e+21D;
    complex64 bs = /* +(b) */ 1.1805916e+21F;
    fmt.Println(bf, bg, bc, bs, a - /* -b */ -1.1805916207174113e+21D, (float64)(/* -b */ -1.1805916207174113e+21D), (complex128)(/* +b */ 1.1805916207174113e+21D), slice<float64>([/* -b */ -1.1805916207174113e+21D, (float64)b]), /* -b */ -1.1805916207174113e+21D < a);
    float64 near = /* odd */ 1.1805916207174116e+21D;
    fmt.Println(near == 1180591620717411565568D, near, (float64)/* odd */ 1.1805916207174116e+21D, (nint)(/* odd / (1 << 60) */ 1024L), /* odd * 1.0 */ 1.1805916207174116e+21D == near);
    fmt.Println((float64)(+f), (nint)(+i), (complex128)(+c), (float64)(-f), (nint)(-i), (complex128)(-c), (float64)(+f * 2D), a * /* +f */ 0.25D, n * (nint)(+i), /* +f */ 0.25D + a, slice<float64>([+f]), slice<nint>([+i, -i]), /* +f */ 0.25D, (nint)(+i), a == /* +f */ 0.25D, n > (nint)(+i));
}

internal static UntypedInt first => /* 'x' */ 120;
internal static readonly GoBigConst avo = /* 602214076000000000000001 */
    GoBigConst.Parse("602214076000000000000001");
internal static readonly GoBigConst big3 = /* 1<<70 + 3<<17 */
    GoBigConst.Parse("1180591620717411696640");

internal static void declared() {
    rune a = +r;
    rune b = -r;
    rune c = ~r;
    rune d = r + 1;
    rune e = r - (rune)'b';
    rune f = r * 2;
    nint g = -i;
    nint h = ~i;
    rune j = (r);
    rune k = (-r);
    rune l = -r;
    nint m = +i;
    rune n = -r;
    rune o = +r;
    rune p = -r, q = (rune)((rune)r | 1);
    fmt.Println(a, b, c, d, e, f, g, h, j, k, l, m, n, o, p, q);
    fmt.Printf("%T %T %T %T %T %T %T %T %T %T %T %T %T %T %T %T\n"u8, a, b, c, d, e, f, g, h, j, k, l, m, n, o, p, q);
    fmt.Println((int32)(-r), (int32)(+r), (int32)(~r), (int32)(r + 1), slice<any>([(int32)(-r), (nint)(+i), (int32)((rune)(r << 1)), (nint)(i << 2), (int32)(r % 7)]));
    fmt.Println((@string)(rune)(-(-r)), (float64)(float64)avo, (float32)/* avo */ 6.0221406e+23F, (float64)/* big3 */ 1.1805916207174118e+21D, (complex128)(complex128)avo, (float64)(/* avo / 1e23 */ 6.02214076D), (float64)(/* avo * 1.0 */ 6.02214076e+23D), (float64)(/* 2.0 * avo */ 1.204428152e+24D));
    float64 x = (float64)avo;
    x += (float64)avo;
    x -= /* big3 */ 1.1805916207174118e+21D;
    fmt.Println(x, x < (float64)avo, x == (float64)avo, (float64)avo > x, slice<float64>([(float64)avo, /* big3 */ 1.1805916207174118e+21D]), new map<float64, nint>{[/* big3 */ 1.1805916207174118e+21D] = 1}, (float32)/* big3 */ 1.1805916e+21F, (complex64)(complex64)avo);
}

internal static void main() {
    signs();
    declared();
    rune next = first + 1;
    fmt.Println(next, (@string)next);
}

} // end main_package
