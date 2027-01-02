namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct header {
    public uint32 Kind, Size;
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct table {
    [FieldOffset(0)] public uint32 Kind;
    [FieldOffset(4)] public array3<uint32> Row;
    [FieldOffset(16)] public uint32 Size;
}

partial struct packet {
    public @string Name;
    public array<byte> Body = new(32);
}

internal static slice<slice<byte>> garbage;

internal static partial void collect() {
    foreach (var _ᴛ1 in range(200)) {
        garbage = append(garbage, new slice<byte>(64));
    }
    garbage = garbage[..0];
    runtime.GC();
}

internal static slice<byte> number(slice<byte> b) {
    foreach (var i in range(len(b))) {
        b[i] = (byte)(i + 1);
    }
    return b;
}

internal static partial nint /*n*/ sum(/*[8]*/ ж<array<byte>> raw) {
    nint n = default;

    foreach (var (_, x) in @unsafe.ArrayPointer<byte>.Elements(raw, 8)) {
        n += (nint)x;
    }
    return n;
}

internal static void body(@string name, slice<byte> b, ж<header> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    var raw = @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡh), 8);
    var evalᴛ1 = sum(raw);
    fmt.Println(name, raw.ElementRef(0), raw.ElementRef(7), /* len(raw) */ (nint)8, raw.Value.Clone(), evalᴛ1);

    raw.ElementRef(0) = 100;
    collect();
    raw.ElementRef(7)++;
    h.Size &= (uint32)(0xff00ffffU);
    copy(raw.slice(1, 3), "go"u8);
    fmt.Println(" ", b[7..17], h.Kind, h.Size >> 24);

    var words = @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡh), 2);
    words.ElementRef(1) = 7;
    raw.Assign(array<byte>(8, [1, 2, 3, 4, raw.ElementRef(4)]));
    fmt.Println(" ", b[7..17], h.Size, words.ElementRef(0));

    var again = raw.Reinterpret<array<byte>, header>();
    again.Size = 9;
    fmt.Println(" ", h.Size, again == Ꮡh, @unsafe.Pointer.FromPinnedBox(raw) == @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 8)), raw == @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(words), 8));
}

internal static partial /*[20]*/ ж<array<byte>> kept() {
    var b = number(new slice<byte>(40));
    var t = Ꮡ(b, 4).Reinterpret<byte, table>();
    t.Row[1] = 0;
    return @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(t), 20);
}

internal static void rows(slice<byte> b, ж<table> Ꮡt, ж<header> h) {
    ref var t = ref Ꮡt.DerefOrNull();

    var all = @unsafe.Pointer.ToArrayOf<array<byte>>(@unsafe.Pointer.FromPinnedBox(Ꮡt), 5, 4);
    var tail = @unsafe.Pointer.ToArrayOf<array<byte>>(@unsafe.Pointer.FromPinnedBox(h), 2, 4);
    fmt.Println("rows", all.Value, tail.Value);

    all.Value[1][0] = 101;
    collect();
    tail.Value[1][3] = 102;
    all.Value[4].Assign(array<byte>(4, [103]));
    foreach (var i in range(tail, 2)) {
        tail.Value[i][1] += 100;
    }
    var row = all.at<array<byte>>(2);
    row.Value[2] = 104;
    fmt.Println("  ", b[4..24], t.Row[0] & 0xff, t.Size, tail.Value[0], row.Value == all.Value[2], row == tail.at<array<byte>>(0));
}

internal static void main() {
    var b = number(new slice<byte>(32));
    body("bytes", b, Ꮡ(b, 8).Reinterpret<byte, header>());

    var part = number(new slice<byte>(64)[16..48]);
    body("part of a slice", part, Ꮡ(part, 8).Reinterpret<byte, header>());

    var words = new slice<uint32>(8);
    var view = number(@unsafe.Slice(Ꮡ(words, 0).Reinterpret<uint32, byte>(), 32));
    body("words", view, Ꮡ(words, 2).Reinterpret<uint32, header>());

    ref var Δarray = ref heap(new array<byte>(32), out var Ꮡarray);
    number(Δarray[..]);
    body("array", Δarray[..], Ꮡarray.at<byte>(8).Reinterpret<byte, header>());

    var p = Ꮡ(new packet(Name: "p"));
    number(p.Body[..]);
    body("array in a struct", p.Body[..], p.at(packet.ᏑBody, 8).Reinterpret<byte, header>());

    var r = number(new slice<byte>(40));
    rows(r, Ꮡ(r, 4).Reinterpret<byte, table>(), Ꮡ(r, 12).Reinterpret<byte, header>());

    var k = kept();
    collect();
    k.Value[19]++;
    collect();
    fmt.Println("kept", k.Value);

    var h = Ꮡarray.at<byte>(8).Reinterpret<byte, header>();
    Δarray.Assign(new array<byte>(32){[8] = 50, [15] = 60});
    var raw = @unsafe.Pointer.ToArray<byte>(@unsafe.Pointer.FromPinnedBox(h), 8);
    raw.ElementRef(1) = 51;
    fmt.Println("assigned", raw.Value, Δarray[8..10], h.Kind);

    var next = @unsafe.Pointer.ToArray<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), 8), 8);
    var before = @unsafe.Pointer.ToArray<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(h), -8), 8);
    (next.ElementRef(0), before.ElementRef(7)) = (1, 2);
    fmt.Println("moved", Δarray[7..17]);
}

} // end main_package
