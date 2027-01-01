namespace go.WitnessGenericInterface;

partial class lib_package {

public delegate void HandlerFunc<T>(T o);

internal static partial void OnAdd⁔<T>(/*this*/ HandlerFunc<T> f, T o) { f(o); }

partial struct Handlers<T, TΔObject> /*map[@string, Handler<T>]*/
    where TΔObject : struct, ObjectΔshape<T>;

internal static partial nint All⁔<T, TΔObject>(/*this*/ Handlers<T, TΔObject> s, T o)
    where TΔObject : struct, ObjectΔshape<T>
{
    o = o.ΔCopy();

    foreach (var (_, h) in s) {
        h.OnAdd(o);
    }
    return len(TΔObject.Name(o));
}

partial interface Chain<T> :
    Handler<T>

    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    Chain<T> With(Handler<T> h);
}

public static partial void Both<A, B, AΔObject, BΔObject>(Handler<A> a, Handler<B> b, A x, B y)
    where AΔObject : struct, ObjectΔshape<A>
    where BΔObject : struct, ObjectΔshape<B>
{
    y = y.ΔCopy();

    a.OnAdd(x);
    b.OnAdd(y);
}

partial struct seen<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<@string> names;
}

internal static partial void OnAdd⁔<T, TΔObject>(/*this*/ ref seen<T, TΔObject> s, T o)
    where TΔObject : struct, ObjectΔshape<T>
{
    var evalᴛ1 = TΔObject.Name(o);
    s.names = append(s.names, evalᴛ1);
}

internal partial interface Locally_adder<T> /*dyn*/ {
    void OnAdd(T o);
}

public static partial @string Locally<T, TΔObject>(T o)
    where TΔObject : struct, ObjectΔshape<T>
{
    o = o.ΔCopy();

    var s = Ꮡ(new seen<T, TΔObject>());
    Locally_adder<T> a = new seenжLocally_adder<T, TΔObject>(s);
    a.OnAdd(o);

    Handler<T> h = new seenжHandler<T, TΔObject>(s);
    h.OnAdd(o);

    if (!((any)h)._<Locally_adder<T>>(out _)) {
        return "not an adder";
    }
    if (((any)s.OrTypedNil())._<Handler<T>>(out var g)) {
        g.OnAdd(o);
    }
    return s.names[0] + s.names[1] + s.names[2];
}
// type HandlerOf[T Object] = Handler[T]

partial struct Tin<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T V;
}

internal static partial @string Name⁔<T, TΔObject>(/*this*/ ref Tin<T, TΔObject> b)
    where TΔObject : struct, ObjectΔshape<T>
{ return "box "u8 + TΔObject.Name(b.V); }
// type Box[T Object] = Tin[T]
// type Boxes[T Object] = map[string]Box[T]

} // end lib_package
