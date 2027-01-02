namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] public partial struct square {
    [FieldOffset(0)] public array3<int32> A;
    [FieldOffset(12)] public int32 N;
}

[global::go.golib.GoInlineLayout(Size = 36, Align = 4), StructLayout(LayoutKind.Explicit, Size = 36)] public partial struct sheet {
    [FieldOffset(0)] public array2<square> Rows;
    [FieldOffset(32)] public int32 X;
}

[global::go.golib.GoInlineLayout(Size = 88, Align = 8), StructLayout(LayoutKind.Explicit, Size = 88)] partial struct book {
    [FieldOffset(0)] public int64 H;
    [FieldOffset(8)] public array2<sheet> Outs;
    [FieldOffset(80)] public array2<int32> Tail;
}

partial struct spot {
    internal @string name;
    internal @unsafe.Pointer p;
}

internal static slice<spot> sheetSpots(ж<sheet> o) {
    return slice<spot>([
        new("o", @unsafe.Pointer.FromPinnedBox(o)), new("Rows", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>())), new("R0", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(0))), new("R0.A", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>())),
        new("R0.A0", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>().at<int32>(0))), new("R0.A1", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>().at<int32>(1))), new("R0.N", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑN)),
        new("R1", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1))), new("R1.A", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>())), new("R1.A0", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(0))),
        new("R1.A2", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(2))), new("R1.N", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑN)), new("X", @unsafe.Pointer.FromPinnedBox(o.ᏑX)),
        new("+0", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 0)), new("+4", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 4)), new("+12", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 12)),
        new("+16", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 16)), new("+24", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 24)), new("+28", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 28)), new("+32", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(o), 32))
    ]);
}

internal static slice<spot> bookSpots(ж<book> d) {
    var o = d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1);
    return slice<spot>([
        new("d", @unsafe.Pointer.FromPinnedBox(d)), new("H", @unsafe.Pointer.FromPinnedBox(d.ᏑH)), new("Outs", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>())), new("O0", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(0))), new("O0.R", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(0).ᏑRows.ΔInlineArray<square>())),
        new("O0.R0.A0", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(0).ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>().at<int32>(0))), new("O1", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1))), new("o1", @unsafe.Pointer.FromPinnedBox(o)),
        new("O1.R", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1).ᏑRows.ΔInlineArray<square>())), new("o1.R", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>())), new("O1.R1", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1).ᏑRows.ΔInlineArray<square>().at<square>(1))), new("o1.R1", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1))),
        new("O1.R1.A", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1).ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>())), new("o1.R1.A", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>())), new("O1.R1.A0", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1).ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(0))),
        new("o1.R1.A2", @unsafe.Pointer.FromPinnedBox(o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(2))), new("O1.X", @unsafe.Pointer.FromPinnedBox(d.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1).ᏑX)), new("Tail", @unsafe.Pointer.FromPinnedBox(d.ᏑTail.ΔInlineArray<int32>())), new("T0", @unsafe.Pointer.FromPinnedBox(d.ᏑTail.ΔInlineArray<int32>().at<int32>(0))),
        new("+8", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), 8)), new("+44", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), 44)), new("+60", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), 60)), new("+68", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), 68)), new("+80", @unsafe.Add(@unsafe.Pointer.FromPinnedBox(d), 80))
    ]);
}

internal static void spotTable(@string name, slice<spot> places) {
    fmt.Println("==", name);
    var @base = (uintptr)places[0].p;
    foreach (var (_, a) in range(places)) {
        var set = new map<@unsafe.Pointer, bool>{[a.p] = true};
        fmt.Print(a.name, " off=", (uintptr)a.p - @base, " eq=");
        foreach (var (_, b) in range(places)) {
            if (a.p == b.p) {
                fmt.Print(b.name, " ");
            }
            if ((a.p == b.p) != ((uintptr)a.p == (uintptr)b.p)) {
                fmt.Print("NUM?", b.name, " ");
            }
            if (set[b.p] != (a.p == b.p)) {
                fmt.Print("MAP?", b.name, " ");
            }
        }
        fmt.Println();
    }
}

internal static void sheetStores(ж<sheet> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    foreach (var (i, p) in range(sheetSpots(Ꮡo))) {
        (@unsafe.Pointer.To<int32>(p.p)).Value += (int32)(i + 1);
    }
    fmt.Println("stored", o);
    (Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>()).Value[1] = 77;
    (Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(0)).Value = new square(new array3<int32>(5, 6, 7), 8);
    (@unsafe.Pointer.To<square>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), 16))).N = 99;
    var a = Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>();
    a.Value[2] = 55;
    foreach (var (_, p) in range(sheetSpots(Ꮡo))) {
        fmt.Print(~@unsafe.Pointer.To<int32>(p.p), " ");
    }
    fmt.Println(o);
}

internal static void typedSpots(ж<sheet> o) {
    var (a, b) = (o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>(), o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>());
    var (c, d) = (o.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(0), a.at<int32>(0));
    var (r, s) = (o.ᏑRows.ΔInlineArray<square>().at<square>(1), o.ᏑRows.ΔInlineArray<square>().at<square>(1));
    fmt.Println("typed", a == b, c == d, r == s, r.ᏑA.ΔInlineArray<int32>() == a, r.ᏑA.ΔInlineArray<int32>().at<int32>(0) == c, r.ᏑN == s.ᏑN, r == o.ᏑRows.ΔInlineArray<square>().at<square>(0));
    fmt.Println("diff", (uintptr)a - (uintptr)o, (uintptr)d - (uintptr)o.ᏑRows.ΔInlineArray<square>());
}

