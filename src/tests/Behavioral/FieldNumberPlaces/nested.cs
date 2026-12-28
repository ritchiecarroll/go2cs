namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct cell {
    [FieldOffset(0)] internal array3<int32> a;
    [FieldOffset(12)] internal int32 n;
}

[global::go.golib.GoInlineLayout(Size = 48, Align = 8), StructLayout(LayoutKind.Explicit, Size = 48)] partial struct mid {
    [FieldOffset(0)] internal int32 g;
    [FieldOffset(4)] internal array2<cell> c;
    [FieldOffset(40)] internal int64 h;
}

partial struct outer {
    internal @string s;
    internal int32 x;
    internal array<mid> arr = new(2, () => new());
    internal array<cell> t = new(2, () => new());
    internal int64 z;
}

partial struct flat {
    internal int32 x;
    internal array<cell> rows = new(2, () => new());
    internal int64 y;
    internal array<mid> tail = new(2, () => new());
    internal int32 z;
}

partial struct place {
    internal @string name;
    internal uintptr off;
    internal Func<ж<outer>, @unsafe.Pointer> at;
    internal Func<@unsafe.Pointer, ж<outer>, bool> @is;
}

[GoLazy] partial class lazyᴛplaces { internal static slice<place> places = new place[]{
    new("o", 0, [GoFunc("init.func1")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o), [GoFunc("init.func2")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<outer>(p) == o),
    new("x", 16, [GoFunc("init.func3")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.Ꮡx), [GoFunc("init.func4")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<int32>(p) == o.Ꮡx),
    new("arr", 24, [GoFunc("init.func5")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.Ꮡarr), [GoFunc("init.func6")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.ToArrayOf<mid>(p, 2) == o.Ꮡarr),
    new("arr[1]", 72, [GoFunc("init.func7")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡarr, 1)), [GoFunc("init.func8")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<mid>(p) == o.at(outer.Ꮡarr, 1)),
    new("arr[0].c[1]", 44, [GoFunc("init.func9")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡarr, 0).Ꮡc.ΔInlineArray<cell>().at<cell>(1)), [GoFunc("init.func10")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<cell>(p) == o.at(outer.Ꮡarr, 0).Ꮡc.ΔInlineArray<cell>().at<cell>(1)),
    new("arr[1].c", 76, [GoFunc("init.func11")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡarr, 1).Ꮡc.ΔInlineArray<cell>()), [GoFunc("init.func12")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.ToArrayOf<cell>(p, 2) == o.at(outer.Ꮡarr, 1).Ꮡc.ΔInlineArray<cell>()),
    new("arr[1].c[1].n", 104, [GoFunc("init.func13")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡarr, 1).Ꮡc.ΔInlineArray<cell>().at<cell>(1).Ꮡn), [GoFunc("init.func14")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<int32>(p) == o.at(outer.Ꮡarr, 1).Ꮡc.ΔInlineArray<cell>().at<cell>(1).Ꮡn),
    new("arr[1].h", 112, [GoFunc("init.func15")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡarr, 1).Ꮡh), [GoFunc("init.func16")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<int64>(p) == o.at(outer.Ꮡarr, 1).Ꮡh),
    new("t[0]", 120, [GoFunc("init.func17")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡt, 0)), [GoFunc("init.func18")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<cell>(p) == o.at(outer.Ꮡt, 0)),
    new("t[1].n", 148, [GoFunc("init.func19")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.at(outer.Ꮡt, 1).Ꮡn), [GoFunc("init.func20")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<int32>(p) == o.at(outer.Ꮡt, 1).Ꮡn),
    new("z", 152, [GoFunc("init.func21")] @unsafe.Pointer (ж<outer> o) => @unsafe.Pointer.FromPinnedBox(o.Ꮡz), [GoFunc("init.func22")] (@unsafe.Pointer p, ж<outer> o) => @unsafe.Pointer.To<int64>(p) == o.Ꮡz)
}.slice(); }

internal static void anyOrder(@string title, nint rounds, Func<nint, ж<outer>> fresh) {
    var seed = (uint32)1;
    nint asked = 0;
    nint wrong = 0;
    foreach (var round in range(rounds)) {
        var o = fresh(round);
        var order = new slice<nint>(len(places) * len(places) * 5);
        foreach (var i in range(len(order))) {
            seed ^= (uint32)((seed << 13));
            seed ^= (uint32)((seed >> 17));
            seed ^= (uint32)((seed << 5));
            nint j = (nint)(seed % (uint32)(i + 1));
            (order[i], order[j]) = (order[j], i);
        }
        foreach (var (_, k) in range(order)) {
            var (a, b) = (places[k / 5 % len(places)], places[k / 5 / len(places)]);
            var right = false;
            nint d = (nint)b.off - (nint)a.off;
            switch (k % 5) {
            case 0: {
                right = (uintptr)b.at(o) - (uintptr)a.at(o) == b.off - a.off;
                break;
            }
            case 1: {
                right = @unsafe.Add(a.at(o), d) == b.at(o);
                break;
            }
            case 2: {
                right = @unsafe.Add(@unsafe.Add(a.at(o), d), -d) == a.at(o);
                break;
            }
            case 3: {
                right = b.@is(@unsafe.Add(a.at(o), d), o);
                break;
            }
            case 4: {
                right = b.@is(@unsafe.Add(a.at(o), (uintptr)d), o);
                break;
            }}

            asked++;
            if (!right) {
                wrong++; if (wrong == 1) {
                    fmt.Println(title, "round", round, "question", k % 5, a.name, b.name);
                }
            }
        }
    }
    fmt.Println(title, asked, "asked", wrong, "wrong");
}

internal static readonly ж<array<outer>> ᏑpackageOuter = new StaticBox<array<outer>>(new array<outer>(8, () => new()));
internal static ref array<outer> packageOuter => ref ((StaticBox<array<outer>>)ᏑpackageOuter).ValueSlot;

internal partial struct nestedTables_holder /*dyn*/ {
    internal @string s;
    internal array<flat> arr = new(2, () => new());
}

internal static void nestedTables() {
    anyOrder("nested new", 8, [GoFunc("nestedTables.func1")] (nint _) => @new<outer>());
    anyOrder("nested var", 8, [GoFunc("nestedTables.func2")] (nint _) => {
        ref var o = ref heap(new outer(), out var Ꮡo);
        return Ꮡo;
    });
    anyOrder("nested element", 8, [GoFunc("nestedTables.func3")] (nint _) => Ꮡ(new slice<outer>(3, () => new()), 1));
    anyOrder("nested package", 8, [GoFunc("nestedTables.func4")] (nint i) => ᏑpackageOuter.at<outer>(i));

    foreach (var (i, f) in range(new Func<ж<numbers>, bool>[]{
        [GoFunc("nestedTables.func5")] (ж<numbers> o) => {
            @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(o.Ꮡrows.ΔInlineArray<row>().at<row>(1));
            return @unsafe.Add(@unsafe.Add(p, 16), -16) == p;
        },
        [GoFunc("nestedTables.func6")] (ж<numbers> o) => {
            @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(o.Ꮡrows.ΔInlineArray<row>().at<row>(0));
            return @unsafe.Add(@unsafe.Add(p, 32), -32) == p;
        },
        [GoFunc("nestedTables.func7")] (ж<numbers> o) => {
            @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(o.Ꮡtail.ΔInlineArray<row>().at<row>(0));
            return @unsafe.Add(@unsafe.Add(p, -16), 16) == p;
        }
    }.slice())) {
        fmt.Println("out and back", i, f(@new<numbers>()));
    }
    ref var h = ref heap(new nestedTables_holder(), out var Ꮡh);
    fmt.Println("elements", num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1)) - num(Ꮡh), num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1).Ꮡrows) - num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1)), num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1).at(flat.Ꮡtail, 1)) - num(Ꮡh.at(nestedTables_holder.Ꮡarr, 0)), num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1).at(flat.Ꮡrows, 1).Ꮡn) - num(Ꮡh.at(nestedTables_holder.Ꮡarr, 1)));
    var k = @new<nestedTables_holder>();
    fmt.Println("elements", num(k.at(nestedTables_holder.Ꮡarr, 1).at(flat.Ꮡrows, 1).Ꮡn) - num(k.at(nestedTables_holder.Ꮡarr, 1)), num(k.at(nestedTables_holder.Ꮡarr, 1).Ꮡrows) - num(k.at(nestedTables_holder.Ꮡarr, 1)), num(k.at(nestedTables_holder.Ꮡarr, 1)) - num(k));

    var q = @new<nestedTables_holder>();
    var s = q.arr[0].tail[..];
    fmt.Println("slice", num(Ꮡ(s, 1)) - num(q.at(nestedTables_holder.Ꮡarr, 0).Ꮡtail), @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)) == @unsafe.Pointer.FromPinnedBox(q.at(nestedTables_holder.Ꮡarr, 0).at(flat.Ꮡtail, 1)), Ꮡ(s, 1) == q.at(nestedTables_holder.Ꮡarr, 0).at(flat.Ꮡtail, 1));
}

} // end main_package
