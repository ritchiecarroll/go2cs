namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 24, Align = 8), StructLayout(LayoutKind.Explicit, Size = 24)] public partial struct cell {
    [FieldOffset(0)] public int32 A;
    [FieldOffset(4)] public int16 B;
    [FieldOffset(8)] public array2<uint64> C;
}

[global::go.golib.GoInlineLayout(Size = 208, Align = 8), StructLayout(LayoutKind.Explicit, Size = 208)] partial struct sheet {
    [FieldOffset(0)] public int16 H;
    [FieldOffset(8)] public array4<cell> Arr;
    [FieldOffset(104)] [GoInlineArrayNamed<array<array<int32>>>] public array3<array2<int32>> Mat;
    [FieldOffset(128)] public array3<cell> Nam;
    [FieldOffset(200)] public int64 Z;
}

partial struct row /*[2]int32*/;

internal static UntypedInt offset => 104;

internal static ж<sheet> laid() {
    var b = new slice<uint64>(48);
    foreach (var i in range(len(b))) {
        b[i] = (uint64)(i + 1) * 0x0101010101010101UL;
    }
    return Ꮡ(b, 0).Reinterpret<uint64, sheet>();
}

internal static @unsafe.Pointer at(uintptr u) { return (@unsafe.Pointer)u; }

partial struct way {
    internal @string name;
    internal Func<ж<sheet>, ж<array<array<int32>>>> of;
}

[GoLazy] partial class lazyᴛways { internal static slice<way> ways = new way[]{
    new("reflect", [GoFunc("init.func1")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("Mat").Addr().Interface()._<ж<array<array<int32>>>>(3, 2)),
    new("moved", [GoFunc("init.func2")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), offset), 3, 2)),
    new("number", [GoFunc("init.func3")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(at((uintptr)x + (uintptr)offset), 3, 2))
}.slice(); }

internal static partial void compare(@string what, ж<sheet> x, way a, way b) {
    var (p, q) = (a.of(x), b.of(x));
    var same = slice<any>([p == q, AreEqual(((any)p.OrTypedNil(3L, 2L)), ((any)q.OrTypedNil(3L, 2L))), new map<any, nint>{[p.OrTypedNil(3L, 2L)] = 1}[q.OrTypedNil(3L, 2L)], @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(q),
        (uintptr)p == (uintptr)q, (uintptr)p - (uintptr)x]);
    p.Value[1][1] = 77;
    q.Value[2].Assign(array<int32>([5, 6]));
    fmt.Println(what, a.name, b.name, same, p.Value.Clone(), q.Value[1][1], p.Value[2] == q.Value[2]);
}

internal static partial void main() {
    foreach (var (_, a) in range(ways)) {
        foreach (var (_, b) in range(ways)) {
            compare("new", laid(), a, b);
        }
    }

    var x = laid();
    foreach (var _ᴛ1 in range(2)) {
        foreach (var (_, a) in range(ways)) {
            foreach (var (_, b) in range(ways)) {
                compare("same", x, b, a);
            }
        }
    }

    foreach (var i in range(3)) {
        var r = @unsafe.Pointer.ToArray<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), (nint)offset + 8 * i), 2);
        var nΔ1 = @unsafe.Pointer.To<row>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), (nint)offset + 8 * i));
        var v = reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("Mat").Index(i).Addr().Interface()._<ж<array<int32>>>(2);
        var evalᴛ1 = r == v;
        var evalᴛ2 = ways[1].of(x);
        fmt.Println("row", i, r.Value.Clone(), nΔ1.Value.Clone(), v.Value.Clone(), evalᴛ1, @unsafe.Pointer.FromPinnedBox(r) == @unsafe.Pointer.FromPinnedBox(evalᴛ2.at<array<int32>>(i)));
    }

    var m = ways[1].of(x);
    m.Assign(new array<int32>[]{array<int32>([1, 2]), array<int32>([3, 4]), array<int32>([5, 6])}.array());
    var c = m.Value.Clone();
    m.Value[0][0] = 9;
    var evalᴛ3 = ways[0].of(x);
    var evalᴛ4 = ways[2].of(x);
    fmt.Println("whole", c.Clone(), evalᴛ3.Value.Clone(), evalᴛ4.Value.Clone(), /* len(m) */ (nint)3, /* len(m[0]) */ (nint)2);

    ref var n = ref heap<array<int32>>(array<int32>([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]), out var Ꮡn);
    var two = @unsafe.Pointer.ToArrayOf<array<int32>>(@unsafe.Pointer.FromPinnedBox(Ꮡn), 3, 4);
    var three = @unsafe.Pointer.ToArrayOf<array<array<int32>>>(@unsafe.Pointer.FromPinnedBox(Ꮡn.at<int32>(0)), 2, 3, 2);
    two.Value[2][3] = 100;
    three.Value[0][1][0] = 200;
    fmt.Println("numbers", two.Value, three.Value, n);

    foreach (var (i, vᴛ1) in range(two.Value)) {
        var r = vᴛ1.Clone();

        r[0] = -1;
        two.Value[i][1]++;
    }
    fmt.Println("ranged", n);
}

} // end main_package
