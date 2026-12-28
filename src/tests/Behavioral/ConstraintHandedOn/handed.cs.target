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
    lib.Sized
{
    new @string Name();
}
partial interface hnum<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~uint8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Name();
    @string String();
}

internal static @string a<T, TΔhboth, TΔStringer, TΔlibꓸNamed>(T t)
    where TΔhboth : struct, hbothΔshape<T>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
    where TΔlibꓸNamed : struct, lib.NamedΔshape<T>
{
    t = t.ΔCopy();

    return lib.Show<T, TΔlibꓸNamed>(t) + fmtS<T, TΔStringer>(t);
}

internal static @string b<T, TΔhthree, TΔlibꓸNamed, TΔlibꓸSized>(T t)
    where TΔhthree : struct, hthreeΔshape<T>
    where TΔlibꓸNamed : struct, lib.NamedΔshape<T>
    where TΔlibꓸSized : struct, lib.SizedΔshape<T>
{
    t = t.ΔCopy();

    return lib.ShowBig<T, TΔlibꓸSized>(t) + fmtS<T, TΔhthree>(t) + a<T, hbothΔshapeViahthree<T, TΔhthree>, TΔhthree, TΔlibꓸNamed>(t) + lib.Show<T, TΔlibꓸNamed>(t);
}

internal static @string c<T, TΔhnum, TΔStringer, TΔlibꓸNamed>(T t)
    where T : /* interface{~int | ~uint8} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔhnum : struct, hnumΔshape<T>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
    where TΔlibꓸNamed : struct, lib.NamedΔshape<T>
{ return a<T, hbothΔshapeViahnum<T, TΔhnum>, TΔStringer, TΔlibꓸNamed>(t) + lib.Show<T, TΔlibꓸNamed>(t + builtin.ConvertToType<T>(1)) + fmtS<T, TΔStringer>(t * builtin.ConvertToType<T>(2)) + fmt.Sprint(t % builtin.ConvertToType<T>(3), t << 1); }
internal static partial @string fmtS<T, TΔStringer>(T t)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ return "<"u8 + TΔStringer.String(t) + ">"u8; }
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

partial interface e1 {
    @string Name();
}
partial interface e2 {
    @string Name();
}

internal static partial @string f1<T, TΔe1>(T t, nint n)
    where TΔe1 : struct, e1Δshape<T>
{
    t = t.ΔCopy();

    if (n == 0) {
        return TΔe1.Name(t);
    }
    return "1"u8 + f2<T, e2ΔshapeViae1<T, TΔe1>>(t, n - 1);
}
internal static partial @string f2<T, TΔe2>(T t, nint n)
    where TΔe2 : struct, e2Δshape<T>
{
    t = t.ΔCopy();

    if (n == 0) {
        return TΔe2.Name(t);
    }
    return "2"u8 + TΔe2.Name(t);
}

partial interface htree_K<ΔT> /*dyn; operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: cmp.Ordered
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string Name();
}

partial struct htree<K, KΔhtree_K, KΔlibꓸOrd>
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where KΔhtree_K : struct, htree_KΔshape<K>
    where KΔlibꓸOrd : struct, lib.OrdΔshape<K>
{
    internal slice<K> ks;
}

internal static void put⁔<K, KΔhtree_K, KΔlibꓸOrd>(/*this*/ ref htree<K, KΔhtree_K, KΔlibꓸOrd> t, K k)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where KΔhtree_K : struct, htree_KΔshape<K>
    where KΔlibꓸOrd : struct, lib.OrdΔshape<K>
{
    t.ks = append(t.ks, k);
    slices.Sort<slice<K>, K>(t.ks);
}

