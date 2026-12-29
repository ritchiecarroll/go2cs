namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static void main() {
    var q = slice<float64>([0D, /* 1 - .999 */ 0.001D, /* 1 - .99 */ 0.01D, /* 1 - .95 */ 0.05D]);
    var x = /* 0.1 + 0.2 */ 0.3D;
    var y = 1.5D * 2.0D;
    var z = 7 / 2 + .5D;
    float32 f = 0.1F + 0.2F;
    var w = /* (1 - .999) * 1000 */ 1D;
    fmt.Println(q, x, y, z, f, w);
    fmt.Println(q[1] == 0.001D, x == 0.3D, w == 1D, y == 3D, z == 3.5D);

    float32 s1 = /* 0.1 * (1 << 3) * 0.3 */ 0.24F;
    var s2 = (float32)(/* 1 + 1.0/(1<<24) + 1.0/(1<<60) */ 1.0000001F);
    float32 r = /* 0.1 * (17 % 9) * 0.3 */ 0.24F;
    float32 a = /* 0.1 * (12 &^ 4) * 0.3 */ 0.24F;
    var d = /* 0.1 * (6 >> 1) */ 0.3D;
    var k = 1.5D * (1 << 3);
    float32 c = 1.0F / (1 << 24);
    fmt.Println(s1, s2, r, a, d, k, c);

    zeroSigns();
    wholeNumbers();
}

internal static UntypedFloat tiny => -1e-60;
internal const float64 tinyTyped = -1e-60;
internal const float32 zeroTyped = 0f;
internal static degrees minusTwo => -2f;
internal static UntypedFloat exactQuarts => 0.25;

partial struct degrees /*num:float32*/;

partial struct point {
    internal float32 x, y;
}

internal static float32 rounded() { return /* tiny */ 0F; }

internal static void zeroSigns() {
    var (product, quotient) = (/* float32(0) * -1.5 */ 0F, /* float64(0) / -2 */ 0D);
    var named = /* zeroTyped * -3 */ 0F;
    fmt.Println(product, quotient, named, Δmath.Signbit(quotient));
    fmt.Println(/* float32(tinyTyped) */ 0F, /* float32(tiny) */ 0F, rounded(), new point(/* tiny */ 0F, /* -1e-60 */ 1e-60F), /* float32(1e-30) * float32(-1e-30) */ 0F);

    any held = ((degrees)(/* degrees(0) * minusTwo */ 0F));
    float32 slot = /* tiny */ 0F;
    fmt.Printf("%T %v %v %v\n"u8, held, held, slot, (complex64)complex(/* tiny */ 0F, /* tiny */ 0F));

    var zero = (float32)0F;
    fmt.Println(zero * -1.5F, zero / -2F, /* float32(tinyTyped * float64(exactQuarts)) */ 0F, -zero);
}

internal static void wholeNumbers() {
    float32 sum = /* 16777217 - 7 */ 1.677721e+07F;
    var quotient = (float32)3F;
    quotient /= /* -7 + 16777217 */ 1.677721e+07F;
    fmt.Println(sum, quotient, sum == /* 16777217 - 7 */ 1.677721e+07F, slice<float32>([/* 16777217 * 3 */ 5.0331652e+07F, /* 1<<24 + 1 - 7 */ 1.677721e+07F]));

    var parts = (complex64)complex(/* 16777217 - 7 */ 1.677721e+07F, /* 5 - 16777217 */ -1.6777212e+07F);
    complex64 slot = complex(/* 16777217 - 7 */ 1.677721e+07F, /* 5 - 16777217 */ -1.6777212e+07F);
    fmt.Println(parts, slot);

    float32 half = (float32)(7 / 2);
    float64 wide = (float64)(16777217D - 7D);
    half += 1024F - 1F;
    fmt.Println(half, wide);
}

} // end main_package
