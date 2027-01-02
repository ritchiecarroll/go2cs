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

[global::go.golib.GoInlineLayout(Size = 304, Align = 8), StructLayout(LayoutKind.Explicit, Size = 304)] partial struct sheet {
    [FieldOffset(0)] public int16 H;
    [FieldOffset(8)] public array4<cell> Arr;
    [FieldOffset(104)] [GoInlineArrayNamed<array<array<int32>>>] public array3<array2<int32>> Mat;
    [FieldOffset(128)] public array3<cell> Nam;
    [FieldOffset(200)] public int64 Z;
    [FieldOffset(208)] [GoInlineArrayNamed<array<array<cell>>>] public array2<array2<cell>> Back;
}

partial struct way {
    internal @string name;
    internal Func<ж<sheet>, ж<array<array<int32>>>> of;
}

internal static @unsafe.Pointer at(uintptr u) { return (@unsafe.Pointer)u; }

internal static reflect.Value field(ж<sheet> x) { return reflect.ValueOf(x.OrTypedNil()).Elem().FieldByName("Mat"); }

internal static UntypedInt offset => 104;

[GoLazy] partial class lazyᴛways { internal static slice<way> ways = new way[]{
    new("moved from the struct", [GoFunc("init.func1")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), offset), 3, 2)),
    new("the struct's number", [GoFunc("init.func2")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(at((uintptr)x + (uintptr)offset), 3, 2)),
    new("reflect", [GoFunc("init.func3")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => field(x).Addr().Interface()._<ж<array<array<int32>>>>(3, 2)),
    new("UnsafePointer", [GoFunc("init.func4")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(field(x).Addr().UnsafePointer(), 3, 2)),
    new("UnsafeAddr", [GoFunc("init.func5")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => @unsafe.Pointer.ToArrayOf<array<int32>>(at(field(x).UnsafeAddr()), 3, 2)),
    new("converted", [GoFunc("init.func6")] [return: GoSigDims("func()([3][2])")] (ж<sheet> x) => field(x).Addr().Interface()._<ж<array<array<int32>>>>(3, 2))
}.slice(); }

internal static partial void main() {
    fmt.Println("offset:", field(@new<sheet>()).Addr().Pointer() != 0, /* unsafe.Offsetof(sheet{}.Z) */ (uintptr)200 - /* unsafe.Offsetof(sheet{}.Nam) */ (uintptr)128, (nint)(offset));

    foreach (var (_, a) in range(ways)) {
        foreach (var (_, b) in range(ways)) {
            var (xΔ1, yΔ1, zΔ1, u, v) = (@new<sheet>(), @new<sheet>(), @new<sheet>(), @new<sheet>(), @new<sheet>());
            a.of(v).Value[1][1] = 7;

            fmt.Println(a.name, "and", b.name + ":", a.of(xΔ1) == b.of(xΔ1), @unsafe.Pointer.FromPinnedBox(a.of(yΔ1)) == @unsafe.Pointer.FromPinnedBox(b.of(yΔ1)),
                (uintptr)a.of(zΔ1) == (uintptr)b.of(zΔ1), (GoReflect.WithMapKeyDims(new map<ж<array<array<int32>>>, bool>{[a.of(u)] = true}, 3, 2))[b.of(u)],
                b.of(v).Value[1][1], ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(v), offset + 12)));
        }

        var (xΔ2, y, z) = (@new<sheet>(), @new<sheet>(), @new<sheet>());
        z.Nam[0].A = 9;

        fmt.Println(a.name + ":", (uintptr)a.of(xΔ2) - (uintptr)xΔ2 == offset,
            @unsafe.Pointer.FromPinnedBox(a.of(y).at<array<int32>>(1).at<int32>(1)) == @unsafe.Add(@unsafe.Pointer.FromPinnedBox(y), offset + 12), ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(a.of(z)), 24)));
    }

    var x = @new<sheet>();
    var whole = ways[2].of(x);
    var rows = field(x).Slice(0, 3).Interface()._<slice<array<int32>>>(2);
    fmt.Println("slice:", Ꮡ(array<array<int32>>.Alias(rows, 3)) == whole, @unsafe.Pointer.FromPinnedBox(Ꮡ(rows, 1)) == @unsafe.Add(@unsafe.Pointer.FromPinnedBox(x), offset + 8));
    rows[2].Assign(array<int32>([8, 9]));
    fmt.Println("through the slice:", x.Mat.ΔSelect(static Δe1 => Δe1.ΔCopy()));
    whole.Assign(new array<int32>[]{array<int32>(2, [1]), array<int32>(2, [2]), array<int32>(2, [3])}.array());
    fmt.Println("the whole:", x.Mat.ΔSelect(static Δe1 => Δe1.ΔCopy()), rows.OrTypedNil(2L));
}

} // end main_package
