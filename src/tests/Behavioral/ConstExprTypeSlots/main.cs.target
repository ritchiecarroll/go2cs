namespace go;

using errors = errors_package;
using fmt = fmt_package;
using os = os_package;
using Δio = io_package;
using ꓸꓸꓸuint8 = variadic<uint8>;

partial class main_package {

partial struct Name /*@string*/;

partial struct Small /*num:uint8*/;

partial struct S8 /*num:int8*/;

internal const byte bb = 200;
internal static readonly Name nm = "nm"u8;
internal static readonly @string us = "u"u8;
internal const uint8 u8 = 3;
internal const int8 i8 = -3;
internal static Small sm => 7;
internal const float32 f32 = 1.5f;

partial struct Box<T> {
    internal T v;
}

public static void Set<T>(this ref Box<T> b, T v) { global::go.golib.GoValueAssign.CopyInto(ref b.v, v); }

internal static @string gen<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %v"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static @string genv<T>(params variadic<T> vsʗp) {
    var vs = vsʗp.slice();

    return fmt.Sprintf("%T %v"u8, (vs[0].ΔCopy()).OrTypedNilOf(), vs);
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static void show(@string tag, any v) { fmt.Printf("%s %T %v\n"u8, tag, v, v); }

internal static @string takeName(Name n) { return (@string)n; }

internal static nint takeU8(params ꓸꓸꓸuint8 vsʗp) {
    var vs = vsʗp.sslice();

    return len(vs);
}

internal static (any, error) two() { return ((uint8)(u8 + 1), default); }

internal static any /*r*/ rec(Action f) { any r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("rec.func1")] () => {
        r = recover();
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static void main() {
    narrowIntegers();
    namedStrings();
    moreSlots();
}

internal static void narrowIntegers() {
    show("a1", (any)((uint8)((uint8)3 + 1)));
    fmt.Println("a2", gen((uint16)((uint16)1 + 1)));
    show("a3", rec([GoFunc("narrowIntegers.func1")] () => {
        throw panic((byte)(bb + 1));
    }));
    show("a4", (any)(nm + "x"u8));
    show("a5", (uint8)(u8 + 1));
    show("a6", (uint8)(u8 * 2));
    any i = (int8)(((int8)1 << 3));
    show("a7", i);
    show("a8", (uint8)((uint8)250 + 5));
    show("a9", f32 + 1F);
    show("a10", (int16)(-(int16)5));
    show("a11", unchecked((uint8)(~(uint8)1)));
    show("a12", (int64)1 + 2);
    show("a13", (nuint)1 + 2);
    show("a14", (uintptr)4 * 2);
    show("a15", (rune)'a' + 1);
    show("a16", (byte)((byte)'a' + 1));
    show("a17", sm + 1);
    show("a18", sm << 1);
    show("a19", (byte)(bb - u8));
    show("a20", (uint32)1 << 31);
    show("a21", (int32)7 / 2);
    show("a22", (uint16)((uint16)7 % 4));
    show("a23", (uint8)(u8 & 1));
    show("a24", (uint8)(u8 | 8));
    show("a25", (uint8)(u8 ^ 1));
    show("a26", (uint8)(u8 & ~1));
    show("a27", (byte)((bb >> 1)));
    show("a28", (float32)3F / 2F);
    show("a29", 3F + 0F.i());
    show("a30", nm + nm);
    fmt.Println("a31", gen((uint8)(u8 + 1)), gen(sm + 1), gen(nm + "y"u8));
    any e = (byte)(bb + 1);
    var (_, isByte) = e._<byte>(ᐧ);
    fmt.Println("a32", isByte);
    var m = new map<any, nint>{[(uint8)(u8 + 1)] = 1};
    fmt.Println("a33", m[(uint8)4], m[(int32)4]);
    var s = slice<any>([(uint8)(u8 + 1), (byte)(bb + 1), sm + 1]);
    fmt.Printf("a34 %T %T %T\n"u8, s[0], s[1], s[2]);
    fmt.Printf("a35 %T %v\n"u8, (uint8)(u8 + 1), (uint8)(u8 + 1));
    var x = (uint8)(u8 + 1);
    show("a36", x);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string nmiˢ = "nmi"u8;
private static readonly @string nmQˢ = "nm\nq"u8;

internal partial struct namedStrings_holder /*dyn*/ {
    internal Name f;
}

internal static void namedStrings() {
    show("e1", nm + "x"u8 + "y"u8);
    show("e2", "x"u8 + nm);
    show("e3", ((Name)(@string)"a") + "b"u8);
    Name ln = "l"u8;
    show("e4", ln + "x"u8);
    show("e5", nm + ((Name)us));
    Name n = (Name)(@string)"n";
    show("e6", nm + "x"u8 + n);
    fmt.Println("e7", nm + "x"u8 == n, n == nm + "x"u8, takeName(nm + "x"u8), (@string)(nm + "x"u8), len(nm + "x"u8), slice<byte>((@string)(nm + "x"u8)));
    var mk = new map<Name, nint>{[nm + "x"u8] = 1};
    fmt.Println("e8", mk[nm + "x"u8], mk);
    switch (ᐧ) {
    case {} when n == (Name)(nm + "x"u8): {
        fmt.Println("e9 hit");
        break;
    }
    default: {
        fmt.Println("e9 miss");
        break;
    }}

    fmt.Println("e10", gen(nm + "g"u8 + "h"u8));
    var sl = slice<any>([nm + "x"u8, (@string)("p" + "q"), nm]);
    fmt.Printf("e11 %T %T %T\n"u8, sl[0], sl[1], sl[2]);
    fmt.Println("e12", fmt.Sprint(nm + "x"u8), fmt.Sprintf("%v|%T"u8, nm + "x"u8, nm + "x"u8), errors.New((@string)(nm + "e"u8)));
    any ia = nm + "i"u8;
    var (_, isName) = ia._<Name>(ᐧ);
    fmt.Println("e13", isName, AreEqual(ia, ((any)((Name)(@string)nmiˢ))), AreEqual(ia, nm + "i"u8));
    fmt.Printf("e14 %T %q\n"u8, (any)(nm + ((Name)"""

r
"""u8.Raw())), nm + ((Name)"""

r
"""u8.Raw()));
    fmt.Printf("e15 %T %d %q\n"u8, (any)(nm + ((Name)((@string)(new byte[]{0xff})))), len(nm + ((Name)((@string)(new byte[]{0xff})))), gen(nm + ((Name)"""

g
"""u8.Raw())));
    ref var h = ref heap<namedStrings_holder>(new namedStrings_holder(f: (@string)"h"), out var Ꮡh);
    h.f += ((Name)"""

a
"""u8.Raw());
    var arr = slice<Name>([(@string)"e"]);
    arr[0] += ((Name)"""

b
"""u8.Raw());
    var mp = new map<@string, Name>{["k"] = (@string)"m"};
    mp["k"] += ((Name)"""

c
"""u8.Raw());
    var p = Ꮡh.Ꮡf;
    p.Value += ((Name)"""

d
"""u8.Raw());
    fmt.Printf("e16 %q %q %q %q\n"u8, h.f, arr[0], mp["k"], p.Value);
    any ir = nm + ((Name)"""

i
"""u8.Raw());
    var (_, isRawName) = ir._<Name>(ᐧ);
    fmt.Println("e17", isRawName, len(nm + ((Name)"""

x
"""u8.Raw()) + "y"u8), nm + ((Name)"""

q
"""u8.Raw()) == ((Name)(@string)nmQˢ));
}

internal partial struct moreSlots_pt /*dyn*/ {
    internal any a;
    internal slice<any> b;
}

internal static void moreSlots() {
    var (a, b) = ((uint8)(u8 + 1), (int8)(i8 - 1));
    show("f1", a);
    show("f2", b);
    fmt.Println("f3", takeU8((uint8)(u8 + 1), bb - 1), genv((uint8)(u8 + 1), (uint8)(u8 + 2)), gen(id((uint8)(u8 + 1))));
    Box<any> bx = default;
    bx.Set((uint8)(u8 + 1));
    show("f4", bx.v);
    Box<uint8> b8 = default;
    b8.Set((uint8)(u8 + 1));
    show("f5", b8.v);
    var (r, _) = two();
    show("f6", r);
    var arr = new golib.SparseArray<any>{[u8 + 1] = (@string)"x"}.array(5);
    fmt.Println("f7", len(arr));
    foreach (var i in range<uint8>(u8 + 1)) {
        if (i == 3) {
            show("f8", i);
        }
    }
    fmt.Fprintln(new os.FileжWriter(os.Stdout), "f9", (uint8)(u8 + 1), (int8)(i8 * 2));
    var fn = show;
    fn("f11", (uint8)(u8 + 1));
    map<@string, slice<any>> nested = new map<@string, slice<any>>{["k"] = [(uint8)(u8 + 1), (int8)(i8 - 1)]};
    fmt.Printf("f12 %T %T\n"u8, nested["k"][0], nested["k"][1]);
    var p = new moreSlots_pt(a: (int8)(i8 + 1), b: [(byte)(bb + 1)]);
    fmt.Printf("f13 %T %T\n"u8, p.a, p.b[0]);
    uint8 x8 = 4;
    fmt.Println("f14", x8 == u8 + 1, AreEqual(((any)x8), ((any)((uint8)(u8 + 1)))), (uint8)(x8 + (u8 + 1)), (uint8)(x8 << (int)(u8 + 1)), slice<nint>([1, 2, 3, 4, 5])[u8 + 1]);
    Small sx = sm + 1;
    show("f15", sx);
    show("f16", ((S8)i8) + 1);
    show("f17", (uint8)((uint8)1 << 3 | u8));
    show("f18", (uint8)(unchecked((uint8)(~u8)) & 0xf));
    show("f19", u8 + 1 > 3);
    ж<any> pe = @new<any>();
    pe.ValueSlot = (int8)(-i8);
    show("f20", pe.ValueSlot);
}

} // end main_package
