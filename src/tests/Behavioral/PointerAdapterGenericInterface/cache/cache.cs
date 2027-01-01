namespace go.PointerAdapterGenericInterface;

using strings = strings_package;

partial class cache_package {

partial interface Object {
    @string GetName();
}

partial interface Informer {
    @string Run();
}

partial struct informer {
    internal @string name;
}

internal static @string Run⁔(/*this*/ ref informer i) { return "run "u8 + i.name; }

public static Informer NewInformer(@string name) { return new informerжInformer(Ꮡ(new informer(name: name))); }

partial struct Item<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T Obj;
}

internal static partial @string Key⁔<T, TΔObject>(/*this*/ Item<T, TΔObject> i)
    where TΔObject : struct, ObjectΔshape<T>
{ return "key/"u8 + TΔObject.GetName(i.Obj); }

partial interface TypedInformer<T, TΔObject> :
    Informer

    where TΔObject : struct, ObjectΔshape<T>{
    void AddTyped(T obj);
    Item<T, TΔObject> First();
    @string Names();
}

partial struct typedInformer<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    /*embed*/ public Informer Informer;
    internal ж<slice<T>> items;
}

internal static void AddTyped⁔<T, TΔObject>(/*this*/ typedInformer<T, TΔObject> s, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{ s.items.ValueSlot = append(s.items.ValueSlot, obj.ΔCopy()); }

internal static Item<T, TΔObject> First⁔<T, TΔObject>(/*this*/ typedInformer<T, TΔObject> s)
    where TΔObject : struct, ObjectΔshape<T>
{ return new Item<T, TΔObject>(Obj: (s.items.ValueSlot)[0].ΔCopy()); }

internal static partial @string Names⁔<T, TΔObject>(/*this*/ typedInformer<T, TΔObject> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    var names = new slice<@string>(0, len(s.items.ValueSlot));

    foreach (var (_, obj) in range(s.items.ValueSlot)) {
        names = append(names, TΔObject.GetName(obj));
    }

    return strings.Join(names, ";");
}

public static TypedInformer<T, TΔObject> NewTypedInformer<T, TΔObject>(Informer informer)
    where TΔObject : struct, ObjectΔshape<T>
{
    return new typedInformerжTypedInformer<T, TΔObject>(Ꮡ(new typedInformer<T, TΔObject>(Informer: informer, items: @new<slice<T>>())));
}

public static TypedInformer<T, TΔObject> NewValueTypedInformer<T, TΔObject>(Informer informer)
    where TΔObject : struct, ObjectΔshape<T>
{
    return new typedInformer<T, TΔObject>(Informer: informer, items: @new<slice<T>>());
}

} // end cache_package
