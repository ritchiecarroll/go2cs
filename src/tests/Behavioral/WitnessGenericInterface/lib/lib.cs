namespace go.WitnessGenericInterface;

using fmt = fmt_package;

partial class lib_package {

partial interface Object {
    @string Name();
}

partial interface Handler<T> 
    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    void OnAdd(T o);
}

partial struct Informer<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal Handler<T> h;
}

internal static void SetHandler⁔<T, TΔObject>(/*this*/ ref Informer<T, TΔObject> i, Handler<T> h)
    where TΔObject : struct, ObjectΔshape<T>
{ i.h = h; }

internal static partial void Add⁔<T, TΔObject>(/*this*/ ref Informer<T, TΔObject> i, T o)
    where TΔObject : struct, ObjectΔshape<T>
{
    o = o.ΔCopy();

    fmt.Println("adding", TΔObject.Name(o));
    i.h.OnAdd(o);
}

partial struct Holder<T> {
    public Handler<T> H;
}

partial interface Lister<T> 
    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    slice<T> List();
}

public static partial slice<@string> Names<T, TΔObject>(Lister<T> l)
    where TΔObject : struct, ObjectΔshape<T>
{
    slice<@string> names = default;
    foreach (var (_, o) in range(l.List())) {
        names = append(names, TΔObject.Name(o));
    }
    return names;
}

public static partial void Notify<T, TΔObject>(Handler<T> h, params variadic<T> itemsʗp)
    where TΔObject : struct, ObjectΔshape<T>
{
    var items = itemsʗp.sslice();

    foreach (var (_, o) in range(items)) {
        h.OnAdd(o);
    }
}

partial interface Store<T> :
    Handler<T>,
    Lister<T>

    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    (T, bool) Get(@string name);
}

partial interface Printer<T> 
    /* where T : fmt.Stringer (not a C# clause: a pointer does not implement fmt.Stringer) */{
    @string Print(T v);
}

partial struct Printers<T, TΔStringer>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    public slice<Printer<T>> All;
}

internal static partial slice<@string> /*out*/ Print⁔<T, TΔStringer>(/*this*/ Printers<T, TΔStringer> p, T v)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    slice<@string> @out = default;
    v = v.ΔCopy();

    foreach (var (_, one) in range(p.All)) {
        @out = append(@out, one.Print(v) + "/"u8 + TΔStringer.String(v));
    }
    return @out;
}

partial interface Node<T> 
    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    T Value();
    bool Next();
}

public static partial slice<@string> Walk<T, N, TΔObject, NΔNode>(N n)
    where TΔObject : struct, ObjectΔshape<T>
    where NΔNode : struct, NodeΔshape<N, T>
{
    n = n.ΔCopy();

    slice<@string> names = default;
    while (NΔNode.Next(n)) {
        names = append(names, TΔObject.Name(NΔNode.Value(n)));
    }
    return names;
}

partial struct Mem<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<T> items;
}

public static Store<T> NewMem<T, TΔObject>()
    where TΔObject : struct, ObjectΔshape<T>
{ return new MemжStore<T, TΔObject>(Ꮡ(new Mem<T, TΔObject>())); }

internal static void OnAdd⁔<T, TΔObject>(/*this*/ ref Mem<T, TΔObject> m, T o)
    where TΔObject : struct, ObjectΔshape<T>
{ m.items = append(m.items, o.ΔCopy()); }
internal static slice<T> List⁔<T, TΔObject>(/*this*/ ref Mem<T, TΔObject> m)
    where TΔObject : struct, ObjectΔshape<T>
{ return m.items; }
internal static partial (T found, bool ok) Get⁔<T, TΔObject>(/*this*/ ref Mem<T, TΔObject> m, @string name)
    where TΔObject : struct, ObjectΔshape<T>
{
    T found = builtin.GoZero<T>();

    foreach (var (_, vᴛ1) in range(m.items)) {
        var o = vᴛ1.ΔCopy();

        if (TΔObject.Name(o) == name) {
            return (o, true);
        }
    }
    return (found, false);
}

partial struct Walker<T, N, TΔObject, NΔNode>
    where TΔObject : struct, ObjectΔshape<T>
    where NΔNode : struct, NodeΔshape<N, T>
{
    public N Start;
}

internal static partial @string First⁔<T, N, TΔObject, NΔNode>(/*this*/ Walker<T, N, TΔObject, NΔNode> w)
    where TΔObject : struct, ObjectΔshape<T>
    where NΔNode : struct, NodeΔshape<N, T>
{
    w = w.ΔClone();

    NΔNode.Next(w.Start);
    return TΔObject.Name(NΔNode.Value(w.Start));
}

public partial interface Sink_T /*dyn*/ {
    @string Name();
}

partial interface Sink<T> 
    /* where T : Sink_T (not a C# clause: a pointer does not implement Sink_T) */{
    nint Put(T o);
}

partial struct Sinks<T, TΔSink_T>
    where TΔSink_T : struct, Sink_TΔshape<T>
{
    public slice<Sink<T>> All;
}

internal static partial nint /*sum*/ Put⁔<T, TΔSink_T>(/*this*/ ref Sinks<T, TΔSink_T> s, T o)
    where TΔSink_T : struct, Sink_TΔshape<T>
{
    nint sum = default;
    o = o.ΔCopy();

    foreach (var (_, one) in range(s.All)) {
        sum += one.Put(o) + len(TΔSink_T.Name(o));
    }
    return sum;
}

} // end lib_package
