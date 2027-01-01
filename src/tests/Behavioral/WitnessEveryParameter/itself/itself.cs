namespace go.WitnessEveryParameter;

using fmt = fmt_package;

partial class itself_package {

partial struct node {
    internal nint v;
    internal ж<node> next;
}

internal static ж<node> Next⁔(/*this*/ ref node n) { return n.next; }
internal static nint Val⁔(/*this*/ ref node n) { return n.v; }

internal static ж<node> Link⁔(/*this*/ ж<node> Ꮡn, ж<node> m) {
    ref var n = ref Ꮡn.DerefOrNull();

    n.next = m;
    return Ꮡn;
}

internal static slice<ж<node>> All⁔(/*this*/ ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    return [Ꮡn, n.next];
}

internal static partial void Each⁔(/*this*/ ж<node> Ꮡn, Action<ж<node>> f) { f(Ꮡn); }

internal partial interface sum_PT<T, PT> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    ж<T> Next();
    nint Val();
}

internal static partial nint sum<T, PTΔsum_PT>(ж<T> Ꮡp)
    /* where PT : sum_PT<T, PT> (erased: PT renders as ж<T>) */
    where PTΔsum_PT : struct, sum_PTΔshape<ж<T>, T, ж<T>>
{
    ref var p = ref Ꮡp.DerefOrNull();

    nint s = 0;
    for (; Ꮡp != nil; Ꮡp = PTΔsum_PT.Next(Ꮡp), p = ref Ꮡp.DerefOrNull()) {
        s += PTΔsum_PT.Val(Ꮡp);
    }
    return s;
}

partial interface Linked<T, PT> {
    //  Type constraints: *T
    // Derived operators: none
    PT Link(PT _);
    slice<PT> All();
    void Each(Action<PT> _);
}

internal static partial nint /*n*/ join<T, PTΔLinked>(ж<T> a, ж<T> b)
    /* where PT : Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, LinkedΔshape<ж<T>, T, ж<T>>
{
    nint n = default;

    var c = PTΔLinked.Link(a, b);
    PTΔLinked.Each(c, [GoFunc("join[...].func1")] (ж<T> q) => {
        if (AreEqual(q, a)) {
            n = 100;
        }
    });
    foreach (var (_, q) in range(PTΔLinked.All(c))) {
        if (AreEqual(q, b) || AreEqual(q, a)) {
            n++;
        }
    }
    return n;
}

internal static partial slice<ж<T>> fresh<T, PTΔLinked>(nint n)
    /* where PT : Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, LinkedΔshape<ж<T>, T, ж<T>>
{
    slice<ж<T>> @out = default;
    foreach (var _ᴛ1 in range(n)) {
        var p = @new<T>();
        if (len(@out) > 0) {
            PTΔLinked.Link(p, @out[len(@out) - 1]);
        }
        @out = append(@out, p);
    }
    return @out;
}

partial interface list_PT<T, PT> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    ж<T> Next();
}

partial struct list<T, PTΔlist_PT>
    /* where PT : list_PT<T, PT> (erased: PT renders as ж<T>) */
    where PTΔlist_PT : struct, list_PTΔshape<ж<T>, T, ж<T>>
{
    internal ж<T> head;
}

internal static partial nint /*n*/ Len⁔<T, PTΔlist_PT>(/*this*/ list<T, PTΔlist_PT> l)
    /* where PT : list_PT<T, PT> (erased: PT renders as ж<T>) */
    where PTΔlist_PT : struct, list_PTΔshape<ж<T>, T, ж<T>>
{
    nint n = default;

    for (var p = l.head; p != nil; p = PTΔlist_PT.Next(p)) {
        n++;
    }
    return n;
}

public static void Run() {
    var l = Ꮡ(new node(1, Ꮡ(new node(2, Ꮡ(new node(3, nil))))));
    fmt.Println(sum<node, nodeжsum_PTΔshape>(l), sum<node, nodeжsum_PTΔshape>(l.next));
    fmt.Println(new list<node, nodeжlist_PTΔshape>(l).Len());
    fmt.Println(join<node, nodeжLinkedΔshape>(l, Ꮡ(new node(v: 7))), l.next.v);
    var f = fresh<node, nodeжLinkedΔshape>(3);
    fmt.Println(len(f), f[2].next == f[1], f[2].next.next == f[0]);
}

} // end itself_package
