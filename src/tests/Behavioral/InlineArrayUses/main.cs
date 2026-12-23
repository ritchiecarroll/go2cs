namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] public partial struct address {
    [FieldOffset(0)] public uint16 Family;
    [FieldOffset(2)] public array6<byte> Data;
    [FieldOffset(8)] public array2<uint32> Words;
}

internal static slice<byte> view(ж<address> a) { return @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(a), 0, 16); }

public partial struct request {
    public @string Name;
    public address Addr;
    public ж<request> Next;
}

internal static slice<byte> data(this ж<request> Ꮡr) { return Ꮡr.ᏑAddr.ᏑData.ΔInlineSlice<byte>()[1..4]; }

internal static void clear⁔(/*this*/ ж<address> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    foreach (var i in range(len(Ꮡa.ᏑData.ΔInlineSlice<byte>()[..]))) {
        a.Data[i] = 0;
    }
    a.Words = new array2<uint32>();
}

internal static nint /*total*/ sum(/*[6]*/ array<byte> b) {
    nint total = default;
    b = b.Clone();

    b[0] = 0;
    foreach (var (_, v) in range(b.ΔRangeSnapshot())) {
        total += (nint)v;
    }
    return total;
}

internal static /*[6]*/ array<byte> made(byte from) { return array<byte>([from, (byte)(from + 1), (byte)(from + 2), (byte)(from + 3), (byte)(from + 4), (byte)(from + 5)]); }

