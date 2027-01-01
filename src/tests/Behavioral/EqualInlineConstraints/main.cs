namespace go;

using fmt = fmt_package;
using lib = EqualInlineConstraints.lib_package;
using EqualInlineConstraints;

partial class main_package {

partial struct Small /*num:int32*/;

public static Small Add(this Small a, Small b) { return a + b; }

public static bool Less(this Small a, Small b) { return a < b; }

partial struct Wide {
    internal int64 hi, lo;
}

public static Wide Add(this Wide a, Wide b) { return new Wide(a.hi + b.hi, a.lo + b.lo); }

partial struct Cell {
    internal nint n;
}

public static ж<Cell> Add(this ref Cell c, ж<Cell> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    return Ꮡ(new Cell(c.n + d.n));
}

public partial interface fold_N<N> /*dyn*/ {
    N Add(N _);
}

internal static partial N fold<K, N, NΔfold_N>(map<K, N> m, N zero)
    where NΔfold_N : struct, fold_NΔshape<N, N>
{
    zero = zero.ΔCopy();

    foreach (var (_, v) in m) {
        zero = NΔfold_N.Add(zero, v);
    }
    return zero;
}

internal static partial T sum<T, TΔfold_N>(T a, T b)
    where TΔfold_N : struct, fold_NΔshape<T, T>
{ return TΔfold_N.Add(a, b); }

internal static E /*r*/ total<E, EΔfold_N>(params variadic<E> xsʗp)
    where EΔfold_N : struct, fold_NΔshape<E, E>
{
    E r = builtin.GoZero<E>();
    var xs = xsʗp.sslice();

    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (i == 0) {
            r = x.ΔCopy();
        } else {
            r = sum<E, EΔfold_N>(r, x);
        }
    }
    return r;
}

partial struct Acc<V, VΔfold_N>
    where VΔfold_N : struct, fold_NΔshape<V, V>
{
    internal slice<V> v;
}

public static void Put<V, VΔfold_N>(this ref Acc<V, VΔfold_N> a, V x)
    where VΔfold_N : struct, fold_NΔshape<V, V>
{
    var evalᴛ1 = sum<V, VΔfold_N>(x, x);
    a.v = append(a.v, evalᴛ1);
}

public static W Total<W, WΔfold_N>(this ref Acc<W, WΔfold_N> a)
    where WΔfold_N : struct, fold_NΔshape<W, W>
{ return total<W, WΔfold_N>(a.v.ꓸꓸꓸ); }

public static W Fold<W, WΔfold_N>(this ref Acc<W, WΔfold_N> a, W z)
    where WΔfold_N : struct, fold_NΔshape<W, W>
{
    z = z.ΔCopy();

    var m = new map<nint, W>{};
    foreach (var (i, v) in range(a.v)) {
        m[i] = v.ΔCopy();
    }
    return fold<nint, W, WΔfold_N>(m, z);
}

internal partial interface larger_T<T> /*dyn*/ {
    bool Less(T _);
    T Add(T _);
}

internal static partial T larger<T, TΔlarger_T>(T a, T b)
    where TΔlarger_T : struct, larger_TΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (TΔlarger_T.Less(a, b)) {
        return sum<T, fold_NΔshapeVialarger_T<T, T, TΔlarger_T>>(b, b);
    }
    return a;
}

partial interface Adder<T> {
    T Add(T _);
}

internal static partial T named<T, TΔAdder>(T a, T b)
    where TΔAdder : struct, AdderΔshape<T, T>
{ return TΔAdder.Add(a, b); }

partial struct List<V, VΔAdder>
    where VΔAdder : struct, AdderΔshape<V, V>
{
    internal slice<V> v;
}

public static void Put<V, VΔAdder>(this ref List<V, VΔAdder> l, V x)
    where VΔAdder : struct, AdderΔshape<V, V>
{
    var evalᴛ1 = named<V, VΔAdder>(x, x);
    l.v = append(l.v, evalᴛ1);
}

public static partial W First<W, WΔAdder>(this ref List<W, WΔAdder> l)
    where WΔAdder : struct, AdderΔshape<W, W>
{ return named<W, WΔAdder>(l.v[0], l.v[0]); }

public static ж<List<W, WΔAdder>> Copy<W, WΔAdder>(this ref List<W, WΔAdder> l)
    where WΔAdder : struct, AdderΔshape<W, W>
{ return Ꮡ(new List<W, WΔAdder>(v: appendꓸꓸꓸ(slice<W>(default), l.v))); }

partial struct Keyed<K, V, VΔAdder>
    where VΔAdder : struct, AdderΔshape<V, V>
{
    internal K k;
    internal List<V, VΔAdder> l;
}

public static Y Put<X, Y, YΔAdder>(this ref Keyed<X, Y, YΔAdder> t, X x, Y y)
    where YΔAdder : struct, AdderΔshape<Y, Y>
{
    y = y.ΔCopy();

    assign(ref t.k, x);
    t.l.Put(y);
    return named<Y, YΔAdder>(t.l.First(), y);
}

partial interface Kinds<ΔT> {
    //  Type constraints: Small | Wide
    // Derived operators: none
}

partial interface Num<T> 
    /* where T : Kinds = Small | Wide (not a C# clause) */{
    T Add(T _);
}

partial interface Whole<T> {
    //  Type constraints: Small | Wide
    // Derived operators: none
    T Add(T _);
}

