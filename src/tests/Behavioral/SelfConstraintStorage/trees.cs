namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using iter = iter_package;
using slices = slices_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Comparer<T> {
    nint Compare(T _);
}

partial struct methodNode<E, EΔComparer>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    internal E value;
    internal ж<methodNode<E, EΔComparer>> left, right;
}

partial struct MethodTree<E, EΔComparer>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    internal ж<methodNode<E, EΔComparer>> root;
}

internal static partial ж<methodNode<E, EΔComparer>> insert<E, EΔComparer>(this ж<methodNode<E, EΔComparer>> Ꮡn, E v)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    v = v.ΔCopy();
    ref var n = ref Ꮡn.DerefOrNull();

    if (Ꮡn == nil) {
        return Ꮡ(new methodNode<E, EΔComparer>(value: v.ΔCopy()));
    }
    nint c = EΔComparer.Compare(v, n.value);
    switch (ᐧ) {
    case {} when c is < 0: {
        n.left = n.left.insert(v);
        break;
    }
    case {} when c is > 0: {
        n.right = n.right.insert(v);
        break;
    }}

    return Ꮡn;
}

public static void Insert<E, EΔComparer>(this ref MethodTree<E, EΔComparer> t, E v)
    where EΔComparer : struct, ComparerΔshape<E, E>
{ t.root = t.root.insert(v); }

public static iter.Seq<E> All<E, EΔComparer>(this ж<MethodTree<E, EΔComparer>> Ꮡt)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    return [GoFunc("(*MethodTree[...]).All.func1")] (Func<E, bool> yield) => {
        Ꮡt.Value.root.all(yield);
    };
}

internal static partial bool all<E, EΔComparer>(this ж<methodNode<E, EΔComparer>> Ꮡn, Func<E, bool> yield)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    ref var n = ref Ꮡn.DerefOrNull();

    return Ꮡn == nil || (n.left.all(yield) && yield(n.value) && n.right.all(yield));
}

public partial interface OrderedSet_E<E> /*dyn*/ :
    Comparer<E>
{
}

partial struct OrderedSet<E, EΔOrderedSet_E, EΔComparer>
    where EΔOrderedSet_E : struct, OrderedSet_EΔshape<E, E>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    internal MethodTree<E, EΔComparer> tree;
    internal map<E, bool> elements;
}

public static bool Has<E, EΔOrderedSet_E, EΔComparer>(this ref OrderedSet<E, EΔOrderedSet_E, EΔComparer> s, E e)
    where EΔOrderedSet_E : struct, OrderedSet_EΔshape<E, E>
    where EΔComparer : struct, ComparerΔshape<E, E>
{ return s.elements[e]; }

public static void Insert<E, EΔOrderedSet_E, EΔComparer>(this ref OrderedSet<E, EΔOrderedSet_E, EΔComparer> s, E e)
    where EΔOrderedSet_E : struct, OrderedSet_EΔshape<E, E>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    e = e.ΔCopy();

    if (s.elements == nil) {
        s.elements = new map<E, bool>();
    }
    if (s.elements[e]) {
        return;
    }
    s.elements[e] = true;
    s.tree.Insert(e);
}

public static iter.Seq<E> All<E, EΔOrderedSet_E, EΔComparer>(this ж<OrderedSet<E, EΔOrderedSet_E, EΔComparer>> Ꮡs)
    where EΔOrderedSet_E : struct, OrderedSet_EΔshape<E, E>
    where EΔComparer : struct, ComparerΔshape<E, E>
{ return Ꮡs.Ꮡtree.All(); }

partial interface Set<E> {
    void Insert(E _);
    bool Has(E _);
    iter.Seq<E> All();
}

public static partial void InsertAll<E>(Set<E> set, iter.Seq<E> seq) {
    // for v := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([MethodImpl(MethodImplOptions.NoInlining), GoFunc("InsertAll[...]-range1")] (E v) => {
        rangeᴛ1.Enter();
        set.Insert(v);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

partial struct when {
    internal nint sec;
}

internal static nint Compare(this ref when t, ж<when> Ꮡu) {
    ref var u = ref Ꮡu.DerefOrNull();

    return cmp.Compare(t.sec, u.sec);
}

partial struct money {
    internal nint cents;
}

internal static nint Compare(this money m, money n) { return cmp.Compare(m.cents, n.cents); }

internal static partial void trees() {
    ref var t = ref heap(new MethodTree<ж<when>, whenжComparerΔshape>(), out var Ꮡt);
    foreach (var (_, vᴛ1) in range(slice<nint>([3, 1, 2]))) {
        ref var s = ref heap(new nint(), out var Ꮡs);
        s = vᴛ1;

        t.Insert(Ꮡ(new when(s)));
    }
    // for w := range t.All()
    var seqᴛ1 = Ꮡt.All();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("trees-range1")] (ж<when> w) => {
        rangeᴛ1.Enter();
        w.sec *= 10;
        fmt.Print(w.sec, " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println(t.root.value.sec);
    ref var m = ref heap(new MethodTree<money, ComparerΔshapeOf<money, money>>(), out var Ꮡm);
    m.Insert(new money(5));
    m.Insert(new money(4));
    fmt.Println(slices.Collect(Ꮡm.All()));

    var set = Ꮡ(new OrderedSet<ж<when>, whenжOrderedSet_EΔshape, whenжComparerΔshape>());
    var a = Ꮡ(new when(7));
    InsertAll<ж<when>>(new OrderedSetжSet<ж<when>, whenжOrderedSet_EΔshape, whenжComparerΔshape>(set), slices.Values<slice<ж<when>>, ж<when>>(slice<ж<when>>([a, Ꮡ(new when(6)), a])));
    // for w := range set.All()
    var seqᴛ2 = set.All();
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("trees-range2")] (ж<when> w) => {
        rangeᴛ2.Enter();
        fmt.Print(w.sec, " ");
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    fmt.Println(set.Has(a), set.Has(Ꮡ(new when(7))));
}

} // end main_package
