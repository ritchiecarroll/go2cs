namespace go;

using fmt = fmt_package;
using cache = ForeignGenericOpenInterfaceCast.cache_package;
using lib = ForeignGenericOpenInterfaceCast.lib_package;
using ForeignGenericOpenInterfaceCast;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct pod {
    internal @string name;
}

internal static @string GetName(this ref pod p) { return p.name; }

internal static void register<T, TΔObject>(ж<cache.Informer<T, TΔObject>> Ꮡinf, @string tag)
    where TΔObject : struct, cache.ObjectΔshape<T>
{
    ref var inf = ref Ꮡinf.DerefOrNull();

    inf.AddHandler(new cache_HandlerFuncsᴠHandler<T, TΔObject>(new cache.HandlerFuncs<T, TΔObject>(
        AddFunc: [MethodImpl(MethodImplOptions.NoInlining), GoFunc("register[...].func1")] (T obj) => {
            fmt.Println(tag, "value add", TΔObject.GetName(obj));
        }
    )));
    inf.AddHandler(new cache_HandlerFuncsжHandler<T, TΔObject>(Ꮡ(new cache.HandlerFuncs<T, TΔObject>(
        AddFunc: [MethodImpl(MethodImplOptions.NoInlining), GoFunc("register[...].func2")] (T obj) => {
            fmt.Println(tag, "pointer add", TΔObject.GetName(obj));
        }
    ))));
}

internal static lib.Getter<T> wrap<T>(T v) { return new lib_BoxᴠGetter<T>(new lib.Box<T>(V: v.ΔCopy())); }

internal static lib.Getter<T> wrapPointer<T>(T v) { return new lib_BoxжGetter<T>(Ꮡ(new lib.Box<T>(V: v.ΔCopy()))); }

internal static lib.Valuer<V> values<K, V>(K k, V v) { return new lib_PairᴠValuer<K, V>(new lib.Pair<K, V>(Key: k.ΔCopy(), Val: v.ΔCopy())); }

internal static lib.Getter<slice<T>> nested<T>(T v) { return new lib_BoxᴠGetter<slice<T>>(new lib.Box<slice<T>>(V: [v.ΔCopy()])); }

internal static lib.Getter<map<@string, T>> keyed<T>(T v) {
    return new lib_BoxжGetter<map<@string, T>>(Ꮡ(new lib.Box<map<@string, T>>(V: new map<@string, T>{["k"] = v.ΔCopy()})));
}

internal static lib.Valuer<T> same<T>(T v) { return new lib_PairᴠValuer<T, T>(new lib.Pair<T, T>(Key: v.ΔCopy(), Val: v.ΔCopy())); }

internal static lib.Getter<Func<T>> deferred<T>(T v) {
    v = v.ΔCopy();

    return new lib_BoxжGetter<Func<T>>(Ꮡ(new lib.Box<Func<T>>(V: [GoFunc("deferred[...].func1")] () => v.ΔCopy())));
}

internal static partial void main() {
    var inf = Ꮡ(new cache.Informer<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>());

    inf.AddHandler(new cache_HandlerFuncsᴠHandler(new cache.HandlerFuncs<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(
        AddFunc: [GoFunc("main.func1")] (ж<pod> obj) => {
            fmt.Println("closed value add", obj.GetName());
        }
    )));
    inf.AddHandler(new cache_HandlerFuncsжHandler(Ꮡ(new cache.HandlerFuncs<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(
        AddFunc: [GoFunc("main.func2")] (ж<pod> obj) => {
            fmt.Println("closed pointer add", obj.GetName());
        }
    ))));

    register<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(inf, "open");
    inf.Add(Ꮡ(new pod(name: "a")));

    lib.Getter<nint> g = new lib_BoxᴠGetter<nint>(new lib.Box<nint>(V: 1));
    lib.Getter<@string> gp = new lib_BoxжGetter<@string>(Ꮡ(new lib.Box<@string>(V: "one")));
    lib.Valuer<bool> pv = new lib_PairᴠValuer<@string, bool>(new lib.Pair<@string, bool>(Key: "k", Val: true));

    fmt.Println("closed", g.Get(), gp.Get(), pv.Value());
    fmt.Println("open", wrap<nint>(7).Get(), wrapPointer<@string>((@string)"s").Get(), values<@string, float64>((@string)"k", 2.5D).Value());
    var evalᴛ1 = nested<nint>(4);
    var evalᴛ2 = evalᴛ1.Get();
    var evalᴛ3 = keyed<@string>((@string)"m");
    var evalᴛ4 = evalᴛ3.Get();
    var evalᴛ5 = same<nint>(9);
    var evalᴛ6 = evalᴛ5.Value();
    fmt.Println("composite", evalᴛ2, evalᴛ4["k"], evalᴛ6);
    fmt.Println("func", deferred<nint>(5).Get()());
}

} // end main_package
