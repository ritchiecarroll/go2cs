namespace go.SelfConstraintValues;

using meet = go.SelfConstraintValues.meet_package;
using go.SelfConstraintValues;

partial class lib_package {

partial interface Comparer<T> {
    nint Compare(T _);
}

partial struct Tree<E, EΔComparer>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    public slice<E> Items;
}

internal static void Insert⁔<E, EΔComparer>(/*this*/ ref Tree<E, EΔComparer> t, E v)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    v = v.ΔCopy();

    nint i = 0;
    while (i < len(t.Items) && EΔComparer.Compare(t.Items[i], v) < 0) {
        i++;
    }
    t.Items = appendꓸꓸꓸ(t.Items.slice(0, i), appendꓸꓸꓸ(slice<E>([v]), t.Items.slice(i)));
}

public static E MaxOf<E, EΔComparer>(slice<E> s)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    var m = s[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(s)) {
        var v = vᴛ1.ΔCopy();

        if (EΔComparer.Compare(v, m) > 0) {
            m = v;
        }
    }
    return m;
}

public static partial E Max<E, EΔComparer>(E a, E b)
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (EΔComparer.Compare(a, b) < 0) {
        return b;
    }
    return a;
}

partial struct Cents /*num:nint*/;

internal static nint Compare⁔(/*this*/ Cents a, Cents b) { return (nint)(a - b); }

partial struct Money {
    public Cents C;
}

internal static nint Compare⁔(/*this*/ Money a, Money b) { return a.C.Compare(b.C); }

internal static Money Meet⁔(/*this*/ Money a, Money b) {
    if (b.C < a.C) {
        return b;
    }
    return a;
}

public static readonly ж<Tree<Money, ComparerΔshapeOf<Money, Money>>> ᏑOwn = new StaticBox<Tree<Money, ComparerΔshapeOf<Money, Money>>>(default(Tree<Money, ComparerΔshapeOf<Money, Money>>));
public static ref Tree<Money, ComparerΔshapeOf<Money, Money>> Own => ref ((StaticBox<Tree<Money, ComparerΔshapeOf<Money, Money>>>)ᏑOwn).ValueSlot;

partial struct Ref {
    public Cents C;
}

internal static nint Compare⁔(/*this*/ ref Ref a, ж<Ref> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.C.Compare(b.C);
}

partial struct Low<E, EΔMeeter>
    where EΔMeeter : struct, meetꓸMeeterΔshape<E, E>
{
    public E V;
}

internal static partial void Meet⁔<E, EΔMeeter>(/*this*/ ref Low<E, EΔMeeter> l, E e)
    where EΔMeeter : struct, meetꓸMeeterΔshape<E, E>
{ global::go.golib.GoValueAssign.CopyInto(ref l.V, EΔMeeter.Meet(l.V, e)); }

partial struct Source<E, EΔComparer>
    where EΔComparer : struct, ComparerΔshape<E, E>
{
    public Func<E> Next;
}

internal static partial E Bigger⁔<E, EΔComparer>(/*this*/ Source<E, EΔComparer> s)
    where EΔComparer : struct, ComparerΔshape<E, E>
{ return Max<E, EΔComparer>(s.Next(), s.Next()); }

} // end lib_package