internal static readonly ж<sheet> ᏑpkgSheet = new StaticBox<sheet>(new sheet());
internal static ref sheet pkgSheet => ref ((StaticBox<sheet>)ᏑpkgSheet).ValueSlot;
internal static readonly ж<book> ᏑpkgBook = new StaticBox<book>(new book());
internal static ref book pkgBook => ref ((StaticBox<book>)ᏑpkgBook).ValueSlot;

internal static void bookStores(ж<book> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    foreach (var (i, p) in range(bookSpots(Ꮡd))) {
        (@unsafe.Pointer.To<int32>(p.p)).Value += (int32)(i + 1);
    }
    fmt.Println("stored", d);
    foreach (var (_, p) in range(bookSpots(Ꮡd))) {
        fmt.Print(~@unsafe.Pointer.To<int32>(p.p), " ");
    }
    fmt.Println();
}

internal static void sheetAll(@string name, ж<sheet> o) {
    spotTable(name, sheetSpots(o));
    sheetStores(o);
    typedSpots(o);
}

internal static partial void casts() {
    ref var o = ref heap(new sheet(), out var Ꮡo);
    [GoFunc("casts.func1")] uintptr off(@unsafe.Pointer pΔ1) => (uintptr)pΔ1 - (uintptr)Ꮡo;
    var c = Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(0).Reinterpret<int32, square>();
    fmt.Println("cast A0", off(@unsafe.Pointer.FromPinnedBox(c)), c == Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1), @unsafe.Pointer.FromPinnedBox(c) == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1)));
    c.N = 5;
    @unsafe.Pointer p = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1)), 16);
    fmt.Println("past", off(p), p == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑX), @unsafe.Pointer.To<int32>(p) == Ꮡo.ᏑX, off(@unsafe.Pointer.FromPinnedBox(@unsafe.Pointer.To<int32>(p))));
    (@unsafe.Pointer.To<int32>(p)).Value = 7;
    fmt.Println(o);

    var s = new slice<square>(2, () => new());
    var r = Ꮡ(s, 1).ᏑA.ΔInlineArray<int32>().at<int32>(0).Reinterpret<int32, square>();
    fmt.Println(r == Ꮡ(s, 1), @unsafe.Pointer.FromPinnedBox(r) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), new map<ж<square>, nint>{[r] = 1}[Ꮡ(s, 1)]);

    var f = Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑN.Reinterpret<int32, float32>();
    var g = @unsafe.Pointer.To<float32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), 28));
    fmt.Println(f == g, new map<ж<float32>, nint>{[f] = 1}[g], new map<ж<float32>, nint>{[g] = 1}[f], f.Value == g.Value);

    var h = Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(2).Reinterpret<int32, uint32>();
    var k = @unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1)), 8));
    var l = @unsafe.Pointer.To<uint32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), 24));
    fmt.Println(h == k, k == l, new map<ж<uint32>, nint>{[h] = 1}[k], new map<ж<uint32>, nint>{[l] = 1}[h], new map<ж<uint32>, nint>{[k] = 1}[l]);
}

internal static void places() {
    ref var o = ref heap(new sheet(), out var Ꮡo);
    sheetAll("local", Ꮡo);
    sheetAll("pkg", ᏑpkgSheet);
    sheetAll("new", @new<sheet>());
    var s = new slice<sheet>(3, () => new());
    sheetAll("elem", Ꮡ(s, 1));
    fmt.Println(s);
    var m = new map<nint, sheet>{[1] = o};
    ref var c = ref heap<sheet>(m[1], out var Ꮡc);
    sheetAll("map copy", Ꮡc);
    fmt.Println(m);
    ref var two = ref heap<array<sheet>>(new sheet[]{}.array(2, () => new()), out var Ꮡtwo);
    sheetAll("array elem", Ꮡtwo.at<sheet>(1));
    fmt.Println(two);
    ref var d = ref heap(new book(), out var Ꮡd);
    spotTable("deep local", bookSpots(Ꮡd));
    bookStores(Ꮡd);
    spotTable("deep pkgSheet", bookSpots(ᏑpkgBook));
    bookStores(ᏑpkgBook);
    var ds = new slice<book>(2, () => new());
    spotTable("deep elem", bookSpots(Ꮡ(ds, 1)));
    bookStores(Ꮡ(ds, 1));
    sheetAll("deep out", Ꮡd.ᏑOuts.ΔInlineArray<sheet>().at<sheet>(1));
    fmt.Println(d);
    fmt.Println(@unsafe.Pointer.FromPinnedBox(Ꮡo) == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>()), @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>()) == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(0).ᏑA.ΔInlineArray<int32>().at<int32>(0)),
        @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1)) == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>()), @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), 16) == @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<square>().at<square>(1).ᏑA.ΔInlineArray<int32>().at<int32>(0)));
    casts();
}

} // end main_package
