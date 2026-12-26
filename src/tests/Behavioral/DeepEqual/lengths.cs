namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct rowHolder {
    public /*[3]*/ ж<array<@string>> F;
}

partial struct listHolder {
    public /*[3]*/ slice<array<nint>> L;
    public /*[3]*/ map</*[2]*/ array<nint>, array<nint>> M;
}

internal static any zeroAny<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    return (z).OrTypedNilOf<T, Tᴀ>();
}

private sealed class ᴀe3 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; }
private sealed class ᴀe3k2 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; public static nint[] KeyDims { get; } = [2]; }

internal partial struct sameZero_i<T> /*dyn*/ {
    public T F;
}

internal static bool sameZero<T, Tᴀ>(any direct)
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    var same = reflect.DeepEqual(direct, ((any)(z.ΔCopy()).OrTypedNilOf<T, Tᴀ>()));
    foreach (var (_, v) in range(slice<reflect.Value>([reflect.ValueOf(new sameZero_i<T>()).Field(0), reflect.ValueOf((new slice<T>(1, () => GoArrayZero.Of<T, Tᴀ>())).OrTypedNilOf<slice<T>, golib.ᴀelem<Tᴀ>>()).Index(0),
        reflect.ValueOf((new map<nint, T>{[1] = z.ΔCopy()}).OrTypedNilOf<map<nint, T>, golib.ᴀvalue<Tᴀ>>()).MapIndex(reflect.ValueOf((nint)1))]))) {
        same = same && reflect.DeepEqual(direct, v.Interface()) && reflect.DeepEqual(v.Interface(), direct);
    }
    return same;
}

private sealed class ᴀe2_3 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [2, 3]; }
private sealed class ᴀe3k2_3 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; public static nint[] KeyDims { get; } = [2, 3]; }
private sealed class ᴀk2 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] KeyDims { get; } = [2]; }

