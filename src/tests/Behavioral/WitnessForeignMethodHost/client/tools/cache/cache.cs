namespace go.WitnessForeignMethodHost.client.tools;

using strings = strings_package;
using metav1 = go.WitnessForeignMethodHost.apimachinery.meta.v1_package;
using v1 = go.WitnessForeignMethodHost.apimachinery.meta.v1_package;

partial class cache_package {

partial interface Object {
    @string GetName();
    @string GetNamespace();
}

partial struct tombstone {
    internal @string name;
}

internal static @string GetName⁔(/*this*/ ref tombstone t) { return t.name; }

partial interface ResourceEventHandler {
    void OnAdd(any obj);
    void OnDelete(any obj);
}

partial struct DeletedObject<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T OptionalObj;
}

internal static @string GetName⁔<T, TΔObject>(/*this*/ DeletedObject<T, TΔObject> d)
    where TΔObject : struct, ObjectΔshape<T>
{
    T zero = builtin.GoZero<T>();
    if (AreEqual(d.OptionalObj, zero)) {
        return "<nil>";
    }
    return TΔObject.GetName(d.OptionalObj);
}

internal static @string GetKey⁔<T, TΔObject>(/*this*/ DeletedObject<T, TΔObject> d)
    where TΔObject : struct, ObjectΔshape<T>
{
    d = d.ΔClone();

    @string ns = TΔObject.GetNamespace(d.OptionalObj); if (ns != ""u8) {
        return ns + "/"u8 + TΔObject.GetName(d.OptionalObj);
    }
    return TΔObject.GetName(d.OptionalObj);
}

partial interface TypedResourceEventHandler<T, TΔObject> 
    where TΔObject : struct, ObjectΔshape<T>{
    void OnAdd(T obj);
    void OnDelete(DeletedObject<T, TΔObject> obj);
}

partial struct TypedResourceEventHandlerFuncs<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Action<T> AddFunc;
    public Action<DeletedObject<T, TΔObject>> DeleteFunc;
}

internal static void OnAdd⁔<T, TΔObject>(/*this*/ TypedResourceEventHandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.AddFunc != nil) {
        r.AddFunc(obj);
    }
}

internal static void OnDelete⁔<T, TΔObject>(/*this*/ TypedResourceEventHandlerFuncs<T, TΔObject> r, DeletedObject<T, TΔObject> obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.DeleteFunc != nil) {
        r.DeleteFunc(obj);
    }
}

internal static TypedResourceEventHandler<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape> _ᴛ1ʗ = new TypedResourceEventHandlerFuncs<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>();

partial struct typedResourceEventHandler<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal TypedResourceEventHandler<T, TΔObject> handler;
}

internal static ResourceEventHandler _ᴛ2ʗ = new typedResourceEventHandlerжResourceEventHandler<ж<WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>(Ꮡ(new typedResourceEventHandler<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>()));

internal static void OnAdd⁔<T, TΔObject>(/*this*/ ref typedResourceEventHandler<T, TΔObject> h, any obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    h.handler.OnAdd(obj._<T>());
}

internal static void OnDelete⁔<T, TΔObject>(/*this*/ ref typedResourceEventHandler<T, TΔObject> h, any obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (obj == nil) {
        h.handler.OnDelete(new DeletedObject<T, TΔObject>());
        return;
    }
    h.handler.OnDelete(new DeletedObject<T, TΔObject>(OptionalObj: obj._<T>()));
}

public static @string Run() {
    ref var log = ref heap<slice<@string>>(out var Ꮡlog);

    ResourceEventHandler h = new typedResourceEventHandlerжResourceEventHandler<ж<WitnessForeignMethodHost.apimachinery.meta.v1_package.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>(Ꮡ(new typedResourceEventHandler<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>(
        handler: new TypedResourceEventHandlerFuncs<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>(
            AddFunc: [GoFunc("Run.func1")] (ж<metav1.ObjectMeta> o) => {
                var evalᴛ1 = new DeletedObject<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape>(OptionalObj: o).GetKey();
                Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "add "u8 + evalᴛ1);
            },
            DeleteFunc: [GoFunc("Run.func2")] (DeletedObject<ж<metav1.ObjectMeta>, v1ꓸObjectMetaжObjectΔshape> d) => {
                var evalᴛ2 = d.GetName();
                Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "delete "u8 + evalᴛ2);
            }
        )
    )));

    h.OnAdd(Ꮡ(new metav1.ObjectMeta(Name: "a")));
    h.OnAdd(Ꮡ(new metav1.ObjectMeta(Name: "b", Namespace: "ns")));
    h.OnDelete(Ꮡ(new metav1.ObjectMeta(Name: "c")));
    h.OnDelete(default);

    var t = Ꮡ(new tombstone(name: "gone"));
    var evalᴛ3 = t.GetName();
    log = append(log, "tombstone "u8 + evalᴛ3);

    return strings.Join(log, ", ");
}

} // end cache_package
