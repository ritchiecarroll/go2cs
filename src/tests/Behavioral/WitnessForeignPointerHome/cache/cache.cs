namespace go.WitnessForeignPointerHome;

using fmt = fmt_package;
using strings = strings_package;
using meta = go.WitnessForeignPointerHome.meta_package;
using go.WitnessForeignPointerHome;

partial class cache_package {

partial interface Object {
    @string GetName();
    @string GetNamespace();
}

partial interface Handler<T, TΔObject> 
    where TΔObject : struct, ObjectΔshape<T>{
    void OnAdd(T obj);
    void OnDelete(DeletedObject<T, TΔObject> obj);
}

partial struct DeletedObject<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public T OptionalObj;
}

internal static partial @string GetName⁔<T, TΔObject>(/*this*/ DeletedObject<T, TΔObject> d)
    where TΔObject : struct, ObjectΔshape<T>
{
    T zero = builtin.GoZero<T>();
    if (AreEqual(d.OptionalObj, zero)) {
        return "<missing>";
    }
    return TΔObject.GetName(d.OptionalObj);
}

partial struct HandlerFuncs<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Action<T> AddFunc;
    public Action<DeletedObject<T, TΔObject>> DeleteFunc;
}

internal static Handler<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape> _ᴛ1ʗ = new HandlerFuncs<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>();

internal static partial void OnAdd⁔<T, TΔObject>(/*this*/ HandlerFuncs<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.AddFunc != nil) {
        r.AddFunc(obj);
    }
}

internal static partial void OnDelete⁔<T, TΔObject>(/*this*/ HandlerFuncs<T, TΔObject> r, DeletedObject<T, TΔObject> obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    if (r.DeleteFunc != nil) {
        r.DeleteFunc(obj);
    }
}

partial struct FilteringHandler<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Func<T, bool> FilterFunc;
    public Handler<T, TΔObject> Handler;
}

internal static partial void OnAdd⁔<T, TΔObject>(/*this*/ FilteringHandler<T, TΔObject> r, T obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    obj = obj.ΔCopy();

    if (r.FilterFunc(obj)) {
        r.Handler.OnAdd(obj);
    }
}

internal static partial void OnDelete⁔<T, TΔObject>(/*this*/ FilteringHandler<T, TΔObject> r, DeletedObject<T, TΔObject> obj)
    where TΔObject : struct, ObjectΔshape<T>
{
    obj = obj.ΔClone();

    if (r.FilterFunc(obj.OptionalObj)) {
        r.Handler.OnDelete(obj);
    }
}

public static @string Run(slice<ж<meta.ObjectMeta>> objs) {
    ref var log = ref heap<slice<@string>>(out var Ꮡlog);
    var h = new FilteringHandler<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>(
        FilterFunc: [GoFunc("Run.func1")] (ж<meta.ObjectMeta> o) => o == nil || o.GetNamespace() != "skip"u8,
        Handler: new HandlerFuncs<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>(
            AddFunc: [GoFunc("Run.func2")] (ж<meta.ObjectMeta> o) => {
                var evalᴛ1 = o.GetName();
                Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "add "u8 + evalᴛ1);
            },
            DeleteFunc: [GoFunc("Run.func3")] (DeletedObject<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape> d) => {
                var evalᴛ2 = d.GetName();
                Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "delete "u8 + evalᴛ2);
            }
        )
    );
    foreach (var (_, o) in range(objs)) {
        h.OnAdd(o);
    }
    h.OnDelete(new DeletedObject<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>(OptionalObj: objs[0]));
    h.OnDelete(new DeletedObject<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>());
    return fmt.Sprint(len(log), ": ", strings.Join(log, ", "));
}

partial struct Named {
    public @string Name, Namespace;
}

internal static @string GetName⁔(/*this*/ Named n) { return n.Name; }
internal static @string GetNamespace⁔(/*this*/ Named n) { return n.Namespace; }

partial struct Wrapped<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Handler<T, TΔObject> Inner;
}

internal static partial void Add⁔<T, TΔObject>(/*this*/ Wrapped<T, TΔObject> w, params variadic<T> objsʗp)
    where TΔObject : struct, ObjectΔshape<T>
{
    var objs = objsʗp.sslice();

    foreach (var (_, o) in range(objs)) {
        w.Inner.OnAdd(o);
    }
    w.Inner.OnDelete(new DeletedObject<T, TΔObject>());
}

public static @string RunNamed() {
    ref var log = ref heap<slice<@string>>(out var Ꮡlog);
    var w = new Wrapped<Named, ObjectΔshapeOf<Named>>(Inner: new HandlerFuncs<Named, ObjectΔshapeOf<Named>>(
        AddFunc: [GoFunc("RunNamed.func1")] (Named n) => {
            var evalᴛ1 = n.GetName();
            Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "add "u8 + evalᴛ1);
        },
        DeleteFunc: [GoFunc("RunNamed.func2")] (DeletedObject<Named, ObjectΔshapeOf<Named>> d) => {
            var evalᴛ2 = d.GetName();
            Ꮡlog.ValueSlot = append(Ꮡlog.ValueSlot, "delete "u8 + evalᴛ2);
        }
    )
    );
    w.Add(new Named(Name: "x"), new Named(Name: "y", Namespace: "ns"));
    return strings.Join(log, ", ");
}

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void SetNamespace(@string ns);
}

public static partial slice<T> Move<T, PTΔSetter>(slice<T> objs, @string ns)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    foreach (var i in range(len(objs))) {
        PTΔSetter.SetNamespace(Ꮡ(objs, i), ns);
    }
    return objs;
}

public static @string RunMove() {
    var objs = Move<meta.ObjectMeta, metaꓸObjectMetaжSetterΔshape>(slice<meta.ObjectMeta>([new(Name: "p"), new(Name: "q")]), "moved");
    return objs[0].Name + "/"u8 + objs[0].Namespace + ", "u8 + objs[1].Name + "/"u8 + objs[1].Namespace;
}

} // end cache_package
