namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using weak = weak_package;

partial class main_package {

partial struct rec {
    internal int64 a;
    internal @string name;
    internal int32 b;
}
partial struct own {
    internal int32 x;
    internal rec m;
    internal array<@string> s = new(2);
}
partial struct eface {
    internal uintptr _;
    internal @unsafe.Pointer data;
}

internal static ж<byte> word(any iʗp) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    return @unsafe.Pointer.To<byte>((Ꮡi.Reinterpret<any, eface>()).data);
}

internal static partial void @try(@string n, Func<bool> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(n, "panic", r);
        }
    }, ref ᒐ);
    fmt.Println(n, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void equalPointers() {
    var o = Ꮡ(new own());
    var oʗ1 = o;
    @try("direct x", [GoFunc("equalPointers.func1")] () => oʗ1.Ꮡx.Reinterpret<int32, byte>() == oʗ1.Reinterpret<own, byte>());
    var oʗ2 = o;
    @try("direct m", [GoFunc("equalPointers.func2")] () => oʗ2.Ꮡm.Reinterpret<rec, byte>() == oʗ2.Ꮡm.Reinterpret<rec, byte>());
    var oʗ3 = o;
    @try("direct m.a", [GoFunc("equalPointers.func3")] () => oʗ3.Ꮡm.Ꮡa.Reinterpret<int64, byte>() == oʗ3.Ꮡm.Reinterpret<rec, byte>());
    var oʗ4 = o;
    @try("direct m.name", [GoFunc("equalPointers.func4")] () => oʗ4.Ꮡm.Ꮡname.Reinterpret<@string, byte>() == oʗ4.Ꮡm.Ꮡname.Reinterpret<@string, byte>());
    var oʗ5 = o;
    @try("direct m.b", [GoFunc("equalPointers.func5")] () => oʗ5.Ꮡm.Ꮡb.Reinterpret<int32, byte>() == oʗ5.Ꮡm.Ꮡb.Reinterpret<int32, byte>());
    var oʗ6 = o;
    @try("direct s", [GoFunc("equalPointers.func6")] () => oʗ6.Ꮡs.Reinterpret<array<@string>, byte>() == oʗ6.at(own.Ꮡs, 0).Reinterpret<@string, byte>());
    var oʗ7 = o;
    @try("direct s1", [GoFunc("equalPointers.func7")] () => oʗ7.at(own.Ꮡs, 1).Reinterpret<@string, byte>() == oʗ7.at(own.Ꮡs, 1).Reinterpret<@string, byte>());
    var oʗ8 = o;
    @try("word o", [GoFunc("equalPointers.func8")] () => word(oʗ8.OrTypedNil()) == word(oʗ8.OrTypedNil()));
    var oʗ9 = o;
    @try("word x", [GoFunc("equalPointers.func9")] () => word(oʗ9.Ꮡx) == word(oʗ9.OrTypedNil()));
    var oʗ10 = o;
    @try("word m", [GoFunc("equalPointers.func10")] () => word(oʗ10.Ꮡm) == word(oʗ10.Ꮡm));
    var oʗ11 = o;
    @try("word m.a", [GoFunc("equalPointers.func11")] () => word(oʗ11.Ꮡm.Ꮡa) == word(oʗ11.Ꮡm));
    var oʗ12 = o;
    @try("word m.name", [GoFunc("equalPointers.func12")] () => word(oʗ12.Ꮡm.Ꮡname) == word(oʗ12.Ꮡm.Ꮡname));
    var oʗ13 = o;
    @try("word s", [GoFunc("equalPointers.func13")] () => word(oʗ13.Ꮡs) == word(oʗ13.at(own.Ꮡs, 0)));
    var oʗ14 = o;
    @try("word s1", [GoFunc("equalPointers.func14")] () => word(oʗ14.at(own.Ꮡs, 1)) == word(oʗ14.at(own.Ꮡs, 1)));
}

partial struct row /*[3]int64*/;
partial struct grid {
    internal @string name;
    internal array<row> rows = new(2);
    internal array<byte> b = new(4);
}

internal static void gc() {
    for (nint i = 0; i < 4; i++) {
        runtime.GC();
    }
}

internal static /*[4]*/ array<int64> fill() { return array<int64>([9, 8, 7, 6]); }

internal static readonly ж<array<int64>> Ꮡpkg = new StaticBox<array<int64>>(new array<int64>(4));
internal static ref array<int64> pkg => ref ((StaticBox<array<int64>>)Ꮡpkg).ValueSlot;

internal static void assignedArrays() {
    ref var a = ref heap(new array<int64>(4), out var Ꮡa);
    var p = Ꮡa;
    var w = weak.Make<array<int64>>(p);
    var we = weak.Make<int64>(Ꮡa.at<int64>(1));
    a.Assign(array<int64>([1, 2, 3, 4]));
    gc();
    fmt.Println("variable", w == weak.Make<array<int64>>(p), w == weak.Make<array<int64>>(Ꮡa), w.Value() == p, we == weak.Make<int64>(Ꮡa.at<int64>(1)), we == weak.Make<int64>(p.at<int64>(1)), we.Value() != nil && we.Value().Value == 2);
    var b = fill();
    a.Assign(b);
    gc();
    fmt.Println("copied", w == weak.Make<array<int64>>(p), w.Value() == p, we == weak.Make<int64>(Ꮡa.at<int64>(1)), we.Value() != nil && we.Value().Value == 8);
    p.Assign(fill());
    (var aᴛ1, var bᴛ1) = (b.Clone(), a.Clone());
    a.Assign(aᴛ1);
    b.Assign(bᴛ1);
    gc();
    fmt.Println("swapped", w == weak.Make<array<int64>>(p), w.Value() == p, we == weak.Make<int64>(Ꮡa.at<int64>(1)));
    foreach (var (i, vᴛ1) in range(GoReflect.WithElemDims(new array<int64>[]{array<int64>(4, [1]), array<int64>(4, [2])}.slice(), 4))) {
        var xΔ1 = vᴛ1.Clone();

        a.Assign(xΔ1);
        gc();
        fmt.Println("range", i, w == weak.Make<array<int64>>(p), w.Value() == p, we == weak.Make<int64>(Ꮡa.at<int64>(1)));
    }
    var g = Ꮡ(new grid(name: "g"));
    var wr = weak.Make<row>(g.at(grid.Ꮡrows, 1));
    var wa = weak.Make<array<row>>(g.Ꮡrows);
    var wb = weak.Make<array<byte>>(g.Ꮡb);
    g.rows[1].Assign(new row(new int64[]{1, 2, 3}.array()));
    g.b.Assign(array<byte>(4, [1, 2]));
    gc();
    fmt.Println("fields", wr == weak.Make<row>(g.at(grid.Ꮡrows, 1)), wa == weak.Make<array<row>>(g.Ꮡrows), wb == weak.Make<array<byte>>(g.Ꮡb), wr.Value() == g.at(grid.Ꮡrows, 1), wa.Value() == g.Ꮡrows, wb.Value() == g.Ꮡb);
    g.Value.AssignFrom(new grid(name: "h"));
    gc();
    fmt.Println("whole", wr == weak.Make<row>(g.at(grid.Ꮡrows, 1)), wa == weak.Make<array<row>>(g.Ꮡrows), wb == weak.Make<array<byte>>(g.Ꮡb), wr.Value() == g.at(grid.Ꮡrows, 1), wa.Value() == g.Ꮡrows, wb.Value() == g.Ꮡb);
    var n = Ꮡ(new array<int64>(4));
    var x = weak.Make<byte>(n.Reinterpret<array<int64>, byte>());
    n.Assign(fill());
    gc();
    fmt.Println("new", x == weak.Make<byte>(n.Reinterpret<array<int64>, byte>()), x.Value() == n.at<int64>(0).Reinterpret<int64, byte>());
    var pw = weak.Make<array<int64>>(Ꮡpkg);
    pkg.Assign(fill());
    gc();
    fmt.Println("package", pw == weak.Make<array<int64>>(Ꮡpkg), pw.Value() == Ꮡpkg);
    var s = a[..2];
    var sw = weak.Make<array<int64>>(Ꮡ(array<int64>.Alias(s, 2)));
    a.Assign(fill());
    gc();
    fmt.Println("slice", sw == weak.Make<array<int64>>(Ꮡ(array<int64>.Alias(a[..], 2))), sw.Value() == Ꮡ(array<int64>.Alias(s, 2)), s[0]);
    runtime.KeepAlive(g.OrTypedNil());
    runtime.KeepAlive(n.OrTypedNil(4L));
}

} // end main_package
