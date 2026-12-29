namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static UntypedComplex magic => /* 1 + 2i */ 1D + 2D.i();
internal static UntypedFloat half => 0.5;
internal static UntypedComplex other => /* complex(1, 2) */ 1D + 2D.i();
internal static UntypedInt n => 2;
internal static readonly GoBigConst big = /* 1 << 70 */
    GoBigConst.Parse("1180591620717411303424");

partial struct C /*num:complex128*/;
partial struct C6 /*num:complex64*/;
partial struct S {
    internal complex128 z;
}

internal static C get() { return 3D; }

internal static void main() { GoFrame ᒐ = default; try {
    var x = complex(1D, 2D);
    complex64 y = 2F;
    C c = 0.5D;
    C6 d = 2F;
    fmt.Println(x == (complex128)half, (complex128)half == x, x != (complex128)n, y == (complex64)half, y == (complex64)n, c == (C)half, c == (C)n, d == (C6)n, (C6)n != d, c == 1D, d == 0.5F);
    fmt.Println(x * (complex128)half, x + (complex128)n, quo((complex128)n, x), y * (complex64)half, y - (complex64)n, c * (C)half, c + (C)n, d / (C6)n, (C6)half * d, c + 1D, 2F * d, x * (complex128)big, c * (C)(complex128)big);
    fmt.Println(x == (complex128)(/* magic * magic */ -3D + 4D.i()), x * (complex128)(/* magic + 1 */ 2D + 2D.i()), c == (C)(/* magic * 2 */ 2D + 4D.i()), c * (C)(/* magic + n */ 3D + 2D.i()), get() == 3D, get() * (C)2D.i());
    x += (complex128)half;
    x -= (complex128)n;
    c += (C)n;
    c *= (C)half;
    d -= 1F;
    var s = Ꮡ(new S(magic));
    s.z += (complex128)magic;
    s.z *= (complex128)half;
    var a = slice<C>([magic, 2D]);
    a[0] += (C)magic;
    a[1] /= (C)2D.i();
    var m = new map<@string, C6>{["k"] = 1F.i()};
    m["k"] *= (C6)magic;
    m["q"] += (C6)magic;
    fmt.Println(x, c, d, s.z, a, m["k"], m["q"]);
    switch (c) {
    case var ᴛ when ᴛ == (C)magic || ᴛ == (C)half: {
        fmt.Println("magic or half");
        break;
    }
    case var ᴛ when ᴛ == (C)(1D.i()): {
        fmt.Println("i");
        break;
    }
    case var ᴛ when ᴛ == (C)(1.25D): {
        fmt.Println("yes");
        break;
    }}

    {
        var z = s.z;
        switch (ᐧ) {
        case {} when z == (complex128)magic: {
            fmt.Println("same");
            break;
        }}
    }

    var exprᴛ2 = get();
    var matchᴛ1 = false;
    if (exprᴛ2 == (C)magic) {
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && exprᴛ2 == (C)(3D)) { matchᴛ1 = true;
        fmt.Println("three");
    }

    switch (magic) {
    case var ᴛ when ᴛ == other: {
        fmt.Println("other");
        break;
    }}

    C typed = /* 2i */ 2D.i();
    fmt.Println(c == typed, typed * c, (C)(/* typed + magic */ 1D + 4D.i()), x == (complex128)typed, (complex128)complex((float64)(half), (float64)(n)) == x);
    c = -magic;
    x = -x + (complex128)magic;
    fmt.Println(c == (C)(-magic), x, c - (C)(-magic), real(c) * (float64)half);
    float64 f = 2D;
    fmt.Println(complex(f, half) * (complex128)magic == (complex128)magic, x == 0D, c != 0D);
    defer([GoFunc("main.func1")] (C z) => {
        fmt.Println(z == (C)magic);
    }, (C)(magic), ref ᒐ);
    c++;
    fmt.Println(c);
    zeroParts();
    negated(1D + 2D.i(), 1F + 2F.i(), 1D + 2D.i());
    converted(1D + 2D.i(), 1D + 2D.i());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static complex128 typedHalf => /* 0.5 */ 0.5D + 0D.i();
internal static complex64 narrowHalf => /* 0.5 */ 0.5F + 0F.i();
internal static C ownHalf => /* 0.5 */ 0.5D + 0D.i();

internal static void negated(complex128 z, complex64 w, C c) {
    fmt.Println(/* -typedHalf */ (-0.5D + 0D.i()) * z, z * /* -typedHalf */ (-0.5D + 0D.i()), quo(z, /* -typedHalf */ (-0.5D + 0D.i())), z - /* -typedHalf */ (-0.5D + 0D.i()), /* -typedHalf */ (-0.5D + 0D.i()) * z * /* -typedHalf */ (-0.5D + 0D.i()), z == /* -typedHalf */ (-0.5D + 0D.i()) * z);
    fmt.Println(/* -complex128(0.5) */ (-0.5D + 0D.i()) * z, /* -complex(0.5, 0) */ (-0.5D + 0D.i()) * z, (complex128)(/* -(1 + 0i) */ -1D) * z, /* -2i */ (-2D).i() * z, /* - -typedHalf */ (0.5D + 0D.i()) * z);
    fmt.Println(/* -narrowHalf */ (-0.5F + 0F.i()) * w, w - /* -narrowHalf */ (-0.5F + 0F.i()), /* -ownHalf */ (C)(-0.5D + 0D.i()) * c, c - /* -ownHalf */ (C)(-0.5D + 0D.i()), /* -C(2i) */ (C)((-2D).i()) * c);
    any own = /* -C(0.5) */ (C)(-0.5D + 0D.i());
    fmt.Printf("%T %v %T %T\n"u8, own, own, /* -ownHalf */ (C)(-0.5D + 0D.i()), /* -C(2i) */ (C)((-2D).i()));

    var h = (complex64)0.75F;
    var list = slice<any>([(complex64)(/* complex64(max(narrowParts, 1)) */ 1.5F), (complex128)(-1.5D), (C)1.5D, h]);
    complex64 slot = 2F;
    foreach (var (_, x) in range(list)) {
        fmt.Printf("%T %v "u8, x, x);
    }
    fmt.Println(slot, z * (complex128)1.5D);
}

internal const uint8 count = 9;
internal static UntypedFloat tenth => 0.1;

internal static void converted(complex128 z, C c) {
    fmt.Println((complex128)(/* complex128(count) */ 9D), (complex128)(/* complex128(count) */ 9D) * z, /* float32(complex64(0.5)) */ 0.5F, (int8)((int8)(/* int8(complex128(count)) */ 9L) + 1), (C)(/* C(count) */ 9D) - c);
    foreach (var (_, x) in range(slice<any>([(C)(/* C(n) * 2i */ 4D.i()), (C)(1D.i()), (C)(/* C(count) */ 9D), (C6)(/* C6(count) */ 9F), (uint8)10]))) {
        fmt.Printf("%T %v "u8, x, x);
    }
    fmt.Println();
    fmt.Println(c * (C)complex(2D, 1D), c == (C)complex((float64)(half), (float64)(n)), z - (complex128)(/* -(0.1 * 0.1) */ -0.01D), z + (complex128)(/* tenth * 3 */ 0.3D), z * ((complex128)(/* tenth + 0.2 */ 0.3D)), (complex64)z + (complex64)(/* tenth * 3 */ 0.3F));
    c *= (C)complex(2D, 1D);
    fmt.Println(c, quo(z, ((complex128)(/* -2 * (n / 3) */ 0D))), (complex64)z - (complex64)(/* +(2i) */ 2F.i()));
}

internal const float32 narrowParts = 1.5f;

internal static void zeroParts() {
    foreach (var (_, z) in range(slice<complex128>([complex(-2.5D, Δmath.Copysign(0D, -1D)), 1D, /* -1i */ (-1D).i(), complex(Δmath.Inf(1), 1D)]))) {
        fmt.Println(z * (complex128)3D, (complex128)(-2D) * z, z + (complex128)3D, (complex128)1D + z, z - 3D, (complex128)3D - z, quo(z, 2D), quo(2D, z), z * (complex128)(1D + n), z * (complex128)n);
        var (w, a) = (z, slice<complex128>([z]));
        w *= (complex128)2D;
        w += (complex128)1D;
        a[0] *= (complex128)1.5D;
        a[0] -= 1D;
        var (c, x) = ((C)z, (complex64)z);
        fmt.Println(w, a[0], c * 3D, 3D - c, c + 1D, x * 3F, 3F - x, x + 1F);
    }
}

} // end main_package
