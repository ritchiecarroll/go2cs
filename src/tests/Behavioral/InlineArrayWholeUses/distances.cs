namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 48, Align = 8), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct step {
    [FieldOffset(0)] internal uint64 n;
    [FieldOffset(8)] internal uint32 a;
    [FieldOffset(12)] internal array5<uint32> b;
    [FieldOffset(32)] internal uint64 c;
    [FieldOffset(40)] internal uint32 d;
    [FieldOffset(44)] internal uint32 e;
}

[global::go.golib.GoInlineLayout(Size = 192, Align = 8), StructLayout(LayoutKind.Explicit, Size = 192)] partial struct stair {
    [FieldOffset(0)] internal step @in;
    [FieldOffset(48)] internal array3<step> arr;
}

[global::go.golib.GoInlineLayout(Size = 584, Align = 8), StructLayout(LayoutKind.Explicit, Size = 584)] partial struct house {
    [FieldOffset(0)] internal uint16 n;
    [FieldOffset(8)] internal stair w;
    [FieldOffset(200)] internal array2<stair> ws;
}

internal static uintptr from(@unsafe.Pointer p, @unsafe.Pointer @base) { return (uintptr)p - (uintptr)@base; }

internal static void distances() {
    var w = Ꮡ(new stair());
    fmt.Println((uintptr)w.Ꮡin.Ꮡa - (uintptr)w, (uintptr)w.Ꮡarr.ΔInlineArray<step>().at<step>(0).Ꮡa - (uintptr)w, (uintptr)w.Ꮡarr.ΔInlineArray<step>().at<step>(2).Ꮡa - (uintptr)w);

    foreach (var i in range(/* w.arr */ 3)) {
        var r = w.Ꮡarr.ΔInlineArray<step>().at<step>(i);
        fmt.Println(from(@unsafe.Pointer.FromPinnedBox(r), @unsafe.Pointer.FromPinnedBox(w)), from(@unsafe.Pointer.FromPinnedBox(r.Ꮡb.ΔInlineArray<uint32>()), @unsafe.Pointer.FromPinnedBox(w)), from(@unsafe.Pointer.FromPinnedBox(r.Ꮡb.ΔInlineArray<uint32>().at<uint32>(i)), @unsafe.Pointer.FromPinnedBox(w)), from(@unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>().at<step>(i).Ꮡb.ΔInlineArray<uint32>().at<uint32>(1)), @unsafe.Pointer.FromPinnedBox(r)));
    }

    fmt.Println(from(@unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>()), @unsafe.Pointer.FromPinnedBox(w)), from(@unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>().at<step>(1)), @unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>())), from(@unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>().at<step>(2).Ꮡc), @unsafe.Pointer.FromPinnedBox(w.Ꮡarr.ΔInlineArray<step>().at<step>(1).Ꮡc)));

    ref var v = ref heap(new stair(), out var Ꮡv);
    var s = new slice<stair>(3, () => new());
    fmt.Println(from(@unsafe.Pointer.FromPinnedBox(Ꮡv.Ꮡarr.ΔInlineArray<step>().at<step>(1).Ꮡd), @unsafe.Pointer.FromPinnedBox(Ꮡv)), from(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1).Ꮡarr.ΔInlineArray<step>().at<step>(1).Ꮡa), @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0))), from(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2)), @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1).Ꮡarr.ΔInlineArray<step>().at<step>(2))));

    var h = Ꮡ(new house());
    fmt.Println(from(@unsafe.Pointer.FromPinnedBox(h.Ꮡw.Ꮡarr.ΔInlineArray<step>().at<step>(1).Ꮡa), @unsafe.Pointer.FromPinnedBox(h)), from(@unsafe.Pointer.FromPinnedBox(h.Ꮡws.ΔInlineArray<stair>().at<stair>(1).Ꮡarr.ΔInlineArray<step>().at<step>(2).Ꮡb.ΔInlineArray<uint32>().at<uint32>(3)), @unsafe.Pointer.FromPinnedBox(h)), from(@unsafe.Pointer.FromPinnedBox(h.Ꮡws.ΔInlineArray<stair>().at<stair>(1)), @unsafe.Pointer.FromPinnedBox(h)));

    (@unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(w), /* unsafe.Offsetof(w.arr) */ (uintptr)48 + /* unsafe.Offsetof(w.in.a) */ (uintptr)8))).Value = 7;
    var places = new map<uintptr, @string>{[(uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(w), /* unsafe.Offsetof(w.arr) */ (uintptr)48)] = "arr"};
    fmt.Println(w.arr[0].a, places[(uintptr)w.Ꮡarr.ΔInlineArray<step>()], places[(uintptr)w.Ꮡarr.ΔInlineArray<step>().at<step>(0)]);
}

} // end main_package