internal static partial T whole<T>(T a, T b)
    where T : Whole<T>, new()
{ return a.Add(b); }

public partial interface both_T<T> /*dyn*/ :
    Num<T>
{
    //  Type constraints: Kinds
    // Derived operators: none
}

internal static partial T both<T>(T a, T b)
    where T : both_T<T>, new()
{
    return a.Add(b);
}

internal static partial T through<T>(Num<T> a, T b)
    where T : /* Kinds = Small | Wide */ new()
{ return a.Add(b); }

partial struct Column<T>
    where T : both_T<T>, new()
{
    internal slice<T> v;
}

public static void Put<T>(this ref Column<T> c, T x)
    where T : both_T<T>, new()
{
    var evalᴛ1 = both(x, x);
    c.v = append(c.v, evalᴛ1);
}

partial struct Str /*@string*/;

public static Str From(this Str a, nint n) { return (Str)fmt.Sprint((@string)a, n); }

partial struct Tag /*num:nint*/;

public static @string ID(this Tag t) { return fmt.Sprint("id", (nint)t); }

public static @string Name(this Tag t) { return fmt.Sprint("tag", (nint)t); }

public static Tag Add(this Tag t, Tag u) { return t * 10 + u; }

internal static void main() {
    fmt.Println(sum<Small, fold_NΔshapeOf<Small, Small>>((Small)1, (Small)2), sum<Wide, fold_NΔshapeOf<Wide, Wide>>(new Wide(1, 2), new Wide(3, 4)), larger<Small, larger_TΔshapeOf<Small, Small>>((Small)3, (Small)4), larger<Small, larger_TΔshapeOf<Small, Small>>((Small)5, (Small)4));

    Acc<Small, fold_NΔshapeOf<Small, Small>> s = default;
    s.Put((Small)3);
    s.Put((Small)5);

    Acc<Wide, fold_NΔshapeOf<Wide, Wide>> w = default;
    w.Put(new Wide(1, 1));

    var evalᴛ1 = s.Total();
    var evalᴛ2 = w.Total();
    var evalᴛ3 = s.Fold((Small)100);
    fmt.Println(s, w, evalᴛ1, evalᴛ2, evalᴛ3);

    Acc<ж<Cell>, Cellжfold_NΔshape> c = default;
    c.Put(Ꮡ(new Cell(4)));
    c.Put(Ꮡ(new Cell(6)));
    var evalᴛ4 = c.Total();
    var evalᴛ5 = c.Fold(Ꮡ(new Cell(1)));
    var evalᴛ6 = sum<ж<Cell>, Cellжfold_NΔshape>(Ꮡ(new Cell(1)), Ꮡ(new Cell(2)));
    fmt.Println(evalᴛ4.n, evalᴛ5.n, evalᴛ6.n);

    List<ж<Cell>, CellжAdderΔshape> l = default;
    l.Put(Ꮡ(new Cell(4)));
    var evalᴛ7 = l.First();
    var evalᴛ8 = l.Copy();
    var evalᴛ9 = evalᴛ8.First();
    fmt.Println(evalᴛ7.n, evalᴛ9.n);

    Keyed<@string, ж<Cell>, CellжAdderΔshape> k = default;
    fmt.Println(k.Put((@string)"k", Ꮡ(new Cell(5))).n, k.k);

    fmt.Println(whole((Small)1, (Small)2), whole(new Wide(1, 2), new Wide(3, 4)), both((Small)1, (Small)2), through(new Wide(1, 2), new Wide(5, 6)));

    Column<Wide> column = default;
    column.Put(new Wide(7, 8));
    fmt.Println(column);

    var b = new lib.Box<Tag, lib.add_TΔshapeDyn<Tag, Tag>>(1);
    b.Grow((Tag)2);
    var evalᴛ10 = lib.Sum<Tag, lib.add_TΔshapeDyn<Tag, Tag>>((Tag)1, (Tag)2, (Tag)3);
    var evalᴛ11 = lib.Sum<ж<Cell>, lib.add_TΔshapeDyn<ж<Cell>, ж<Cell>>>(Ꮡ(new Cell(1)), Ꮡ(new Cell(2)));
    var evalᴛ12 = new lib.Pair<Tag, lib.next_TΔshapeDyn<Tag, Tag>>(1, 2).Sum();
    fmt.Println(b.V, evalᴛ10, evalᴛ11.n, evalᴛ12);
    fmt.Println(new lib.Conv<nint, Str, lib.Conv_BΔshapeDyn<Str, nint, Str>>(3, (@string)"x").Do(), new lib.Back<Str, nint, lib.Conv_BΔshapeDyn<Str, nint, Str>>(4, (@string)"y").Do(), lib.Turn<Str, nint, lib.Conv_BΔshapeDyn<Str, nint, Str>>((Str)(@string)"z", 5));
    fmt.Println(new lib.Named<Tag, lib.Named_TΔshapeDyn<Tag>>(3).Name(), new lib.Named<lib.Named<Tag, lib.Named_TΔshapeDyn<Tag>>, lib.Named_TΔshapeOf<lib.Named<Tag, lib.Named_TΔshapeDyn<Tag>>>>(new lib.Named<Tag, lib.Named_TΔshapeDyn<Tag>>(4)).Name(), new lib.IDs<Tag, lib.IDs_TΔshapeDyn<Tag>>(5).ID());
}

} // end main_package