internal static void slices() { GoFrame ᒐ = default; try {
    ref var a = ref heap(new address(), out var Ꮡa);
    var s = Ꮡa.ᏑData.ΔInlineSlice<byte>()[..];
    copy(s, "abcdef"u8);
    fmt.Println((@string)(Ꮡa.ᏑData.ΔInlineSlice<byte>()[..]), len(s), cap(s), len(Ꮡa.ᏑData.ΔInlineSlice<byte>()[2..4]), cap(Ꮡa.ᏑData.ΔInlineSlice<byte>(2, 4, 5)));
    s[0] = (byte)'X';
    var evalᴛ1 = Ꮡa.ᏑData.ΔInlineSlice<byte>()[..3];
    var evalᴛ2 = view(Ꮡa);
    fmt.Println((@string)(evalᴛ1), evalᴛ2[2] == 'X');

    var words = Ꮡa.ᏑWords.ΔInlineSlice<uint32>()[..];
    words[1] = 0x01020304;
    var evalᴛ3 = view(Ꮡa)[12] == 4 || view(Ꮡa)[12] == 1;
    fmt.Println(a.Words[1], evalᴛ3);

    var r = Ꮡ(new request(Name: "r"));
    var d = r.data();
    (d[0], d[2]) = (7, 9);
    fmt.Println(r.Addr.Data.ΔCopy(), r.Name);

    var list = slice<request>([new(Name: "zero"), new(Name: "one")]);
    copy(Ꮡ(list, 1).ᏑAddr.ᏑData.ΔInlineSlice<byte>()[2..], "zz"u8);
    fmt.Println(list[1].Addr.Data.ΔCopy(), list[0].Addr.Data.ΔCopy());

    defer([GoFunc("slices.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    nint n = 7;
    _ = Ꮡa.ᏑData.ΔInlineSlice<byte>(0, n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void elements() {
    ref var a = ref heap(new address(), out var Ꮡa);
    var p = Ꮡ(Ꮡa.ᏑData.ΔInlineSlice<byte>(), 3);
    p.Value = 42;
    var q = Ꮡ(Ꮡa.ᏑWords.ΔInlineSlice<uint32>(), 0);
    q.Value += 5;
    fmt.Println(a.Data[3], a.Words[0], p == Ꮡ(Ꮡa.ᏑData.ΔInlineSlice<byte>(), 3), p == Ꮡ(Ꮡa.ᏑData.ΔInlineSlice<byte>(), 2));

    ref var r = ref heap<request>(new request(Name: "r"), out var Ꮡr);
    var e = Ꮡ(Ꮡr.ᏑAddr.ᏑData.ΔInlineSlice<byte>(), 5);
    e.Value = 1;
    fmt.Println(r.Addr.Data.ΔCopy());
}

internal static void whole() {
    ref var a = ref heap(new address(), out var Ꮡa);
    address b = new();
    var arr = made(1);
    a.Data.Assign(arr);
    arr[0] = 100;
    b.Data.Assign(a.Data);
    a.Data[1] = 200;
    fmt.Println(a.Data.ΔCopy(), b.Data.ΔCopy(), arr);

    var held = Ꮡa.ᏑData.ΔInlineSlice<byte>()[..];
    a.Data.Assign(made(10));
    fmt.Println(held);

    ref var aᴛ1 = ref a.Data;
    ref var bᴛ1 = ref b.Data;
    (var aᴛ2, var bᴛ2) = (b.Data.ΔCopy(), a.Data.ΔCopy());
    aᴛ1.Assign(aᴛ2);
    bᴛ1.Assign(bᴛ2);
    fmt.Println(a.Data.ΔCopy(), b.Data.ΔCopy());

    var local = a.Data.ΔCopy();
    local[5] = 0;
    var evalᴛ1 = sum(a.Data.ΔCopy());
    var evalᴛ2 = sum(local);
    var evalᴛ3 = a.Data.ΔCopy() == local;
    var evalᴛ4 = a.Data == b.Data;
    var evalᴛ5 = made(1);
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, a.Data.ΔCopy() == evalᴛ5);

    ref var c = ref heap<address>(new address(Family: 3, Data: InlineArrays.From<array6<byte>, byte>(local), Words: new array2<uint32>(1, 2)), out var Ꮡc);
    Ꮡc.clear();
    fmt.Println(c.Data.ΔCopy(), c.Words.ΔCopy(), local);

    var m = GoReflect.WithMapKeyDims(new map<array<byte>, @string>{[a.Data.ΔCopy()] = "a", [b.Data.ΔCopy()] = "b"}, 6);
    var evalᴛ6 = made(1);
    var evalᴛ7 = made(10);
    fmt.Println(m[evalᴛ6], m[evalᴛ7]);
}

internal static partial void reflected() {
    ref var a = ref heap<address>(new address(Family: 2, Data: InlineArrays.From<array6<byte>, byte>(made(1)), Words: new array2<uint32>(8, 9)), out var Ꮡa);
    fmt.Println(a);
    fmt.Printf("%v %+v\n"u8, Ꮡa, a);
    fmt.Printf("%#v\n"u8, a);

    ref var b = ref heap<address>(a, out var Ꮡb);
    fmt.Println(reflect.DeepEqual(a, b), reflect.DeepEqual(Ꮡa, Ꮡb));
    b.Data[5]++;
    fmt.Println(reflect.DeepEqual(a, b), a == b);

    var v = reflect.ValueOf(Ꮡa).Elem();
    var f = v.Field(1);
    fmt.Println(f.Type(), f.Kind(), f.Len(), f.CanSet(), f.Index(2).Uint(), AreEqual(f.Type(), reflect.TypeOf(new byte[]{}.array(6))));
    f.Index(2).SetUint(77);
    fmt.Println(a.Data.ΔCopy());
    f.Set(reflect.ValueOf(made(20)));
    var evalᴛ1 = f.Interface();
    fmt.Println(a.Data.ΔCopy(), evalᴛ1);
    reflect.Copy(f, reflect.ValueOf(slice<byte>("go"u8)));
    var evalᴛ2 = f.Slice(0, 2);
    var evalᴛ3 = evalᴛ2.Bytes();
    fmt.Println(a.Data.ΔCopy(), (@string)evalᴛ3);
    f.Slice(1, 3).Index(0).SetUint(1);
    fmt.Println(a.Data.ΔCopy());
    f.Addr().Interface()._<ж<array<byte>>>(6).Assign(made(30));
    fmt.Println(a.Data.ΔCopy());

    var u = reflect.ValueOf(a);
    fmt.Println(u.Field(1).CanSet(), u.Field(1).Index(0), AreEqual(u.Field(2).Interface(), array<uint32>([8, 9])));
    fmt.Println(v.Type().Field(1).Type, v.Type().Field(1).Offset, v.Type().Size());

    var r = Ꮡ(new request(Name: "r", Addr: a));
    fmt.Println(r.Value);
    reflect.ValueOf(r.OrTypedNil()).Elem().Field(1).Field(1).Index(0).SetUint(5);
    fmt.Println(r.Addr.Data.ΔCopy());
}

internal static void main() {
    slices();
    elements();
    whole();
    reflected();
}

} // end main_package
