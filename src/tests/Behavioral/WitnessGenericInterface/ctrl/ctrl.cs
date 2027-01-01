namespace go.WitnessGenericInterface;

using errors = errors_package;
using lib = go.WitnessGenericInterface.lib_package;
using go.WitnessGenericInterface;

partial class ctrl_package {

partial struct Controller<T, TΔObject>
    where TΔObject : struct, lib.ObjectΔshape<T>
{
    public lib.Handler<T> Handler;
}

internal static partial @string Run⁔<T, TΔObject>(/*this*/ Controller<T, TΔObject> c, T o)
    where TΔObject : struct, lib.ObjectΔshape<T>
{
    o = o.ΔCopy();

    c.Handler.OnAdd(o);
    return "ran "u8 + TΔObject.Name(o);
}

partial interface Reconciler<T> 
    /* where T : lib.Object (not a C# clause: a pointer does not implement lib.Object) */{
    error Reconcile(T o);
}

partial struct Request {
    public @string Name;
}

partial interface PlainReconciler {
    error Reconcile(Request r);
}

partial struct adapter<T> {
    internal map<@string, T> objects;
    internal Reconciler<T> inner;
}

public static error ErrNotFound = errors.New("not found");

internal static partial error Reconcile⁔<T>(/*this*/ ref adapter<T> a, Request r) {
    var (o, ok) = a.objects[r.Name, ꟷ];
    if (!ok) {
        return ErrNotFound;
    }
    return a.inner.Reconcile(o);
}

public static partial PlainReconciler AsReconciler<T, TΔObject>(Reconciler<T> inner, params variadic<T> objectsʗp)
    where TΔObject : struct, lib.ObjectΔshape<T>
{
    var objects = objectsʗp.sslice();

    var a = Ꮡ(new adapter<T>(objects: new map<@string, T>{}, inner: inner));
    foreach (var (_, vᴛ1) in range(objects)) {
        var o = vᴛ1.ΔCopy();

        var evalᴛ1 = TΔObject.Name(o);
        a.objects[evalᴛ1] = o.ΔCopy();
    }
    return new adapterжPlainReconciler<T>(a);
}

public static lib.Store<T> Stored<T, TΔObject>(params variadic<T> itemsʗp)
    where TΔObject : struct, lib.ObjectΔshape<T>
{
    var items = itemsʗp.sslice();

    var m = Ꮡ(new lib.Mem<T, TΔObject>());
    foreach (var (_, o) in range(items)) {
        m.OnAdd(o);
    }
    return new lib_MemжStore<T, TΔObject>(m);
}

} // end ctrl_package
