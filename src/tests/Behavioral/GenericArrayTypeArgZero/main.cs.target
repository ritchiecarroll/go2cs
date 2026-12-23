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

internal static T /*r*/ named<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();

    return r;
}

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

internal static ж<T> boxed<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    return p;
}

internal static (T, bool) boxedCopy<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    return (p.ValueSlot.ΔCopy(), AreEqual(p.ValueSlot, v));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

internal static void boxes() {
    var a = array<nint>([1, 2]);
    var (p, q) = (boxed<array<nint>, ᴀ2>(a), boxed<nint, ᴀnone>((nint)5));
    (a[0], q.Value) = (9, q.Value + 1);
    var (c, same) = boxedCopy<array<@string>, ᴀ1>(array<@string>(["s"]));
    var (d, sameInt) = boxedCopy<nint, ᴀnone>(7);
    var (e, sameStruct) = boxedCopy<withArray, ᴀnone>(new withArray(array<nint>([3, 4])));
    var evalᴛ1 = boxed<@string, ᴀnone>(textˢ);
    var evalᴛ2 = boxed<slice<nint>, ᴀnone>(slice<nint>([6]));
    fmt.Println("boxed:", p.Value.Clone(), q.Value, evalᴛ1.Value, evalᴛ2.ValueSlot, c.Clone(), same, d, sameInt, e.ΔClone(), sameStruct);
}

partial struct kept<T> {
    internal T v;
}

internal static partial (T, T, T, T) storedApart<T, Tᴀ>(T vʗp, Action<ж<T>> change)
    where Tᴀ : IGoArrayDims
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var h = Ꮡ(new kept<T>(v.ΔCopy()));
    var field = Ꮡ(h.v.ΔCopy());
    change(h.Ꮡv);
    var param = Ꮡ(v.ΔCopy());
    change(Ꮡv);
    var local = v.ΔCopy();
    var first = Ꮡ(local.ΔCopy());
    change(first);
    return (field.ValueSlot.ΔCopy(), param.ValueSlot.ΔCopy(), first.ValueSlot.ΔCopy(), local);
}

internal static void storesApart() {
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = storedApart<array<nint>, ᴀ2>(array<nint>([1, 2]), [GoFunc("storesApart.func1")] ([GoArrayDims(2)] ж<array<nint>> p) => {
        p.Value[0] += 10;
    });
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6, ᴛ7, ᴛ8) = storedApart<withArray, ᴀnone>(new withArray(array<nint>([3, 4])), [GoFunc("storesApart.func2")] (ж<withArray> p) => {
        p.a[1] += 10;
    });
    fmt.Println(ᴛ5, ᴛ6, ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10, ᴛ11, ᴛ12) = storedApart<nint, ᴀnone>(5, [GoFunc("storesApart.func3")] (ж<nint> p) => {
        p.Value += 10;
    });
    fmt.Println(ᴛ9, ᴛ10, ᴛ11, ᴛ12);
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

    elements();
    boxes();
    storesApart();
}

} // end main_package
