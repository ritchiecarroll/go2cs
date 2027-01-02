namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] public partial struct plate {
    [FieldOffset(0)] public array3<int32> A;
    [FieldOffset(12)] public int32 N;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] public partial struct rivet {
    [FieldOffset(0)] public int32 N;
    [FieldOffset(4)] public array3<int32> A;
}

partial struct hull {
    public array<plate> Rows = new(2, () => new());
    public array<rivet> Tail = new(2, () => new());
    public array<array<plate>> Deep = new(2, () => new(2, () => new()));
    public int32 X;
}

[global::go.golib.GoInlineLayout(Size = 88, Align = 4), StructLayout(LayoutKind.Explicit, Size = 88)] partial struct deck {
    [FieldOffset(0)] public int32 H;
    [FieldOffset(4)] public array2<plate> Rows;
    [FieldOffset(36)] public array2<rivet> Tail;
    [FieldOffset(68)] public array4<int32> Nums;
    [FieldOffset(84)] public int32 X;
}

partial struct @base {
    internal @string name;
    internal @unsafe.Pointer p;
    internal uintptr off;
}

internal static slice<ж<int32>> plateWords(ж<plate> p) { return [p.ᏑA.ΔInlineArray<int32>().at<int32>(0), p.ᏑA.ΔInlineArray<int32>().at<int32>(1), p.ᏑA.ΔInlineArray<int32>().at<int32>(2), p.ᏑN]; }
internal static slice<ж<int32>> rivetWords(ж<rivet> p) { return [p.ᏑN, p.ᏑA.ΔInlineArray<int32>().at<int32>(0), p.ᏑA.ΔInlineArray<int32>().at<int32>(1), p.ᏑA.ΔInlineArray<int32>().at<int32>(2)]; }

internal static slice<ж<int32>> hullWords(ж<hull> o) {
    var w = appendꓸꓸꓸ(plateWords(o.at(hull.ᏑRows, 0)), plateWords(o.at(hull.ᏑRows, 1)));
    w = appendꓸꓸꓸ(appendꓸꓸꓸ(w, rivetWords(o.at(hull.ᏑTail, 0))), rivetWords(o.at(hull.ᏑTail, 1)));
    w = appendꓸꓸꓸ(appendꓸꓸꓸ(w, plateWords(o.at(hull.ᏑDeep, 0).at<plate>(0))), plateWords(o.at(hull.ᏑDeep, 0).at<plate>(1)));
    w = appendꓸꓸꓸ(appendꓸꓸꓸ(w, plateWords(o.at(hull.ᏑDeep, 1).at<plate>(0))), plateWords(o.at(hull.ᏑDeep, 1).at<plate>(1)));
    return append(w, o.ᏑX);
}

internal static slice<ж<int32>> deckWords(ж<deck> o) {
    var evalᴛ1 = plateWords(o.ᏑRows.ΔInlineArray<plate>().at<plate>(0));
    var w = appendꓸꓸꓸ(slice<ж<int32>>([o.ᏑH]), evalᴛ1);
    w = appendꓸꓸꓸ(appendꓸꓸꓸ(appendꓸꓸꓸ(w, plateWords(o.ᏑRows.ΔInlineArray<plate>().at<plate>(1))), rivetWords(o.ᏑTail.ΔInlineArray<rivet>().at<rivet>(0))), rivetWords(o.ᏑTail.ΔInlineArray<rivet>().at<rivet>(1)));
    return append(w, o.ᏑNums.ΔInlineArray<int32>().at<int32>(0), o.ᏑNums.ΔInlineArray<int32>().at<int32>(1), o.ᏑNums.ΔInlineArray<int32>().at<int32>(2), o.ᏑNums.ΔInlineArray<int32>().at<int32>(3), o.ᏑX);
}

