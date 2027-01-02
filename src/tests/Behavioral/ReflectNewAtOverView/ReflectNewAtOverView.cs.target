namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using encoding;

partial class main_package {

partial struct header_Inner /*dyn*/ {
    public uint16 A, B;
}

partial struct header {
    public uint32 Kind, Size;
    public header_Inner Inner;
    internal uint32 tail;
}

internal static uint32 Sum(this ref header h) { return h.Kind + h.Size; }

partial struct pair {
    public uint64 A, B;
}

partial struct key /*[4]byte*/;

internal static slice<byte> number(slice<byte> b) {
    foreach (var i in range(len(b))) {
        b[i] = (byte)(i + 1);
    }
    return b;
}

internal static reflect.Value at<T, Tᴺ>(@unsafe.Pointer p) { return reflect.NewAt(reflect.TypeFor<Tᴺ>(), p); }

internal static void whole(slice<byte> b, ж<header> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    var v = at<header, header>(@unsafe.Pointer.FromPinnedBox(Ꮡh));
    fmt.Println("same type", v.Elem().Interface(), v.Interface()._<ж<header>>() == Ꮡh, v.UnsafePointer() == @unsafe.Pointer.FromPinnedBox(Ꮡh));

    v.Elem().Field(0).SetUint(7);
    fmt.Println("store", h.Kind, b[16..20]);

    h.Size = 9;
    fmt.Println("method", v.MethodByName("Sum").Call(default)[0].Uint(), v.Interface()._<ж<header>>().Sum());

    var err = json.Unmarshal(slice<byte>(@"{""Kind"":5,""Size"":6}"u8), v.Interface());
    fmt.Println("json", err, h.Kind, h.Size, b[16..24]);

    v.Elem().Set(reflect.ValueOf(new header(Kind: 1, Size: 2, tail: 3)));
    fmt.Println("set", b[14..34]);
    number(b);

    var o = at<pair, pair>(@unsafe.Pointer.FromPinnedBox(Ꮡh)).Elem();
    o.Field(1).SetUint(4);
    fmt.Println("other type", o.Interface(), h.Inner, h.tail);
    number(b);
}

internal static void fields(slice<byte> b, ж<header> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    var v = reflect.ValueOf(Ꮡh.OrTypedNil()).Elem();
    foreach (var i in range(v.NumField())) {
        var f = v.Field(i);
        fmt.Print(at<byte, byte>((@unsafe.Pointer)f.UnsafeAddr()).Elem().Uint(), " ", reflect.NewAt(f.Type(), (@unsafe.Pointer)f.UnsafeAddr()).Elem().Interface(), " ");
    }
    fmt.Println();

    at<uint16, uint16>(@unsafe.Pointer.FromPinnedBox(Ꮡh.ᏑInner.of(header_Inner.ᏑB))).Elem().SetUint(0x0102);
    at<uint32, uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡh.Ꮡtail)).Elem().SetUint(8);
    at<uint32, uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡh), 4)).Elem().SetUint(6);
    fmt.Println("fields", h.Size, h.Inner, h.tail, b[16..32]);
    number(b);
}

internal static partial reflect.Value kept() {
    var b = number(new slice<byte>(64));
    return at<header, header>(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 16).Reinterpret<byte, header>()));
}

internal static void arrays(slice<byte> b, ж<header> h) {
    var k = at<key, key>(@unsafe.Pointer.FromPinnedBox(h)).Elem();
    k.Index(3).SetUint(99);
    fmt.Println("array", k.Len(), k.Interface(), b[16..21]);
    number(b);

    ref var @long = ref heap<array<byte>>(array<byte>([1, 2, 3, 4, 5, 6, 7, 8]), out var Ꮡlong);
    var p = at<key, key>(@unsafe.Pointer.FromPinnedBox(Ꮡlong)).Interface()._<ж<key>>();
    p.Value[1] = 20;
    var s = p.Value[..];
    s[2] = 30;
    fmt.Println("longer array", p.Value, /* len(p) */ (nint)4, @long);
}

internal static void main() {
    var b = number(new slice<byte>(64));
    var h = Ꮡ(b, 16).Reinterpret<byte, header>();
    whole(b, h);
    fields(b, h);
    arrays(b, h);

    var v = kept();
    foreach (var _ᴛ1 in range(5)) {
        runtime.GC();
        _ = number(new slice<byte>((1 << 16)));
    }
    v.Elem().Field(1).SetUint(v.Elem().Field(1).Uint() + 1);
    fmt.Println("kept", v.Elem().Interface());
}

} // end main_package
