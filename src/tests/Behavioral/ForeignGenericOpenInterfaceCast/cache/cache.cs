namespace go.ForeignGenericOpenInterfaceCast;

partial class cache_package {

partial interface Object {
    @string GetName();
}

partial struct Item<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T Obj;
}

internal static partial @string Key⁔<T, TΔObject>(/*this*/ Item<T, TΔObject> i)
    where TΔObject : struct, ObjectΔshape<T>
{ return "key/"u8 + TΔObject.GetName(i.Obj); }

partial interface Handler<T, TΔObject> 
    where TΔObject : struct, ObjectΔshape<T>{
    void OnAdd(T obj);
    Item<T, TΔObject> Wrap(T obj);
}

partial struct HandlerFuncs<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Action<T> AddFunc;
}

internal static partial void OnAdd⁔<T, TΔObject>(/*this*/ HandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.AddFunc != nil) {
        r.AddFunc(obj);
    }
}

internal static Item<T, TΔObject> Wrap⁔<T, TΔObject>(/*this*/ HandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{ return new Item<T, TΔObject>(Obj: obj.ΔCopy()); }

partial struct Informer<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<Handler<T, TΔObject>> handlers;
}

internal static void AddHandler⁔<T, TΔObject>(/*this*/ ref Informer<T, TΔObject> s, Handler<T, TΔObject> handler)
    where TΔObject : struct, ObjectΔshape<T>
{
    s.handlers = append(s.handlers, handler);
}

internal static partial void Add⁔<T, TΔObject>(/*this*/ ref Informer<T, TΔObject> s, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    obj = obj.ΔCopy();

    foreach (var (_, h) in range(s.handlers)) {
        h.OnAdd(obj);
        _ = h.Wrap(obj).Key();
    }
}

} // end cache_package