internal static void offsetTable(@string name, slice<@base> bases, slice<ж<int32>> words) {
    foreach (var (_, b) in range(bases)) {
        nint eq = 0;
        nint un = 0;
        nint mp = 0;
        nint load = 0;
        nint store = 0;
        foreach (var (i, w) in range(words)) {
            @unsafe.Pointer u = @unsafe.Add(b.p, i * 4 - (nint)b.off);
            var p = @unsafe.Pointer.To<int32>(u);
            if (p == w && w == p && new map<ж<int32>, bool>{[w] = true}[p]) {
                eq++;
            }
            if (u == @unsafe.Pointer.FromPinnedBox(w) && @unsafe.Pointer.FromPinnedBox(p) == u) {
                un++;
            }
            if (new map<@unsafe.Pointer, bool>{[@unsafe.Pointer.FromPinnedBox(w)] = true}[u]) {
                mp++;
            }
            w.Value = (int32)(1000 + i);
            if (p.Value == (int32)(1000 + i)) {
                load++;
            }
            p.Value = (int32)(-i);
            if (w.Value == (int32)(-i)) {
                store++;
            }
        }
        fmt.Println(name, b.name, len(words), "equal", eq, "unsafe", un, "map", mp, "load", load, "store", store);
    }
}

internal static partial void hullOffsets(@string name, ж<hull> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var bases = slice<@base>([new("o", @unsafe.Pointer.FromPinnedBox(Ꮡo), 0), new("Rows", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows), /* unsafe.Offsetof(o.Rows) */ (uintptr)0), new("Tail", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑTail), /* unsafe.Offsetof(o.Tail) */ (uintptr)32),
        new("Deep", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑDeep), /* unsafe.Offsetof(o.Deep) */ (uintptr)64), new("X", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑX), /* unsafe.Offsetof(o.X) */ (uintptr)128)]);
    offsetTable(name, bases, hullWords(Ꮡo));
    foreach (var (_, vᴛ1) in range(bases)) {
        ref var b = ref heap(new @base(), out var Ꮡb);
        b = vᴛ1;

        var bʗ1 = b;
        [GoFunc("hullOffsets.func1")] @unsafe.Pointer at(nint off) => @unsafe.Add(bʗ1.p, off - (nint)bʗ1.off);
        fmt.Println(name, b.name, @unsafe.Pointer.To<plate>(at(0)) == Ꮡo.at(hull.ᏑRows, 0), @unsafe.Pointer.To<plate>(at(16)) == Ꮡo.at(hull.ᏑRows, 1), @unsafe.Pointer.To<rivet>(at(32)) == Ꮡo.at(hull.ᏑTail, 0), @unsafe.Pointer.To<rivet>(at(48)) == Ꮡo.at(hull.ᏑTail, 1),
            @unsafe.Pointer.To<plate>(at(64)) == Ꮡo.at(hull.ᏑDeep, 0).at<plate>(0), @unsafe.Pointer.To<plate>(at(112)) == Ꮡo.at(hull.ᏑDeep, 1).at<plate>(1), @unsafe.Pointer.ToArrayOf<plate>(at(0), 2) == Ꮡo.ᏑRows, @unsafe.Pointer.ToArrayOf<rivet>(at(32), 2) == Ꮡo.ᏑTail,
            @unsafe.Pointer.ToArrayOf<plate>(at(96), 2) == Ꮡo.at(hull.ᏑDeep, 1), @unsafe.Pointer.ToArrayOf<array<plate>>(at(64), 2, 2) == Ꮡo.ᏑDeep, @unsafe.Pointer.ToArray<int32>(at(52), 3) == Ꮡo.at(hull.ᏑTail, 1).ᏑA.ΔInlineArray<int32>(), @unsafe.Pointer.ToArray<int32>(at(16), 3) == Ꮡo.at(hull.ᏑRows, 1).ᏑA.ΔInlineArray<int32>(),
            new map<ж<rivet>, nint>{[Ꮡo.at(hull.ᏑTail, 1)] = 1}[@unsafe.Pointer.To<rivet>(at(48))]);
        (@unsafe.Pointer.To<rivet>(at(48))).A[1]++;
        (@unsafe.Pointer.To<plate>(at(112))).N++;
        (@unsafe.Pointer.To<rivet>(at(32))).Value = new rivet(1, new array3<int32>(2, 3, 4));
        @unsafe.Pointer.ElementRef<plate>(at(0), 1, 2).N++;
        fmt.Println(o);
    }
}