internal static void unknownLengths() {
    ж<array<@string>> none = ж<array<@string>>.NilBoxOfDims(3L);
    rowHolder h = default;
    var list = GoReflect.WithElemDims(new slice<ж<array<@string>>>(1), 3);
    var table = GoReflect.WithMapElemDims(new map<@string, ж<array<@string>>>{["a"] = default}, 3);

    fmt.Println("nil pointer, field", reflect.DeepEqual(none.OrTypedNil(3L), reflect.ValueOf(h).Field(0).Interface()));
    fmt.Println("nil pointer, element", reflect.DeepEqual(none.OrTypedNil(3L), reflect.ValueOf(list.OrTypedNil(3L)).Index(0).Interface()));
    fmt.Println("nil pointer, map", reflect.DeepEqual(none.OrTypedNil(3L), reflect.ValueOf(table.OrTypedNil(3L)).MapIndex(reflect.ValueOf("a")).Interface()));
    fmt.Println("nil pointer, generic", reflect.DeepEqual(zeroAny<ж<array<@string>>, ᴀe3>(), none.OrTypedNil(3L)));
    fmt.Println("nil pointer, in any", reflect.DeepEqual(slice<any>([none.OrTypedNil(3L)]), slice<any>([zeroAny<ж<array<@string>>, ᴀe3>()])));
    fmt.Println("nil pointer, set pointer", reflect.DeepEqual(zeroAny<ж<array<@string>>, ᴀe3>(), Ꮡ(new @string[]{}.array(3))));

    ref var lists = ref heap(new listHolder(), out var Ꮡlists);
    var made = reflect.New(reflect.TypeOf(lists)).Elem();
    var evalᴛ1 = zeroAny<slice<array<nint>>, ᴀe3>();
    fmt.Println("nil slice", reflect.DeepEqual(lists.L.OrTypedNil(3L), evalᴛ1), reflect.DeepEqual(made.Field(0).Interface(), lists.L.OrTypedNil(3L)));
    var evalᴛ2 = zeroAny<map<array<nint>, array<nint>>, ᴀe3k2>();
    fmt.Println("nil map", reflect.DeepEqual(lists.M.OrTypedNilKeyDims([2L], 3L), evalᴛ2), reflect.DeepEqual(made.Field(1).Interface(), lists.M.OrTypedNilKeyDims([2L], 3L)));
    fmt.Println("nil slice, empty slice", reflect.DeepEqual(zeroAny<slice<array<nint>>, ᴀe3>(), GoReflect.WithElemDims(new array<nint>[]{}.slice(), 3)));

    var row = Ꮡ(array<@string>(3, ["a"]));
    array<ж<array<@string>>> zero = new(2), last = new(2);
    last[1] = row;
    fmt.Println("array of pointers", reflect.DeepEqual(zero.Clone(), array<ж<array<@string>>>([none, none])), reflect.DeepEqual(last.Clone(), array<ж<array<@string>>>([none, row])),
        reflect.DeepEqual(last.Clone(), array<ж<array<@string>>>([none, Ꮡ(array<@string>(3, ["a"]))])), reflect.DeepEqual(last.Clone(), array<ж<array<@string>>>([none, Ꮡ(array<@string>(3, ["b"]))])));
    fmt.Println("array of pointers, one set", reflect.DeepEqual(zero.Clone(), last.Clone()), reflect.DeepEqual(zero.Clone(), array<ж<array<@string>>>(2, [row])));

    ж<array<@string>> four = ж<array<@string>>.NilBoxOfDims(4L);
    fmt.Println("other lengths", reflect.DeepEqual(none.OrTypedNil(3L), four.OrTypedNil(4L)), reflect.DeepEqual((slice<array<nint>>(default)).OrTypedNil(3L), (slice<array<nint>>(default)).OrTypedNil(4L)),
        reflect.DeepEqual(array<ж<array<@string>>>(2, [row]), array<ж<array<@string>>>(2, [Ꮡ(array<@string>(4, ["a"]))])), reflect.DeepEqual(Ꮡ(new nint[]{}.array(3)), Ꮡ(new nint[]{}.array(4))));
    fmt.Println("other types", reflect.DeepEqual(none.OrTypedNil(3L), zeroAny<ж<array<nint>>, ᴀe3>()), reflect.DeepEqual(zeroAny<slice<array<nint>>, ᴀe3>(), zeroAny<slice<slice<nint>>, ᴀnone>()));

    fmt.Println("pointer to a pointer", sameZero<ж<ж<array<nint>>>, ᴀe3>(ж<ж<array<nint>>>.NilBoxOfDims(3L)));
    fmt.Println("pointer to a slice", sameZero<ж<slice<array<nint>>>, ᴀe3>(ж<slice<array<nint>>>.NilBoxOfDims(3L)));
    fmt.Println("slice of slices of pointers", sameZero<slice<slice<ж<array<nint>>>>, ᴀe3>(((slice<slice<ж<array<nint>>>>)(default)).OrTypedNil(3L)));
    fmt.Println("slice of arrays of arrays", sameZero<slice<array<array<nint>>>, ᴀe2_3>(((slice<array<array<nint>>>)(default)).OrTypedNil(2L, 3L)));
    fmt.Println("pointer to a map", sameZero<ж<map<array<nint>, nint>>, ᴀk2>(ж<map<array<nint>, nint>>.NilBoxOfKeyDims([2L])));
    fmt.Println("slice of maps", sameZero<slice<map<array<nint>, nint>>, ᴀk2>(((slice<map<array<nint>, nint>>)(default)).OrTypedNilKeyDims([2L])));
    fmt.Println("map of maps", sameZero<map<@string, map<array<nint>, nint>>, ᴀnone>((map<@string, map<array<nint>, nint>>)default));
    fmt.Println("map of pointers", sameZero<map<array<array<nint>>, ж<array<nint>>>, ᴀe3k2_3>((((map<array<array<nint>>, ж<array<nint>>>)default)).OrTypedNilKeyDims([2L, 3L], 3L)));
    fmt.Println("channel", sameZero<channel<array<nint>>, ᴀe3>(channel<array<nint>>.Nil(ChanCargo.Of(null, new nint[] { 3 }))));
    fmt.Println("pointer to a channel", sameZero<ж<channel<array<nint>>>, ᴀe3>(ж<channel<array<nint>>>.NilBoxOfDims(3L)));
    fmt.Println("slice of channels", sameZero<slice<channel<array<nint>>>, ᴀe3>(((slice<channel<array<nint>>>)(default)).OrTypedNil(3L)));
    fmt.Println("map of channels", sameZero<map<array<nint>, channel<ж<array<nint>>>>, ᴀe3k2>((((map<array<nint>, channel<ж<array<nint>>>>)default)).OrTypedNilKeyDims([2L], 3L)));
    fmt.Println("func", sameZero<Func<array<nint>, array<nint>>, ᴀnone>(((Func<array<nint>, array<nint>>)(default)).OrTypedNilFunc()));
    fmt.Println("pointer to a func", sameZero<ж<Action<ж<array<nint>>>>, ᴀnone>((ж<Action<ж<array<nint>>>>)nil));
    fmt.Println("slice of funcs", sameZero<slice<Action<slice<array<nint>>>>, ᴀnone>((slice<Action<slice<array<nint>>>>)(default)));
    fmt.Println("map of funcs", sameZero<map<@string, Func<array<nint>>>, ᴀnone>((map<@string, Func<array<nint>>>)default));
    fmt.Println("in structs", sameZero<listHolder, ᴀnone>(new listHolder()), reflect.DeepEqual(Ꮡlists, made.Addr().Interface()), reflect.DeepEqual(slice<any>([h]), slice<any>([zeroAny<rowHolder, ᴀnone>()])));

    foreach (var (_, n) in range(slice<nint>([3, 4]))) {
        var rowΔ1 = reflect.ArrayOf(n, reflect.TypeFor<@string>());
        var pointer = reflect.Zero(reflect.PointerTo(rowΔ1)).Interface();
        fmt.Println("made by reflect", rowΔ1, reflect.DeepEqual(none.OrTypedNil(3L), pointer), reflect.DeepEqual(slice<any>([none.OrTypedNil(3L)]), slice<any>([pointer])),
            reflect.DeepEqual((slice<array<@string>>(default)).OrTypedNil(3L), reflect.Zero(reflect.SliceOf(rowΔ1)).Interface()),
            reflect.DeepEqual((((map<array<@string>, nint>)default)).OrTypedNilKeyDims([3L]), reflect.Zero(reflect.MapOf(rowΔ1, reflect.TypeFor<nint>())).Interface()));
    }
}

} // end main_package
