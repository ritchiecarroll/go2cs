namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct point {
    internal uint32 x;
    internal int64 y;
}

partial struct pair /*[2]point*/;

/*[2][3]*/ partial struct table /*[2]array<point>*/;

partial struct defined_in /*dyn*/ {
    internal float32 w;
    internal array<array<int8>> bytes = new(5, () => new(3));
    internal pair pts;
}

partial struct defined {
    internal @string name;
    internal array<point> first = new(2);
    internal defined_in @in;
    internal table tab;
    internal uint32 end;
}

internal static void onePlace<T>(@string title, ж<T> Ꮡp, ж<T> q, T one) { GoFrame ᒐ = default; try {
    one = one.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    defer([GoFunc("onePlace[...].func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(title, "stopped:", e);
        }
    }, ref ᒐ);
    var (byP, byQ) = (new map<ж<T>, nint>{[Ꮡp] = 1}, new map<any, nint>{[q.OrTypedNil()] = 1});
    assign(q, one);
    fmt.Println(title, Ꮡp == q, @unsafe.Pointer.FromPinnedBox(Ꮡp) == @unsafe.Pointer.FromPinnedBox(q), byP[q], byQ[Ꮡp.OrTypedNil()], AreEqual(p, one));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void definedArrays() {
    fmt.Println("arrays of a defined type");
    var d = Ꮡ(new slice<defined>(3, () => new()), 1);
    uintptr @in = /* unsafe.Offsetof(d.in) */ 48;
    var (pts, first, tab) = (@in + /* unsafe.Offsetof(d.in.pts) */ (uintptr)24, /* unsafe.Offsetof(d.first) */ (uintptr)16, /* unsafe.Offsetof(d.tab) */ (uintptr)104);
    @unsafe.Pointer from = @unsafe.Pointer.FromPinnedBox(d.Ꮡin.of(defined_in.Ꮡpts).at<point>(0).Ꮡx);
    onePlace("first[1].x from pts[0].x", d.at(defined.Ꮡfirst, 1).Ꮡx, @unsafe.Pointer.To<uint32>(@unsafe.Add(from, (nint)first + 16 - (nint)pts)), (uint32)7);
    onePlace("bytes[1][2] from pts[1].y", d.Ꮡin.at(defined_in.Ꮡbytes, 1).at<int8>(2), @unsafe.Pointer.To<int8>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d.Ꮡin.of(defined_in.Ꮡpts).at<point>(1).Ꮡy), (nint)@in + 4 + 5 - (nint)pts - 24)), (int8)5);
    onePlace("end from tab[1][2].x", d.Ꮡend, @unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d.of(defined.Ꮡtab).at<array<point>>(1).at<point>(2).Ꮡx), 16)), (uint32)9);
    onePlace("pts from pts[1].y", d.Ꮡin.of(defined_in.Ꮡpts), @unsafe.Pointer.To<pair>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d.Ꮡin.of(defined_in.Ꮡpts).at<point>(1).Ꮡy), -24)), new pair(new point[]{new(1, 2), new(3, 4)}.array()));
    onePlace("tab from tab[0][1].y", d.Ꮡtab, @unsafe.Pointer.To<table>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d.of(defined.Ꮡtab).at<array<point>>(0).at<point>(1).Ꮡy), -24)), new table(new array<point>[]{array<point>(3, [new(1, 2)]), array<point>(3, [new(3, 4)])}.array()));
    onePlace("tab from d", d.Ꮡtab, @unsafe.Pointer.To<table>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), tab)), new table(new array<point>[]{array<point>(3, [new(5, 6)]), array<point>(3, [new(7, 8)])}.array()));
    onePlace("tab[1] from tab[0][2]", d.of(defined.Ꮡtab).at<array<point>>(1), @unsafe.Pointer.ToArray<point>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(d.of(defined.Ꮡtab).at<array<point>>(0).at<point>(2)), 16), 3), array<point>(3, [new(9, 9)]));
    fmt.Println((d).GoValue());
}

} // end main_package
