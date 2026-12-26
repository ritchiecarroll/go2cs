namespace go.SelfConstraintCrossPackage;

partial class lib_package {

partial interface Lesser<T> {
    bool Less(T _);
}

partial interface Tree<N> {
    slice<N> Children();
    nint Weight();
}

partial struct Heap<T, TΔLesser>
    where TΔLesser : struct, LesserΔshape<T, T>
{
    public slice<T> Items;
}

internal static void Push⁔<T, TΔLesser>(/*this*/ ref Heap<T, TΔLesser> h, T v)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    h.Items = append(h.Items, v.ΔCopy());
    for (nint i = len(h.Items) - 1; i > 0 && TΔLesser.Less(h.Items[i], h.Items[(i - 1) / 2]); i = (i - 1) / 2) {
        global::go.golib.GoValueAssign.Swap(ref h.Items[i], ref h.Items[(i - 1) / 2]);
    }
}

internal static T Top⁔<T, TΔLesser>(/*this*/ ref Heap<T, TΔLesser> h)
    where TΔLesser : struct, LesserΔshape<T, T>
{ return h.Items[0].ΔCopy(); }

public static partial T Min<T, TΔLesser>(T a, T b)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (TΔLesser.Less(b, a)) {
        return b;
    }
    return a;
}

public static T MinOf<T, TΔLesser>(params variadic<T> sʗp)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    var s = sʗp.slice();

    var m = s[0].ΔCopy();
    foreach (var (_, v) in range(s[1..])) {
        m = Min<T, TΔLesser>(m, v);
    }
    return m;
}

public static nint Sum<N, NΔTree>(N n)
    where NΔTree : struct, TreeΔshape<N, N>
{
    n = n.ΔCopy();

    nint total = NΔTree.Weight(n);
    foreach (var (_, c) in range(NΔTree.Children(n))) {
        total += Sum<N, NΔTree>(c);
    }
    return total;
}

partial struct Counted<T> {
    public nint Calls;
}

internal static bool Less⁔<T>(/*this*/ ref Counted<T> c, T _) {
    c.Calls++;
    return c.Calls > 1;
}

public static T Lowest<T, TΔLesser>(Func<T> next, Action<T> seen, nint n)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    var low = next();
    seen(low);
    foreach (var _ᴛ1 in range(n - 1)) {
        var v = next();
        seen(v);
        low = Min<T, TΔLesser>(low, v);
    }
    return low;
}

partial interface Report {
    void Say(@string _);
    void @sealed();
}

partial struct Node {
    internal @string name;
    public slice<@string> Said;
}

public static ж<Node> NewNode(@string name) { return Ꮡ(new Node(name: name)); }

internal static void Say⁔(/*this*/ ref Node n, @string s) { n.Said = append(n.Said, n.name + ":"u8 + s); }
internal static void sealed⁔(/*this*/ ref Node n) { }
internal static partial bool Run⁔(/*this*/ ref Node n, @string name, Action<ж<Node>> f) {
    var c = NewNode(n.name + "/"u8 + name);
    f(c);
    n.Said = appendꓸꓸꓸ(n.Said, c.Said);
    return len(c.Said) > 0;
}

} // end lib_package
