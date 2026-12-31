namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct frame {
    [FieldOffset(0)] internal uint32 n;
    [FieldOffset(4)] internal array6<byte> mac;
    [FieldOffset(10)] internal array2<uint16> seq;
    [FieldOffset(16)] internal uint32 tail;
}

partial struct framed {
    internal @string name;
    internal frame k;
    internal ж<framed> next;
}

internal static slice<uint32> words(ж<frame> k) { return @unsafe.Slice(k.Reinterpret<frame, uint32>(), 5); }

internal static void steps(@string title, ж<frame> Ꮡk) {
    ref var k = ref Ꮡk.DerefOrNull();

    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡk);
    @unsafe.Pointer mac = @unsafe.Pointer.FromPinnedBox(Ꮡk.Ꮡmac.ΔInlineArray<byte>());
    @unsafe.Pointer m0 = @unsafe.Pointer.FromPinnedBox(Ꮡk.Ꮡmac.ΔInlineArray<byte>().at<byte>(0));
    @unsafe.Pointer seq = @unsafe.Pointer.FromPinnedBox(Ꮡk.Ꮡseq.ΔInlineArray<uint16>());
    @unsafe.Pointer tail = @unsafe.Pointer.FromPinnedBox(Ꮡk.Ꮡtail);
    @unsafe.Pointer e = @unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡk.Ꮡmac.ΔInlineSlice<byte>()[1..], 0));
    fmt.Println(title, @unsafe.Add(p, 4) == mac, @unsafe.Add(mac, -4) == p, @unsafe.Add(mac, 6) == seq, @unsafe.Add(m0, 6) == seq, @unsafe.Add(seq, 6) == tail, @unsafe.Add(e, 5) == seq, @unsafe.Add(tail, -12) == m0);
    var m = new map<@unsafe.Pointer, @string>{[p] = "p", [mac] = "mac", [seq] = "seq", [tail] = "tail"};
    fmt.Println(title, m[@unsafe.Add(mac, 6)], m[@unsafe.Add(m0, -4)], m[@unsafe.Add(e, 11)], m[@unsafe.Add(seq, -6)], m[@unsafe.Add(tail, -16)]);
    (@unsafe.Pointer.To<uint32>(@unsafe.Add(mac, 12))).Value = 99;
    (@unsafe.Pointer.To<uint16>(@unsafe.Add(e, 5))).Value = 77;
    fmt.Println(title, k.tail, k.seq.ΔCopy());
}

internal static void stepped() {
    ref var k = ref heap(new frame(), out var Ꮡk);
    words(Ꮡk)[0] = 7;
    steps("var", Ꮡk);
    steps("new", Ꮡ(new frame()));
    var ks = new slice<frame>(3, () => new());
    steps("element", Ꮡ(ks, 1));
    fmt.Println(ks);
    var w = Ꮡ(new framed(name: "w"));
    steps("field", w.Ꮡk);
    var ws = new slice<framed>(2, () => new());
    steps("elemfield", Ꮡ(ws, 1).Ꮡk);
    fmt.Println(ws[1].k, ws[0].k);
}

} // end main_package