internal static partial void deckOffsets(@string name, ж<deck> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var bases = slice<@base>([new("o", @unsafe.Pointer.FromPinnedBox(Ꮡo), 0), new("Rows", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<plate>()), /* unsafe.Offsetof(o.Rows) */ (uintptr)4), new("Rows1", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(1)), /* unsafe.Offsetof(o.Rows) */ (uintptr)4 + 16),
        new("Tail", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑTail.ΔInlineArray<rivet>()), /* unsafe.Offsetof(o.Tail) */ (uintptr)36), new("Nums", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑNums.ΔInlineArray<int32>()), /* unsafe.Offsetof(o.Nums) */ (uintptr)68), new("X", @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑX), /* unsafe.Offsetof(o.X) */ (uintptr)84)]);
    offsetTable(name, bases, deckWords(Ꮡo));
    foreach (var (_, vᴛ1) in range(bases)) {
        ref var b = ref heap(new @base(), out var Ꮡb);
        b = vᴛ1;

        var bʗ1 = b;
        [GoFunc("deckOffsets.func1")] @unsafe.Pointer at(nint off) => @unsafe.Add(bʗ1.p, off - (nint)bʗ1.off);
        var rows = @unsafe.Pointer.ToArrayOf<plate>(at(4), 2);
        var nums = @unsafe.Pointer.ToArray<int32>(at(68), 4);
        fmt.Println(name, b.name, rows == Ꮡo.ᏑRows.ΔInlineArray<plate>(), GoReflect.WithMapKeyDims(new map<ж<array<plate>>, nint>{[rows] = 1}, 2)[Ꮡo.ᏑRows.ΔInlineArray<plate>()], GoReflect.WithMapKeyDims(new map<ж<array<plate>>, nint>{[Ꮡo.ᏑRows.ΔInlineArray<plate>()] = 1}, 2)[rows], AreEqual(((any)rows.OrTypedNil(2L)), ((any)(Ꮡo.ᏑRows.ΔInlineArray<plate>()))),
            nums == Ꮡo.ᏑNums.ΔInlineArray<int32>(), @unsafe.Pointer.ToArrayOf<rivet>(at(36), 2) == Ꮡo.ᏑTail.ΔInlineArray<rivet>(), @unsafe.Pointer.ToArray<int32>(at(20), 3) == Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(1).ᏑA.ΔInlineArray<int32>(), @unsafe.Pointer.To<plate>(at(20)) == Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(1));
        rows.Value[1].N++;
        rows.Value[0].A[2]++;
        nums.ElementRef(3)++;
        fmt.Println(o);
    }
    var first = array<plate>.AliasPointer(Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(0), 2);
    fmt.Println(first == Ꮡo.ᏑRows.ΔInlineArray<plate>(), Ꮡo.ᏑRows.ΔInlineArray<plate>() == first, @unsafe.Pointer.ToArray<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(1)), 3) == Ꮡo.ᏑRows.ΔInlineArray<plate>().at<plate>(1).ᏑA.ΔInlineArray<int32>());
}

internal static readonly ж<hull> ᏑpkgHull = new StaticBox<hull>(new hull());
internal static ref hull pkgHull => ref ((StaticBox<hull>)ᏑpkgHull).ValueSlot;
internal static readonly ж<deck> ᏑpkgDeck = new StaticBox<deck>(new deck());
internal static ref deck pkgDeck => ref ((StaticBox<deck>)ᏑpkgDeck).ValueSlot;

internal static void offsets() {
    ref var o = ref heap(new hull(), out var Ꮡo);
    hullOffsets("local", Ꮡo);
    hullOffsets("new", @new<hull>());
    hullOffsets("pkg", ᏑpkgHull);
    var s = new slice<hull>(3, () => new());
    hullOffsets("elem", Ꮡ(s, 1));
    fmt.Println(s[0], s[2]);
    ref var d = ref heap(new deck(), out var Ꮡd);
    deckOffsets("deck", Ꮡd);
    deckOffsets("deck new", @new<deck>());
    deckOffsets("deck pkg", ᏑpkgDeck);
    var t = new slice<deck>(3, () => new());
    deckOffsets("deck elem", Ꮡ(t, 1));
    fmt.Println(t[0], t[2]);
}

} // end main_package
