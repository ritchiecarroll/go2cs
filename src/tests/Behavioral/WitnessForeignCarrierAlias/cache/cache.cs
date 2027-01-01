namespace go.WitnessForeignCarrierAlias;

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

partial interface TypedResourceEventHandler<T, TΔObject> 
    where TΔObject : struct, ObjectΔshape<T>{
    void OnAdd(T obj);
    void OnDelete(T obj);
    Item<T, TΔObject> Wrap(T obj);
}

partial struct TypedResourceEventHandlerFuncs<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Action<T> AddFunc;
    public Action<T> DeleteFunc;
}

internal static partial void OnAdd⁔<T, TΔObject>(/*this*/ TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.AddFunc != nil) {
        r.AddFunc(obj);
    }
}

internal static partial void OnDelete⁔<T, TΔObject>(/*this*/ TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.DeleteFunc != nil) {
        r.DeleteFunc(obj);
    }
}

internal static Item<T, TΔObject> Wrap⁔<T, TΔObject>(/*this*/ TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{ return new Item<T, TΔObject>(Obj: obj.ΔCopy()); }

partial struct TypedInformer<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<TypedResourceEventHandler<T, TΔObject>> handlers;
}

internal static void AddTypedEventHandler⁔<T, TΔObject>(/*this*/ ref TypedInformer<T, TΔObject> s, TypedResourceEventHandler<T, TΔObject> handler)
    where TΔObject : struct, ObjectΔshape<T>
{
    s.handlers = append(s.handlers, handler);
}

internal static partial void Add⁔<T, TΔObject>(/*this*/ ref TypedInformer<T, TΔObject> s, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    obj = obj.ΔCopy();

    foreach (var (_, h) in range(s.handlers)) {
        h.OnAdd(obj);
    }
}

internal static partial slice<@string> /*keys*/ Delete⁔<T, TΔObject>(/*this*/ ref TypedInformer<T, TΔObject> s, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    slice<@string> keys = default;
    obj = obj.ΔCopy();

    foreach (var (_, h) in range(s.handlers)) {
        h.OnDelete(obj);
        keys = append(keys, h.Wrap(obj).Key());
    }

    return keys;
}

} // end cache_package
