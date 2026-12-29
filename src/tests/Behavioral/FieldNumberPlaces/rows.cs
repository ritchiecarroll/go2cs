namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct row {
    [FieldOffset(0)] internal array3<int32> a;
    [FieldOffset(12)] internal int32 n;
}

partial struct sheet {
    internal @string name;
    internal array<row> rows = new(2, () => new());
    internal array<row> tail = new(2, () => new());
    internal int64 n;
}

[global::go.golib.GoInlineLayout(Size = 128, Align = 4), StructLayout(LayoutKind.Explicit, Size = 128)] partial struct numbers {
    [FieldOffset(0)] internal array2<row> rows;
    [FieldOffset(32)] internal array2<row> tail;
    [FieldOffset(64)] internal array2<array2<row>> m;
}

internal static void rowNumbers(@string title, ж<sheet> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    var @base = (uintptr)Ꮡs;
    @unsafe.Pointer rows = @unsafe.Pointer.FromPinnedBox(Ꮡs.Ꮡrows);
    @unsafe.Pointer tail = @unsafe.Pointer.FromPinnedBox(Ꮡs.Ꮡtail);
    fmt.Println(title, "arrays", (uintptr)rows - @base, (uintptr)tail - @base, (uintptr)Ꮡs.Ꮡn - @base, (uintptr)tail - (uintptr)rows);
    fmt.Println(title, "elements", num(Ꮡs.at(sheet.Ꮡtail, 0)) - @base, num(Ꮡs.at(sheet.Ꮡtail, 1)) - @base, num(Ꮡs.at(sheet.Ꮡtail, 1).Ꮡn) - @base, num(Ꮡs.at(sheet.Ꮡtail, 1).Ꮡa.ΔInlineArray<int32>()) - @base, num(Ꮡs.at(sheet.Ꮡtail, 1).Ꮡa.ΔInlineArray<int32>().at<int32>(2)) - @base, num(Ꮡs.at(sheet.Ꮡrows, 1)) - (uintptr)rows);
    fmt.Println(title, "moved", (uintptr)@unsafe.Add(rows, 48) - @base, (uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs.at(sheet.Ꮡrows, 1)), 40) - @base, (uintptr)@unsafe.Add(tail, -8) - @base,
        (uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs), 64) == (uintptr)@unsafe.Add(rows, 48), (uintptr)@unsafe.Add(rows, 48) == (uintptr)Ꮡs.at(sheet.Ꮡtail, 1));
    var m = new map<uintptr, @string>{[@base + /* unsafe.Offsetof(s.tail) */ (uintptr)48] = "tail", [(uintptr)Ꮡs.at(sheet.Ꮡrows, 1)] = "row"};
    fmt.Println(title, "map", m[(uintptr)tail], m[(uintptr)rows + /* unsafe.Sizeof(row{}) */ (uintptr)16], m[@base + 32]);

    (@unsafe.Pointer.To<int32>(@unsafe.Add(rows, 28))).Value = 1;
    (@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs.at(sheet.Ꮡrows, 0)), 20))).Value = 2;
    (@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs.at(sheet.Ꮡrows, 1)), 16))).Value = 3;
    (@unsafe.Pointer.To<row>((@unsafe.Pointer)(@base + 64))).n = 4;
    (@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡs.at(sheet.Ꮡrows, 1)), 40))).Value = 5;
    (@unsafe.Pointer.To<int64>(@unsafe.Add(rows, 64))).Value = 6;
    fmt.Println(title, "stores", s);
}

internal static void rowsFirst(@string title, ж<numbers> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var @base = (uintptr)Ꮡo;
    var last = Ꮡo.Ꮡm.ΔInlineArray<array2<row>>().at<array2<row>>(1).ΔInlineArray<row>();
    last.Value[1].n = 1;
    fmt.Println(title, (uintptr)Ꮡo.Ꮡrows.ΔInlineArray<row>() - @base, (uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo.Ꮡrows.ΔInlineArray<row>()), 48) - @base,
        (uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo), 48) == (uintptr)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡo.Ꮡrows.ΔInlineArray<row>()), 48), (uintptr)Ꮡo.Ꮡtail.ΔInlineArray<row>().at<row>(1) - @base, o.m[1][1].n);
}

internal static readonly ж<sheet> ᏑpackageSheet = new StaticBox<sheet>(new sheet());
internal static ref sheet packageSheet => ref ((StaticBox<sheet>)ᏑpackageSheet).ValueSlot;
internal static readonly ж<numbers> ᏑpackageNumbers = new StaticBox<numbers>(new numbers());
internal static ref numbers packageNumbers => ref ((StaticBox<numbers>)ᏑpackageNumbers).ValueSlot;

internal static void rowTables() {
    rowNumbers("rows new", Ꮡ(new sheet(name: "s")));
    ref var s = ref heap(new sheet(), out var Ꮡs);
    rowNumbers("rows var", Ꮡs);
    rowNumbers("rows package", ᏑpackageSheet);
    var several = new slice<sheet>(3, () => new());
    rowNumbers("rows element", Ꮡ(several, 1));

    rowsFirst("first new", @new<numbers>());
    ref var o = ref heap(new numbers(), out var Ꮡo);
    rowsFirst("first var", Ꮡo);
    rowsFirst("first package", ᏑpackageNumbers);
    var more = new slice<numbers>(2, () => new());
    rowsFirst("first element", Ꮡ(more, 1));
}

} // end main_package
