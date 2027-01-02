namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct cell {
    internal int32 w;
    internal any t;
}
partial struct line {
    internal array<cell> c = new(3);
    internal nint n;
}
/*[2][1]*/ partial struct grid /*[2]array<line>*/;
partial struct @event {
    internal nint kind;
    internal @string who;
}
partial struct envelope {
    internal @event e;
    internal ж<envelope> next;
}

internal static readonly ж<array<grid>> Ꮡtable = new StaticBox<array<grid>>(new array<grid>(2));
internal static ref array<grid> table => ref ((StaticBox<array<grid>>)Ꮡtable).ValueSlot;

internal static void arrays() {
    @try("step", [GoFunc("arrays.func1")] () => {
        var t = Ꮡ(new line(n: 1));
        var p = @unsafe.Pointer.ToArrayOf<cell>(@unsafe.Pointer.FromPinnedBox(t.at(line.Ꮡc, 0).Ꮡw), 3);
        p.Value[2].w = 5;
        var evalᴛ1 = p == t.Ꮡc;
        var evalᴛ2 = ptr(@unsafe.Pointer.FromPinnedBox(t.at(line.Ꮡc, 0).Ꮡw));
        fmt.Println("step", evalᴛ1, t.c[2].w, @unsafe.Pointer.ToArrayOf<cell>(evalᴛ2, 3) == t.Ꮡc, t.at(line.Ꮡc, 0).Ꮡw.Reinterpret<int32, line>() == t);
        var v = Ꮡ(new array<array<line>>(2, () => new(1, () => new())));
        var q = @unsafe.Pointer.ToArrayOf<array<line>>(@unsafe.Pointer.FromPinnedBox(v.at<array<line>>(0).at<line>(0).at(line.Ꮡc, 0).Ꮡw), 2, 1);
        q.Value[1][0].n = 6;
        fmt.Println(q == v, v.Value[1][0].n, array<line>.AliasPointer(v.at<array<line>>(0).at<line>(0), 1) == v.at<array<line>>(0), @unsafe.Pointer.ToArrayOf<line>(@unsafe.Pointer.FromPinnedBox(v.at<array<line>>(0).at<line>(0).Ꮡc), 1) == v.at<array<line>>(0));
    });
    @try("defined", [GoFunc("arrays.func2")] () => {
        var v = Ꮡtable;
        var w = v.at<grid>(0).at<array<line>>(0).at<line>(0).at(line.Ꮡc, 0).Ꮡw;
        var g = @unsafe.Pointer.To<grid>(@unsafe.Pointer.FromPinnedBox(w));
        g.Value[1][0].n = 7;
        var evalᴛ3 = g == v.at<grid>(0);
        var evalᴛ4 = @unsafe.Pointer.ToArrayOf<grid>(@unsafe.Pointer.FromPinnedBox(w), 2) == v;
        var evalᴛ5 = @as<grid, int32>(w);
        fmt.Println("defined", evalᴛ3, table[0][1][0].n, evalᴛ4, evalᴛ5 == v.at<grid>(0));
        fmt.Println(@unsafe.Pointer.To<grid>((@unsafe.Pointer)(uintptr)w) == v.at<grid>(0), @unsafe.Pointer.To<grid>(reflect.ValueOf(w.OrTypedNil()).UnsafePointer()) == v.at<grid>(0));
        fmt.Println(@unsafe.Pointer.ToArrayOf<grid>((@unsafe.Pointer)(uintptr)v.at<grid>(0).at<array<line>>(0), 2) == v, @unsafe.Pointer.ToArrayOf<line>(reflect.ValueOf(v.at<grid>(0).at<array<line>>(0).at<line>(0).Ꮡc).UnsafePointer(), 1) == v.at<grid>(0).at<array<line>>(0));
        var u = v.at<grid>(1).at<array<line>>(0).at<line>(0).at(line.Ꮡc, 0).Ꮡw;
        fmt.Println(@unsafe.Pointer.To<grid>(@unsafe.Pointer.FromPinnedBox(u)) == v.at<grid>(1), @unsafe.Pointer.ToArrayOf<line>(@unsafe.Pointer.FromPinnedBox(u), 1) == v.at<grid>(1).at<array<line>>(0), @unsafe.Pointer.To<grid>(@unsafe.Pointer.FromPinnedBox(u)) == v.at<grid>(0));
    });
    @try("moved", [GoFunc("arrays.func3")] () => {
        var v = Ꮡtable;
        @unsafe.Pointer w = @unsafe.Pointer.FromPinnedBox(v.at<grid>(0).at<array<line>>(0).at<line>(0).at(line.Ꮡc, 0).Ꮡw);
        fmt.Println("moved", @unsafe.Pointer.To<grid>(@unsafe.Add(w, 0)) == v.at<grid>(0), @unsafe.Pointer.ToArrayOf<line>(@unsafe.Add(w, 0), 1) == v.at<grid>(0).at<array<line>>(0), @unsafe.Pointer.To<line>(@unsafe.Add(w, 0)) == v.at<grid>(0).at<array<line>>(0).at<line>(0));
        (@unsafe.Pointer.ToArrayOf<line>(@unsafe.Add(w, 0), 1)).Value[0].n = 8;
        fmt.Println(table[0][0][0].n);
    });
    @try("field", [GoFunc("arrays.func4")] () => {
        var e = Ꮡ(new @event(kind: 1, who: "a"));
        var p = @unsafe.Pointer.To<@event>(ptr(@unsafe.Pointer.FromPinnedBox(e.Ꮡkind)));
        p.who = "b";
        fmt.Println("field", p == e, e.Value, (@unsafe.Pointer.To<@event>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(e.Ꮡkind), 0))).who);
        var o = Ꮡ(new envelope(new @event(kind: 2), nil));
        (@unsafe.Pointer.To<envelope>(ptr(@unsafe.Pointer.FromPinnedBox(o.Ꮡe.Ꮡkind)))).next = o;
        fmt.Println(o.next == o, ~@unsafe.Pointer.To<@event>(ptr(@unsafe.Pointer.FromPinnedBox(o.Ꮡe.Ꮡkind))));
    });
}

} // end main_package
