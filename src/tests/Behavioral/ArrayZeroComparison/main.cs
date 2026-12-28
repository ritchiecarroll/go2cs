namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct opt<T> {
    public T V;
    public bool OK;
}
partial struct pair<T> /*[2]T*/;
partial struct box<A, T>
    where A : /* ~[2]T */ IArray<T>, new()
{
    internal A v = builtin.ArrayZero<A, T>(2);
    internal array<T> a = new(2);
    internal opt<T> o;
    internal pair<T> p;
    internal /*[2]*/ ж<array<T>> q;
}

internal static (bool, bool) param⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return (AreEqual(b.v, builtin.ArrayToType<A, T>(new T[]{}.array(2))), !AreEqual(builtin.ArrayToType<A, T>(new T[]{}.array(2)), b.v));
}

internal static (bool, bool) Δarray⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return (b.a == new T[]{}.array(2), new T[]{}.array(2) != b.a);
}

internal static (bool, bool) strukt⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return (b.o == new opt<T>(), b.o == new opt<T>(OK: true, V: golib.GoTypeArgZero.Of<T>()));
}

internal static bool named⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return b.p == new pair<T>(new T[2].array());
}

internal static bool variable⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    array<T> z = new(2);
    return b.a == z;
}

internal static bool pointer⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return b.q.Value == new T[]{}.array(2);
}

internal static bool both⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return AreEqual(builtin.ArrayToType<A, T>(new T[]{}.array(2)), builtin.ArrayToType<A, T>(new T[]{}.array(2))) && new T[]{}.array(2) == new T[]{}.array(2) && new opt<T>() == new opt<T>();
}

internal static bool iface⁔<A, T>(/*this*/ box<A, T> b, any x)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return AreEqual(x, ((any)new T[]{}.array(2)));
}

internal static bool call⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return same(b.v, builtin.ArrayToType<A, T>(new T[]{}.array(2)));
}

internal static nint index⁔<A, T>(/*this*/ box<A, T> b, slice<A> s)
    where A : /* ~[2]T */ IArray<T>, new()
{
    b = b.ΔClone();

    return index(s, builtin.ArrayToType<A, T>(new T[]{}.array(2)));
}

internal static @string /*s*/ swtch⁔<A, T>(/*this*/ box<A, T> b)
    where A : /* ~[2]T */ IArray<T>, new()
{
    @string s = default;
    b = b.ΔClone();

    switch (b.v) {
    case var ᴛ when AreEqual(ᴛ, builtin.ArrayToType<A, T>(new T[]{}.array(2))): {
        s = "zero";
        break;
    }
    default: {
        s = "other";
        break;
    }}

    switch (ᐧ) {
    case {} when b.o == new opt<T>(): {
        return s + " zero"u8;
    }}

    return s + " other"u8;
}

internal static bool same<T>(T x, T y) { return AreEqual(x, y); }
internal static nint index<T>(slice<T> s, T x) {
    foreach (var i in range(len(s))) {
        if (AreEqual(s[i], x)) {
            return i;
        }
    }
    return -1;
}

public static (bool, bool) Exported<T, Tᴀ>(/*[2]*/ array<T> a, opt<T> o)
    where Tᴀ : IGoArrayDims
{
    a = a.Clone();

    return (a == new T[]{}.array(2, () => GoArrayZero.Of<T, Tᴀ>()), o == new opt<T>());
}

internal static (bool, bool) inner<T, Tᴀ>(/*[2]*/ array<T> a, opt<T> o)
    where Tᴀ : IGoArrayDims
{
    a = a.Clone();

    return (a == new T[]{}.array(2, () => GoArrayZero.Of<T, Tᴀ>()), o == new opt<T>());
}

