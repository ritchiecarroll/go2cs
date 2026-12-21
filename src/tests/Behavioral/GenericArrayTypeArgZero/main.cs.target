namespace go;

using fmt = fmt_package;
using maps = maps_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct holder {
    internal array<byte> a = new(4);
}

internal static (uintptr, uintptr) z<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T x = GoArrayZero.Of<T, Tᴀ>();
    var p = GoArrayZero.New<T, Tᴀ>();
    return (@unsafe.Sizeof(x), @unsafe.Sizeof(p.ValueSlot));
}

private sealed class ᴀ16 : IGoArrayDims { public static nint[] Dims { get; } = [16]; }
private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }
private sealed class ᴀ64 : IGoArrayDims { public static nint[] Dims { get; } = [64]; }

internal static nint zeroLen<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T x = GoArrayZero.Of<T, Tᴀ>();
    return len(fmt.Sprint((x).OrTypedNilOf()));
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

internal static T /*r*/ named<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();

    return r;
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static (T, nint n) blank<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    nint n = default;

    n = 1;
    return (GoArrayZero.Of<T, Tᴀ>(), n);
}

partial struct withArray {
    internal array<nint> a = new(2);
}

internal static (/*[2]*/ array<nint>, nint n) blankArray() {
    nint n = default;

    n = 1;
    return (new(2), n);
}

internal static (withArray, error err) blankStruct() {
    error err = default;

    return (new(), err);
}

internal static T /*r*/ pick<T, Tᴀ>(T a, T b, bool first)
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (first) {
        r = a;
    } else {
        r = b;
    }

    return r;
}

internal static partial void main() {
    var (a, b) = z<array<byte>, ᴀ16>();
    fmt.Println("[16]byte:", a, b);

    (a, b) = z<array<array<int32>>, ᴀ2_3>();
    fmt.Println("[2][3]int32:", a, b);

    (a, b) = z<holder, ᴀnone>();
    fmt.Println("struct holding [4]byte:", a, b);

    (a, b) = z<int64, ᴀnone>();
    fmt.Println("int64:", a, b);

    var f = z<array<byte>, ᴀ64>;
    (a, b) = f();
    fmt.Println("func value [64]byte:", a, b);

    fmt.Println("zero [3]int prints as", zeroLen<array<nint>, ᴀ3>(), "chars");

    fmt.Println("named result [2]int:", named<array<nint>, ᴀ2>());
    fmt.Println("named result picked [2]int:", pick<array<nint>, ᴀ2>(array<nint>([1, 1]), array<nint>([2, 2]), true));
    var (zΔ1, n) = blank<array<nint>, ᴀ2>();
    fmt.Println("blank result [2]int:", zΔ1, n);
    var (za, na) = blankArray();
    fmt.Println("blank result of an array type:", za, na);
    var (zs, err) = blankStruct();
    fmt.Println("blank result of a struct holding an array:", zs.ΔClone(), err);

    var m1 = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    fmt.Println("maps.Equal miss:", maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1, GoReflect.WithMapElemDims(new map<@string, array<nint>>{["b"] = array<nint>([1, 2])}, 2)));
    fmt.Println("maps.Equal hit:", maps.Equal<map<@string, array<nint>>, map<@string, array<nint>>, @string, array<nint>>(m1, GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2)));
}

} // end main_package
