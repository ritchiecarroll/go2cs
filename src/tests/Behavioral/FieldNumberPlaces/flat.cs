namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

/*[3][4]*/ partial struct matrix /*[3]array<nint>*/;

partial struct Δrecord {
    internal @string name;
    internal array<int32> v = new(2);
    internal int32 n;
}

internal static ж<matrix> fill(ж<matrix> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    foreach (var i in range(/* m */ 3)) {
        foreach (var j in range(/* m[i] */ 4)) {
            m[i][j] = i * 4 + j;
        }
    }
    return Ꮡm;
}

internal static nint /*sum*/ walk(ж<nint> p) {
    nint sum = default;

    for (nint i = 0; i < 12; i++) {
        sum = sum * 3 + ~@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), i * 8));
    }
    return sum;
}

internal static readonly ж<matrix> ᏑpkgMatrix = new StaticBox<matrix>(default(matrix));
internal static ref matrix pkgMatrix => ref ((StaticBox<matrix>)ᏑpkgMatrix).ValueSlot;

internal partial struct flatWalks_type /*dyn*/ {
    internal @string name;
    internal matrix m;
}

internal static void flatWalks() {
    ref var local = ref heap(new matrix(), out var Ꮡlocal);
    fmt.Println("flat", walk(fill(Ꮡlocal).at<array<nint>>(0).at<nint>(0)), walk(fill(ᏑpkgMatrix).at<array<nint>>(0).at<nint>(0)), walk(fill(@new<matrix>()).at<array<nint>>(0).at<nint>(0)));

    var rows = GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(4)), 4);
    copy(rows, GoReflect.WithElemDims(fill(@new<matrix>()).Value[..], 4));
    fmt.Println("rows of a slice", walk(Ꮡ(rows, 0).at<nint>(0)));

    var @in = @new<flatWalks_type>();
    fill(@in.of(flatWalks_type.Ꮡm));
    fmt.Println("in a struct", walk(@in.of(flatWalks_type.Ꮡm).at<array<nint>>(0).at<nint>(0)));

    var m = fill(@new<matrix>());
    (@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(m.at<array<nint>>(0).at<nint>(1)), 32))).Value = 100;
    fmt.Println("stored", m.Value[1][1], ~@unsafe.Pointer.To<nint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(m.at<array<nint>>(2).at<nint>(0)), -8)));

    var names = Ꮡ(new array<array<@string>>(3, () => new(2)));
    names.Value[1][1] = "x";
    fmt.Println("strings", ~@unsafe.Pointer.To<@string>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(names.at<array<@string>>(0).at<@string>(1)), 32)));

    var cube = Ꮡ(new array<array<array<int32>>>(2, () => new(2, () => new(2))));
    cube.Value[1][0][1] = 9;
    fmt.Println("cube", ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(cube.at<array<array<int32>>>(0).at<array<int32>>(0).at<int32>(0)), 20)));

    var cells = slice<Δrecord>([new(n: 1), new(name: "next", n: 2)]);
    nint size = (nint)/* unsafe.Sizeof(cells[0]) */ (uintptr)32;
    fmt.Println("cells", ~@unsafe.Pointer.To<int32>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(cells, 0).at(main_package.Δrecord.Ꮡv, 1)), size + 4)), ~@unsafe.Pointer.To<@string>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(cells, 0).Ꮡn), size - 24)));
}

} // end main_package
