namespace go;

using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using encoding;
using go.arrays;
using go.golib;
using ꓸꓸꓸfmtꓸStringer = variadic<fmt_package.Stringer>;

partial class main_package {

public partial struct addr /*[4]byte*/;

public static @string String(this addr a) {
    a = a.Clone();

    return fmt.Sprintf("%d.%d.%d.%d"u8, a[0], a[1], a[2], a[3]);
}

public static (slice<byte>, error) MarshalText(this addr a) {
    a = a.Clone();

    return (slice<byte>("ip:" + a.String()), default);
}

public static bool IsZero(this addr a) {
    a = a.Clone();

    return a == new addr(new byte[4].array());
}

public static addr With(this addr a, nint i, byte v) {
    a = a.Clone();

    a[i] = v;
    return a.Clone();
}

public static void Inc(this ref addr a) { a.Value[3]++; }
public static (ж<addr>, error) Load(this ж<addr> Ꮡa, @string s) {
    ref var a = ref Ꮡa.DerefOrNull();

    if (len(s) != 4) {
        return (Ꮡa, errors.New("want 4"));
    }
    copy(a.Value[..], s);
    return (Ꮡa, default);
}

public partial struct be16 /*[2]byte*/;

public static uint16 U(this be16 b) {
    b = b.Clone();

    return (uint16)((uint16)((uint16)b[0] << 8) | (uint16)b[1]);
}

public static void Set(this ref be16 b, uint16 v) { (b.Value[0], b.Value[1]) = ((byte)(v >> 8), (byte)v); }

public partial struct words /*[2]uint32*/;
[global::go.golib.GoInlineLayout(Size = 8, Align = 1), StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct inner {
    [FieldOffset(0)] [GoInlineArrayNamed<addr>] public array4<byte> Net;
    [FieldOffset(4)] [GoInlineArrayNamed<addr>] public array4<byte> Mask;
}
[global::go.golib.GoInlineLayout(Size = 48, Align = 4), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct header {
    [FieldOffset(0)] public byte Ver;
    [FieldOffset(1)] public byte TTL;
    [FieldOffset(2)] [GoInlineArrayNamed<be16>] public array2<byte> Len;
    [FieldOffset(4)] [GoInlineArrayNamed<addr>] public array4<byte> Src;
    [FieldOffset(8)] [GoInlineArrayNamed<addr>] public array4<byte> Dst;
    [FieldOffset(12)] public inner In;
    [FieldOffset(20)] [GoInlineArrayNamed<words>] public array2<uint32> W;
    [FieldOffset(28)] public array4<byte> Plain;
    [FieldOffset(32)] public array2<inner> Tab;
}
partial interface Stringer {
    @string String();
}

internal static ж<header> parse(slice<byte> b) { return Ꮡ(b, 0).Reinterpret<byte, header>(); }

internal static (addr, error) pair(addr a) {
    a = a.Clone();

    return (a.With(0, 1), default);
}

internal static partial @string /*s*/ take(params ꓸꓸꓸfmtꓸStringer xsʗp) {
    @string s = default;
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        s += x.String() + ";"u8;
    }
    return s;
}

internal static ж<byte> ptr(ж<addr> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    a[0]++;
    return Ꮡa.at<byte>(1);
}

internal static partial @string gen<T>(T x)
    where T : fmt.Stringer
{ return "<"u8 + x.String() + ">"u8; }

internal static partial void headers() { GoFrame ᒐ = default; try {
    var b = new slice<byte>(64);
    foreach (var iΔ1 in range(len(b))) {
        b[iΔ1] = (byte)iΔ1;
    }
    var h = parse(b);
    var evalᴛ1 = new addr(h.Src.ΔCopy()).String();
    var evalᴛ2 = new addr(h.Src.ΔCopy()).IsZero();
    var evalᴛ3 = new addr(h.Src.ΔCopy()).With(1, 99);
    var evalᴛ4 = new be16(h.Len.ΔCopy()).U();
    fmt.Println(new addr(h.Src.ΔCopy()), evalᴛ1, evalᴛ2, evalᴛ3, new addr(h.Src.ΔCopy()), evalᴛ4);
    h.ᏑLen.ΔInlineArray<byte>().Reinterpret<array<byte>, be16>().Set(0x0a0b);
    h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Inc();
    var (p, err) = h.ᏑDst.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Load("abcd");
    p.Value[0]++;
    ptr(h.ᏑIn.ᏑNet.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>()).Value = 200;
    fmt.Println(b[..28], p.Value.Clone(), err, p == h.ᏑDst.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>());
    var a = new addr(h.Src.ΔCopy());
    a[0] = 42;
    h.Dst = (array<byte>)a;
    h.In.Mask = (array<byte>)a.With(3, 7);
    (h.Src, h.In.Net) = (h.In.Net, h.Src);
    h.Plain = (array<byte>)a;
    h.Tab[1].Mask = (array<byte>)a;
    h.ᏑTab.ΔInlineArray<inner>().at<inner>(1).ᏑNet.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Inc();
    fmt.Println(b, take(new addr(h.Src.ΔCopy()), new addr(h.Tab[1].Mask.ΔCopy()), new addrжStringer(h.ᏑDst.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>())), gen(new addr(h.Dst.ΔCopy())), gen<addrжStringerᴾ>(h.ᏑIn.ᏑNet.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>()));
    fmt.Println(h.Src == h.Dst, new addr(h.Dst.ΔCopy()) == a, a == new addr(h.Dst.ΔCopy()), h.Dst != new array4<byte>(42, 5, 6, 8), ((addr)(h.Plain.ΔCopy())) == new addr(h.Dst.ΔCopy()), (addr)h.Plain.ΔCopy());
    switch (new addr(h.Dst.ΔCopy())) {
    case var ᴛ when ᴛ == new addr(new byte[]{1}.array(4)): {
        fmt.Println("one");
        break;
    }
    case var ᴛ when ᴛ == a: {
        fmt.Println("a");
        break;
    }}

    var m = GoReflect.WithMapKeyDims(new map<addr, @string>{[new addr(h.Dst.ΔCopy())] = "dst"}, 4);
    m[new addr(h.Src.ΔCopy())] = "src";
    fmt.Println(m[a], len(m), m);
    var recvʗ1 = new addr(h.Src.ΔCopy()).Clone();
    var f = [GoWrapper("addr.String-fm")] () => recvʗ1.String();
    var g = h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Inc;
    g();
    h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Inc();
    fmt.Println(f(), new addr(h.Src.ΔCopy()));
    var g2 = ((Action<ж<addr>>)(main_package.Inc));
    g2(h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>());
    fmt.Println(((Func<addr, bool>)(main_package.IsZero))(new addr(h.Src.ΔCopy())), h.Src[3], /* len(h.Src) */ (nint)4, ((sstring)(h.ᏑDst.ΔInlineSlice<byte>()[..2])) == "*\x05"u8, new words(h.W.ΔCopy()), h.W[1]);
    var x = new inner(Net: ((array<byte>)a).Clone(), Mask: h.Src);
    var y = h.Value;
    y.Src[0]++;
    h.Tab[0] = x;
    fmt.Println(x, y.Src == h.Src, y.Tab[1], h.Tab.ΔCopy(), new addr(h.Tab[0].Net.ΔCopy()));
    foreach (var (iΔ2, vΔ1) in range(h.Src.ΔRangeSnapshot())) {
        if (iΔ2 == 3) {
            fmt.Println(vΔ1);
        }
    }
    (var js, err) = json.Marshal(h.OrTypedNil());
    fmt.Println((@string)js, err);
    fmt.Printf("%+v %T %T\n"u8, h.Value, new words(h.W.ΔCopy()), h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>());
    var v = reflect.ValueOf(h.OrTypedNil()).Elem();
    foreach (var iΔ3 in range(v.NumField())) {
        fmt.Print(v.Type().Field(iΔ3).Name, " ", v.Field(iΔ3).Type(), " ", v.Field(iΔ3).Type().NumMethod(), ";");
    }
    fmt.Println();
    var sf = v.FieldByName("Src");
    sf.Set(reflect.ValueOf(new addr(new byte[]{9, 9, 9, 9}.array())));
    sf.Index(1).SetUint(8);
    sf.Addr().Interface()._<ж<addr>>().Inc();
    var evalᴛ5 = sf.Interface();
    var evalᴛ6 = evalᴛ5._<Stringer>();
    var evalᴛ7 = evalᴛ6.String();
    var evalᴛ8 = b[4..8];
    var evalᴛ9 = sf.Addr();
    var evalᴛ10 = evalᴛ9.MethodByName("String");
    var evalᴛ11 = evalᴛ10.Call(default);
    var evalᴛ12 = sf.Slice(1, 3);
    var evalᴛ13 = evalᴛ12.Bytes();
    fmt.Println(evalᴛ7, evalᴛ8, evalᴛ11[0], evalᴛ13);
    copy(h.ᏑSrc.ΔInlineSlice<byte>()[..], "zz"u8);
    var c = new addr(h.Src.ΔCopy());
    ж<addr> ip = h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>();
    ip.Value.Assign(new addr(new byte[4].array()));
    fmt.Println(new addr(h.Src.ΔCopy()).IsZero(), c.Clone(), b[4..8], ip.Value.Clone());
    var hʗ1 = h;
    defer([GoFunc("headers.func1")] () => {
        fmt.Println(recover(), new addr(hʗ1.Src.ΔCopy()));
    }, ref ᒐ);
    var hʗ2 = h;
    defer(hʗ2.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>().Inc, ref ᒐ);
    nint i = 7;
    h.Src[i % 5 + 2]++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    headers();
    locals();
    frames();
    nested();
    wires();
}

} // end main_package
