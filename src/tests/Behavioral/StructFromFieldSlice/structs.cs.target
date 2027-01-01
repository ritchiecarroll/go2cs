namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using nodes = StructFromFieldSlice.nodes_package;
using StructFromFieldSlice;

partial class main_package {

partial struct Row {
    internal array<array<int32>> rows = new(3, () => new(4));
    internal @string name;
}

partial struct Ring {
    internal nint size;
    internal array<byte> buf = new(8);
    internal ж<Ring> tail;
}

partial struct Digest /*[4]uint32*/;

internal static slice<uint32> inPlace(this ж<Digest> Ꮡd) { return global::go.SliceExtensions.inPlace(Ꮡd).Value[..]; }

partial struct Hash {
    internal Digest d;
    internal @string name;
}

internal static slice<uint32> words(this ж<Hash> Ꮡh) { return global::go.SliceExtensions.inPlace(Ꮡh.Ꮡd).Value[..]; }

partial struct Pair<T> {
    internal array<T> both = new(2);
    internal @string note;
}

internal static ж<Pair<T>> pairOf<T>(ж<T> p) { return p.Reinterpret<T, Pair<T>>(); }

partial struct Cell {
    internal int32 a, b;
}

partial struct Grid {
    internal array<Cell> cells = new(2);
    internal @string label;
}

internal static slice<Cell> Δslice⁔(/*this*/ ж<Grid> Ꮡg, nint lo, nint hi, nint max) { return Ꮡg.Ꮡcells.inPlace().slice(lo, hi, max); }

internal static readonly ж<Row> Ꮡglobal = new StaticBox<Row>(new Row());
internal static ref Row global => ref ((StaticBox<Row>)Ꮡglobal).ValueSlot;

internal static ж<Ring> ring(ж<byte> b) {
    return @unsafe.Pointer.To<Ring>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(b), -(nint)/* unsafe.Offsetof(Ring{}.buf) */ (uintptr)8));
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "PANIC", e);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void structs() {
    @try("method", [GoFunc("structs.func1")] () => {
        var n = Ꮡ(new nodes.Node(Tag: "m"));
        var s = n.All();
        fmt.Println("method", nodes.Of(Ꮡ(s, 0)) == n, nodes.Of(Ꮡ(s, 0)).Tag);
    });
    @try("local", [GoFunc("structs.func2")] () => {
        ref var n = ref heap(new nodes.Node(), out var Ꮡn);
        n.Tag = "l";
        var s = Ꮡn.ᏑCells.inPlace().slice();
        s[1] = 7;
        nodes.Of(Ꮡ(s, 0)).Tag += "x"u8;
        fmt.Println("local", n.Tag, n.Cells[1]);
    });
    @try("value receiver", [GoFunc("structs.func3")] () => {
        var n = new nodes.Node(Cells: array<int32>([1, 2, 3, 4]));
        var s = n.Tail();
        s[0] = 9;
        fmt.Println("value receiver", s, n.Cells);
    });
    @try("rows", [GoFunc("structs.func4")] () => {
        var r = Ꮡ(new Row(name: "r"));
        var s = GoReflect.WithElemDims(r.Ꮡrows.inPlace().slice(), 4);
        var t = s[0][..];
        var u = r.at(Row.Ꮡrows, 0).inPlace().slice(0, 2);
        fmt.Println("rows", Ꮡ(s, 0).Reinterpret<array<int32>, Row>() == r, (Ꮡ(t, 0).Reinterpret<int32, Row>()).name, (Ꮡ(u, 0).Reinterpret<int32, Row>()).name);
    });
    @try("row up", [GoFunc("structs.func5")] () => {
        var r = Ꮡ(new Row(name: "up"));
        var u = r.at(Row.Ꮡrows, 2).inPlace().slice(1);
        fmt.Println("row up", (@unsafe.Pointer.To<Row>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(u, 0)), -36))).name);
    });
    @try("global", [GoFunc("structs.func6")] () => {
        global.name = "g";
        var s = GoReflect.WithElemDims(Ꮡglobal.Ꮡrows.inPlace().slice(), 4);
        fmt.Println("global", (Ꮡ(s, 0).Reinterpret<array<int32>, Row>()).name);
    });
    @try("behind", [GoFunc("structs.func7")] () => {
        var r = Ꮡ(new Ring(size: 3));
        var s = r.Ꮡbuf.inPlace().slice(0, 0);
        s = append(s, (byte)1, (byte)2);
        var evalᴛ1 = ring(Ꮡ(s, 0));
        var evalᴛ2 = ring(Ꮡ(s, 0));
        fmt.Println("behind", evalᴛ1.size, evalᴛ2 == r);
    });
    @try("defined", [GoFunc("structs.func8")] () => {
        var h = Ꮡ(new Hash(name: "h"));
        var s = h.words();
        var t = global::go.SliceExtensions.inPlace(h.Ꮡd).Value[1..3];
        s[1] = 5;
        var evalᴛ3 = h.Ꮡd.inPlace();
        fmt.Println("defined", (Ꮡ(s, 0).Reinterpret<uint32, Hash>()).name, t, len(evalᴛ3), @unsafe.Pointer.To<Hash>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(t, 0)), -4)) == h);
    });
    @try("generic", [GoFunc("structs.func9")] () => {
        var p = Ꮡ(new Pair<int64>(note: "i"));
        var s = p.Ꮡboth.inPlace().slice();
        ref var q = ref heap<Pair<@string>>(new Pair<@string>(note: "s"), out var Ꮡq);
        var t = Ꮡq.Ꮡboth.inPlace().slice();
        var evalᴛ4 = pairOf(Ꮡ(s, 0));
        var evalᴛ5 = pairOf(Ꮡ(t, 0));
        fmt.Println("generic", evalᴛ4.note, evalᴛ5.note);
    });
    @try("max", [GoFunc("structs.func10")] () => {
        var g = Ꮡ(new Grid(label: "c"));
        var s = g.Δslice(0, 1, 2);
        s = append(s, new Cell(3, 4));
        fmt.Println("max", (Ꮡ(s, 0).Reinterpret<Cell, Grid>()).label, g.cells, cap(s), Ꮡ(s, 0).Ꮡa.Reinterpret<int32, Grid>() == g);
    });
    @try("nil", [GoFunc("structs.func11")] () => {
        ж<Grid> g = default;
        fmt.Println(len(g.Ꮡcells.inPlace().slice()));
    });
    @try("bounds", [GoFunc("structs.func12")] () => {
        var g = Ꮡ(new Grid());
        nint n = 3;
        fmt.Println(len(g.Ꮡcells.inPlace().slice(n)));
    });
    @try("copy", [GoFunc("structs.func13")] () => {
        ref var g = ref heap<Grid>(new Grid(label: "one"), out var Ꮡg);
        var s = Ꮡg.Ꮡcells.inPlace().slice();
        ref var h = ref heap<Grid>(g.ΔClone(), out var Ꮡh);
        h.label = "two";
        var u = Ꮡh.Ꮡcells.inPlace().slice();
        fmt.Println("copy", (Ꮡ(s, 0).Reinterpret<Cell, Grid>()).label, (Ꮡ(u, 0).Reinterpret<Cell, Grid>()).label);
    });
    @try("range and copy", [GoFunc("structs.func14")] () => {
        var g = Ꮡ(new Grid(label: "rc"));
        copy(g.Ꮡcells.inPlace().slice(), slice<Cell>([new(1, 2), new(3, 4)]));
        foreach (var (i, c) in range(g.Ꮡcells.inPlace().slice())) {
            fmt.Print(i, c, " ");
        }
        fmt.Println(len(g.Ꮡcells.inPlace().slice(1)), cap(g.Ꮡcells.inPlace().slice(0, 1)));
    });
    @try("map and field slice", [GoFunc("structs.func15")] () => {
        var m = new map<@string, ж<Grid>>{["a"] = Ꮡ(new Grid(label: "ma"))};
        var s = m["a"].Ꮡcells.inPlace().slice();
        fmt.Println("map", (Ꮡ(s, 0).Reinterpret<Cell, Grid>()).label);
    });
}

} // end main_package
