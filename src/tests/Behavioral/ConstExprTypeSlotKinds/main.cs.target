namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct Name /*@string*/;

partial struct Small /*num:uint8*/;

partial struct Sh /*num:int16*/;

internal const byte bb = 200;
internal static readonly Name nm = "nm"u8;
internal const uint8 u8 = 3;
internal const int8 i8 = -3;
internal const uint16 u16 = 300;
internal static Small sm => 7;
internal static Sh sh => -9;

internal const uint8 c8 = /* u8 + 1 */ 4;
internal const uint8 c9 = /* 3 + 4 */ 7;

internal static uint8 pv = u8 + 1;
internal static any pa = (uint8)(u8 + 1);

partial struct holder {
    internal any v;
    internal uint8 w;
}

partial struct Box<T> {
    internal T v;
}

internal static @string gen<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %v"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static @string gen2<K, V>(K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    return fmt.Sprintf("%T %v %T %v"u8, (k.ΔCopy()).OrTypedNilOf(), (k).OrTypedNilOf(), (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf());
}

internal static void show(@string tag, any v) { fmt.Printf("%s %T %v\n"u8, tag, v, v); }

internal static any ret() { return (uint8)(u8 + 1); }

internal static (any, nint) ret2() { return ((int8)(i8 - 1), 2); }

internal static void vari(@string tag, params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    fmt.Print(tag);
    foreach (var (_, v) in range(vs)) {
        fmt.Printf(" %T %v"u8, v, v);
    }
    fmt.Println();
}

internal partial interface main_ia /*dyn*/ {
    @string String();
}

internal partial struct main_pair /*dyn*/ {
    internal any a, b;
}

internal static partial void main() { GoFrame ᒐ = default; try {
    Name n = (Name)(@string)"n";
    show("d1", (any)(n + "x"u8));
    show("d2", n + "x"u8);
    show("d3", n + n);
    fmt.Println("d4", gen(n + "y"u8));
    show("d5", ret());
    var (r, _) = ret2();
    show("d6", r);
    var ch = new channel<any>(1);
    ch.ᐸꟷ((uint16)(u16 + 1));
    show("d7", ᐸꟷ(ch));
    var h = new holder(v: (uint8)(u8 + 1), w: (uint8)(u8 + 1));
    show("d8", h.v);
    var h2 = new holder((uint8)(u8 * 3), (uint8)(u8 * 3));
    show("d9", h2.v);
    any e = (uint8)4;
    fmt.Println("d10", AreEqual(e, (uint8)(u8 + 1)), AreEqual((uint8)(u8 + 1), e), !AreEqual(e, (uint8)(u8 + 1)));
    switch (e) {
    case (uint8)(u8 + 1): {
        fmt.Println("d11 uint8 case");
        break;
    }
    default: {
        fmt.Println("d11 default");
        break;
    }}

    fmt.Println("d12", gen<uint8>((uint8)(u8 + 1)), gen2((uint8)(u8 + 1), (int8)(i8 - 1)));
    show("d13", c8);
    show("d14", c9);
    show("d15", pv);
    show("d16", pa);
    vari("d17", (uint8)(u8 + 1), (int8)(i8 - 1), (uint16)(u16 * 2), sm + 1, sh - 1);
    uint8 lv = u8 + 1;
    show("d18", lv);
    var bx = new Box<any>(v: (uint8)(u8 + 1));
    show("d19", bx.v);
    var sl = append(slice<any>([]), (any)((uint8)(u8 + 1)), (any)((int8)(i8 * 2)));
    fmt.Printf("d20 %T %T\n"u8, sl[0], sl[1]);
    fmt.Println("d21", fmt.Sprintf("%T"u8, (uint8)(u8 + 1)), fmt.Sprint((uint8)(u8 + 1)));
    var mm = new map<@string, any>{["k"] = (uint8)(u8 + 1)};
    show("d22", mm["k"]);
    mm["j"] = (int8)(i8 - 1);
    show("d23", mm["j"]);
    array<any> arr = new(2);
    arr[0] = (uint16)(u16 - 1);
    show("d24", arr[0]);
    [GoFunc("main.func1")] any f() => (byte)(bb - 1);
    show("d25", f());
    defer(() => show("d26", (uint8)(u8 + 2)), ref ᒐ);
    show("d27", ((uint8)255).Rsh((uint64)33));
    show("d28", (uint8)(((u8 << 2) >> 1)));
    show("d29", sh + 1);
    show("d30", sh * 2);
    show("d31", -sh);
    show("d32", (uint8)(+u8));
    show("d33", (int8)(~i8));
    show("d34", (int8)(-i8));
    show("d35", (uint8)((u8 + 1) * 2));
    show("d36", (uint8)(u8 + 1 + 2));
    show("d37", (uint8)(1 + u8));
    show("d38", (uint8)(((uint8)1 << 7)));
    show("d39", (int8)(i8 / 2));
    show("d40", (int8)(i8 % 2));
    show("d41", (nint)(1 + 2));
    show("d42", (nint)(1 << 3));
    show("d43", (rune)'a' + 1);
    show("d44", 1.5D + 1D);
    show("d45", (@string)("a" + "b"));
    Small s8 = 9;
    show("d46", s8 + 1);
    show("d47", (any)((Small)(uint8)(s8 << 1)));
    ж<any> ptr = @new<any>();
    ptr.ValueSlot = (uint8)(u8 + 1);
    show("d48", ptr.ValueSlot);
    main_ia ia = default;
    _ = ia;
    [GoFunc("main.func2")] void fn(any v) {
        show("d49", v);
    }
    fn((uint8)(u8 + 1));
    Actionꓸꓸꓸ<any> fa = [GoFunc("main.func3")] (params ꓸꓸꓸany vsʗp) => {
        var vs = vsʗp.sslice();
        show("d50", vs[0]);
    };
    fa((int8)(i8 + 1));
    var (x, ok) = ((any)((uint8)(u8 + 1)))._<uint8>(ᐧ); if (ok) {
        fmt.Println("d51", x);
    } else {
        fmt.Println("d51 not uint8");
    }
    var p = new main_pair((uint8)(u8 + 1), nm + "z"u8);
    fmt.Printf("d52 %T %T\n"u8, p.a, p.b);
    fmt.Println("d53", gen((byte)(bb / 2)), gen((byte)(bb % 7)), gen((int8)(-i8)), gen((uint8)((u8 << 1))));
    show("d54", min((uint8)(u8 + 1), (uint8)9));
    show("d55", max((int8)(i8 - 1), (int8)(-9)));
    fmt.Println("d56", gen(min(u8, (uint8)9)), gen(max((uint8)(u8 + 1), (uint8)2)), gen(min((uint8)(u8 + 1), u8)), gen(max((int8)(i8 - 1), i8)));
    uint8 vb = 200;
    var x5 = max((uint8)(u8 * 80), vb);
    show("d57", x5);
    show("d58", min(vb, (uint8)(u8 + 250), (uint8)255));
    show("d59", min((nint)u8 + 1, 9));
    show("d60", (uint8)(max(u8, (uint8)2) + min((uint8)(u8 + 1), (uint8)1)));
    show("d61", (any)min((uint8)(u8 + 1), (uint8)9));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