internal static void check<T, Tᴀ>(@string name, T zero, T one)
    where Tᴀ : IGoArrayDims
{
    var z = new box<array<T>, T>(array<T>([zero.ΔCopy(), zero.ΔCopy()]), array<T>([zero.ΔCopy(), zero.ΔCopy()]), new opt<T>(zero.ΔCopy(), false), new pair<T>(new T[]{zero.ΔCopy(), zero.ΔCopy()}.array()), Ꮡ(array<T>([zero.ΔCopy(), zero.ΔCopy()])));
    var n = new box<array<T>, T>(array<T>([zero.ΔCopy(), one.ΔCopy()]), array<T>([zero.ΔCopy(), one.ΔCopy()]), new opt<T>(one.ΔCopy(), false), new pair<T>(new T[]{zero.ΔCopy(), one.ΔCopy()}.array()), Ꮡ(array<T>([one.ΔCopy(), zero.ΔCopy()])));
    foreach (var (_, vᴛ1) in range(slice<box<array<T>, T>>([z.ΔClone(), n.ΔClone()]))) {
        var b = vᴛ1.ΔClone();

        fmt.Print(name, ": ");
        var (ᴛ1, ᴛ2) = b.param();
        fmt.Print(ᴛ1, ᴛ2);
        fmt.Print(" ");
        var (ᴛ3, ᴛ4) = b.Δarray();
        fmt.Print(ᴛ3, ᴛ4);
        fmt.Print(" ");
        var (ᴛ5, ᴛ6) = b.strukt();
        fmt.Print(ᴛ5, ᴛ6);
        fmt.Print(" ", b.named(), b.variable(), b.pointer(), b.both(), " ", b.iface((any)b.a.Clone()), b.call(), b.index(GoReflect.WithElemDims(new array<T>[]{n.v.Clone(), z.v.Clone()}.slice(), 2)), " ", b.swtch(), " ");
        var (ᴛ7, ᴛ8) = Exported<T, Tᴀ>(b.a, b.o);
        fmt.Print(ᴛ7, ᴛ8);
        fmt.Print(" ");
        var (ᴛ9, ᴛ10) = inner<T, Tᴀ>(b.a, b.o);
        fmt.Println(ᴛ9, ᴛ10);
    }
}

private sealed class ᴀ1 : IGoArrayDims { public static nint[] Dims { get; } = [1]; }
private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }

partial struct point {
    public nint X, Y;
}
partial struct cell /*[2]nint*/;

internal static void main() {
    check<nint, ᴀnone>("int", 0, 1);
    check<array<nint>, ᴀ2>("[2]int", new nint[]{}.array(2), array<nint>([0, 1]));
    check<array<array<@string>>, ᴀ2_3>("[2][3]string", new array<@string>[]{}.array(2, () => new(3)), new array<array<@string>>(2, () => new(3)){[1] = new golib.SparseArray<@string>{[2] = "x"}.array(3)});
    check<array<float64>, ᴀ2>("[2]float64", new float64[]{}.array(2), array<float64>([0D, 1D]));
    check<array<any>, ᴀ1>("[1]any", new any[]{}.array(1), array<any>([(nint)0]));
    check<array<ж<nint>>, ᴀ2>("[2]*int", new ж<nint>[]{}.array(2), new array<ж<nint>>(2){[1] = @new<nint>()});
    check<array<point>, ᴀ2>("[2]point", new point[]{}.array(2), new array<point>(2){[1] = new(Y: 1)});
    check<cell, ᴀnone>("cell", new cell(new nint[2].array()), new cell(new nint[]{0, 1}.array()));

    fmt.Println(AreEqual(((any)new nint[]{}.array()), ((any)new nint[]{}.array(2))), AreEqual(((any)new nint[]{}.array(2)), ((any)new nint[]{}.array())), AreEqual(((any)new nint[]{}.array(2)), ((any)new nint[]{}.array(2))));
    var m = new map<any, nint>{[new nint[]{}.array()] = 1};
    fmt.Println(m[new nint[]{}.array(2)], m[new nint[]{}.array()]);
}

} // end main_package
