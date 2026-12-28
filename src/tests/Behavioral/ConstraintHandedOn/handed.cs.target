namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using slices = slices_package;
using sort = sort_package;
using lib = ConstraintHandedOn.lib_package;
using @sealed = ConstraintHandedOn.sealed_package;
using ConstraintHandedOn;

partial class main_package {

partial struct hid /*num:nint*/;
partial struct HW {
    internal nint n;
}
partial struct HP {
    internal nint n;
}

internal static @string Name(this hid i) { return fmt.Sprint("hid", (nint)i); }
internal static @string String(this hid i) { return "#"u8 + i.Name(); }
internal static nint Size(this hid i) { return 1; }
public static @string Name(this HW w) { return fmt.Sprint("w", w.n); }
public static nint Size(this HW w) { return w.n; }
public static @string String(this HW w) { return "HW!"; }

public static @string Name(this ref HP p) {
    p.n++;
    return fmt.Sprint("p", p.n);
}

public static nint Size(this ref HP p) { return p.n; }
public static @string String(this ref HP p) { return "HP!"; }

partial interface hboth :
    fmt.Stringer,
    lib.Named
{
}
partial interface hthree :
    fmt.Stringer,
    lib.Named,
    lib.Sized,
    hboth
{
    new @string Name();
    new @string String();
}
partial interface hnum<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    hboth,
    fmt.Stringer
{
    //  Type constraints: ~int | ~uint8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    new @string Name();
    new @string String();
}

internal static @string a<T>(T t)
    where T : hboth
{
    t = t.ΔCopy();

    return lib.Show(t) + fmtS(t);
}

internal static @string b<T>(T t)
    where T : hthree
{
    t = t.ΔCopy();

    return lib.ShowBig(t) + fmtS(t) + a(t) + lib.Show(t);
}

internal static @string c<T>(T t)
    where T : hnum<T>, new()
{ return a(t) + lib.Show<lib.Named>(((any)(t + builtin.ConvertToType<T>(1)).OrTypedNilOf())?._<lib.Named>()) + fmtS(t * builtin.ConvertToType<T>(2)) + fmt.Sprint(t % builtin.ConvertToType<T>(3), t << 1); }
internal static partial @string fmtS<T>(T t)
    where T : fmt.Stringer
{ return "<"u8 + t.String() + ">"u8; }
internal partial interface d_T /*dyn*/ {
    @string Name();
}

internal static (bool, @string) d<T, TΔd_T, TΔlibꓸNamed>(T x, T y)
    where TΔd_T : struct, d_TΔshape<T>
    where TΔlibꓸNamed : struct, lib.NamedΔshape<T>
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    var k = Ꮡ(new lib.Keep<T, TΔlibꓸNamed>());
    k.Add(x);
    k.Add(y);
    return (AreEqual(x, y), k.All());
}

partial interface e1 :
    e2
{
    new @string Name();
}
partial interface e2 {
    @string Name();
}

internal static partial @string f1<T>(T t, nint n)
    where T : e1
{
    t = t.ΔCopy();

    if (n == 0) {
        return t.Name();
    }
    return "1"u8 + f2(t, n - 1);
}
internal static partial @string f2<T>(T t, nint n)
    where T : e2
{
    t = t.ΔCopy();

    if (n == 0) {
        return t.Name();
    }
    return "2"u8 + t.Name();
}

partial interface htree_K<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ :
    lib.Ord<ΔT>
{
    //  Type constraints: cmp.Ordered
    // Derived operators: +, ==, !=, <, <=, >, >=
    new @string Name();
}

partial struct htree<K>
    where K : htree_K<K>, new()
{
    internal slice<K> ks;
}

internal static void put⁔<K>(/*this*/ ref htree<K> t, K k)
    where K : htree_K<K>, new()
{
    t.ks = append(t.ks, k);
    slices.Sort<slice<K>, K>(t.ks);
}

internal static partial @string /*s*/ str⁔<K>(/*this*/ ref htree<K> t)
    where K : htree_K<K>, new()
{
    var (i, ok) = slices.BinarySearch(t.ks, t.ks[1]);
    return fmt.Sprint(i, ok, lib.Best(t.ks.ꓸꓸꓸ), min(t.ks[0], t.ks[1]).Name());
}

partial struct sorter<T> /*[]T*/
    where T : lib.Ord<T>, new();

internal static nint Len<T>(this sorter<T> s)
    where T : lib.Ord<T>, new()
{ return len(s); }
internal static bool Less<T>(this sorter<T> s, nint i, nint j)
    where T : lib.Ord<T>, new()
{ return s[i] < s[j]; }
internal static void Swap<T>(this sorter<T> s, nint i, nint j)
    where T : lib.Ord<T>, new()
{ (s[i], s[j]) = (s[j], s[i]); }

internal static void handed() {
    var (ᴛ1, ᴛ2) = @sealed.All(new @sealed.S());
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(@sealed.Un(new @sealed.S()));
    plain();
    fmt.Println(a(new HW(1)), a((hid)2));
    fmt.Println(b(new HW(3)), b((hid)4));
    fmt.Println(c((hid)5));
    var (ᴛ3, ᴛ4) = d<HW, d_TΔshapeOf<HW>, lib.NamedΔshapeDyn<HW>>(new HW(1), new HW(1));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = d<hid, d_TΔshapeOf<hid>, lib.NamedΔshapeDyn<hid>>((hid)1, (hid)2);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(f1(new HW(7), 3), f2((hid)1, 2));
    hboth n = new HW(9);
    fmt.Println(a(n));
    hthree t3 = new HW(4);
    fmt.Println(b(t3));
    var t = Ꮡ(new htree<hid>());
    t.put((hid)3);
    t.put((hid)1);
    t.put((hid)2);
    fmt.Println(t.str(), lib.Best((hid)1, (hid)9, (hid)4), lib.Max((hid)3, (hid)2));
    var (ᴛ7, ᴛ8) = lib.Half((hid)9);
    fmt.Println(ᴛ7, ᴛ8);
    var s = new sorter<hid>(new hid[]{3, 1, 2}.slice());
    sort.Sort(s);
    fmt.Println(s, sort.IsSorted(s));
    var (_, isE1) = ((any)new HW())._<e1>(ᐧ);
    var (_, isBoth) = ((any)((hid)1))._<hboth>(ᐧ);
    fmt.Println(isE1, isBoth);
}

public partial interface namer {
    @string Name();
}
partial interface wide :
    lib.Named,
    namer
{
    nint Size();
}
partial struct PW {
    internal nint n;
}

public static @string Name(this PW w) { return "w"; }
public static nint Size(this PW w) { return w.n; }

internal static partial @string plainShow<T>(T t)
    where T : namer
{ return t.Name(); }

partial struct Hold<T>
    where T : namer
{
    internal T v;
}

public static partial @string S<T>(this Hold<T> h)
    where T : namer
{ return h.v.Name(); }

internal static @string pass<T>(T t)
    where T : wide
{
    t = t.ΔCopy();

    return plainShow(t) + new Hold<T>(t.ΔCopy()).S();
}

internal partial interface str_T /*dyn*/ :
    fmt.Stringer
{
    new @string String();
    nint Size();
}

internal static partial @string str<T>(T t)
    where T : str_T
{
    return sh(t);
}
internal static partial @string sh<T>(T t)
    where T : fmt.Stringer
{ return t.String(); }

partial struct PX /*num:nint*/;

public static @string String(this PX x) { return "x"; }
public static nint Size(this PX x) { return 1; }

internal static void plain() { fmt.Println(pass(new PW(1)), str((PX)1)); }

} // end main_package