internal static partial @string /*s*/ str⁔<K, KΔhtree_K, KΔlibꓸOrd>(/*this*/ ref htree<K, KΔhtree_K, KΔlibꓸOrd> t)
    where K : /* cmp.Ordered */ IAdditionOperators<K, K, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
    where KΔhtree_K : struct, htree_KΔshape<K>
    where KΔlibꓸOrd : struct, lib.OrdΔshape<K>
{
    var (i, ok) = slices.BinarySearch(t.ks, t.ks[1]);
    return fmt.Sprint(i, ok, lib.Best<K, KΔlibꓸOrd>(t.ks.ꓸꓸꓸ), KΔhtree_K.Name(min(t.ks[0], t.ks[1])));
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
    var (ᴛ1, ᴛ2) = @sealed.All<@sealed.S, @sealed.SealedΔshapeOf<@sealed.S>>(new @sealed.S());
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(@sealed.Un<@sealed.S, @sealed.PubΔshapeOf<@sealed.S>>(new @sealed.S()));
    plain();
    fmt.Println(a<HW, hbothΔshapeOf<HW>, fmtꓸStringerΔshapeOf<HW>, lib.NamedΔshapeDyn<HW>>(new HW(1)), a<hid, hbothΔshapeOf<hid>, fmtꓸStringerΔshapeOf<hid>, lib.NamedΔshapeDyn<hid>>((hid)2));
    fmt.Println(b<HW, hthreeΔshapeOf<HW>, lib.NamedΔshapeDyn<HW>, lib.SizedΔshapeDyn<HW>>(new HW(3)), b<hid, hthreeΔshapeOf<hid>, lib.NamedΔshapeDyn<hid>, lib.SizedΔshapeDyn<hid>>((hid)4));
    fmt.Println(c<hid, hnumΔshapeOf<hid>, fmtꓸStringerΔshapeOf<hid>, lib.NamedΔshapeDyn<hid>>((hid)5));
    var (ᴛ3, ᴛ4) = d<HW, d_TΔshapeOf<HW>, lib.NamedΔshapeDyn<HW>>(new HW(1), new HW(1));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = d<hid, d_TΔshapeOf<hid>, lib.NamedΔshapeDyn<hid>>((hid)1, (hid)2);
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(f1<HW, e1ΔshapeOf<HW>>(new HW(7), 3), f2<hid, e2ΔshapeOf<hid>>((hid)1, 2));
    hboth n = new HW(9);
    fmt.Println(a<hboth, hbothΔshapeOf<hboth>, fmtꓸStringerΔshapeDyn<hboth>, lib.NamedΔshapeDyn<hboth>>(n));
    hthree t3 = new HW(4);
    fmt.Println(b<hthree, hthreeΔshapeOf<hthree>, lib.NamedΔshapeOf<hthree>, lib.SizedΔshapeDyn<hthree>>(t3));
    var t = Ꮡ(new htree<hid, htree_KΔshapeOf<hid>, lib.OrdΔshapeDyn<hid>>());
    t.put((hid)3);
    t.put((hid)1);
    t.put((hid)2);
    fmt.Println(t.str(), lib.Best<hid, lib.OrdΔshapeDyn<hid>>((hid)1, (hid)9, (hid)4), lib.Max((hid)3, (hid)2));
    var (ᴛ7, ᴛ8) = lib.Half<hid, lib.NumΔshapeDyn<hid>>((hid)9);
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
    lib.Named
{
    nint Size();
}
partial struct PW {
    internal nint n;
}

public static @string Name(this PW w) { return "w"; }
public static nint Size(this PW w) { return w.n; }

internal static partial @string plainShow<T, TΔnamer>(T t)
    where TΔnamer : struct, namerΔshape<T>
{ return TΔnamer.Name(t); }

partial struct Hold<T, TΔnamer>
    where TΔnamer : struct, namerΔshape<T>
{
    internal T v;
}

public static partial @string S<T, TΔnamer>(this Hold<T, TΔnamer> h)
    where TΔnamer : struct, namerΔshape<T>
{ return TΔnamer.Name(h.v); }

internal static @string pass<T, TΔwide, TΔnamer>(T t)
    where TΔwide : struct, wideΔshape<T>
    where TΔnamer : struct, namerΔshape<T>
{
    t = t.ΔCopy();

    return plainShow<T, TΔnamer>(t) + new Hold<T, TΔnamer>(t.ΔCopy()).S();
}

internal partial interface str_T /*dyn*/ {
    @string String();
    nint Size();
}

internal static partial @string str<T, TΔstr_T, TΔStringer>(T t)
    where TΔstr_T : struct, str_TΔshape<T>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    return sh<T, TΔStringer>(t);
}
internal static partial @string sh<T, TΔStringer>(T t)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ return TΔStringer.String(t); }

partial struct PX /*num:nint*/;

public static @string String(this PX x) { return "x"; }
public static nint Size(this PX x) { return 1; }

internal static void plain() { fmt.Println(pass<PW, wideΔshapeOf<PW>, namerΔshapeOf<PW>>(new PW(1)), str<PX, str_TΔshapeOf<PX>, fmtꓸStringerΔshapeOf<PX>>((PX)1)); }

} // end main_package
