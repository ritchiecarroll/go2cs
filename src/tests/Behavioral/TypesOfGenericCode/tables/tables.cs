global using Any = object;
global using Else = object;

namespace go.TypesOfGenericCode;

using fmt = fmt_package;
using static reflect_package;
using sort = sort_package;
using sync = sync_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using reflect = reflect_package;

partial class tables_package {

internal static reflect.Type of<T>(T v) {
    v = v.ΔCopy();

    return TypeOf((v).OrTypedNilOf());
}

partial struct counter {
    internal map<reflect.Type, nint> m;
    internal sync.Map s;
    internal sync.Mutex mu;
}

internal static (nint, any, bool) bump<T>(ж<counter> Ꮡc, T v) {
    v = v.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    var t = TypeOf((v).OrTypedNilOf());
    c.m[t]++;
    var (n, ok) = Ꮡc.Ꮡs.LoadOrStore(t, c.m[t]);
    return (c.m[t], n, ok);
}

internal static partial slice<@string> /*r*/ keys(map<reflect.Type, nint> m) {
    slice<@string> r = default;

    foreach (var (k, v) in m) {
        r = append(r, fmt.Sprint(k.Kind(), v));
    }
    sort.Strings(r);
    return r;
}

internal static void maps<T, Tᴺ>(T v) {
    v = v.ΔCopy();

    var (named, plain) = (TypeOf((v.ΔCopy()).OrTypedNilOf()), of(v));
    _ = plain;
    fmt.Println("== maps");
    var m = new map<reflect.Type, nint>{};
    m[of(v)] = 1;
    m[TypeFor<Tᴺ>()]++;
    m[named] += 5;
    var evalᴛ1 = len(m);
    var evalᴛ2 = of(v);
    var evalᴛ3 = keys(m);
    fmt.Println(evalᴛ1, m[named], m[evalᴛ2], evalᴛ3);
    delete(m, named);
    fmt.Println(len(m), m[of(v)]);
    m[named] = 3;
    delete(m, of(v));
    var (_, ok) = m[named, ꟷ];
    fmt.Println(len(m), ok);
    var a = new map<any, @string>{[of(v)] = "x"};
    a[named] += "y"u8;
    fmt.Println(len(a), a[named]);
    var c = Ꮡ(new counter(m: new map<reflect.Type, nint>{}));
    var (ᴛ1, ᴛ2, ᴛ3) = bump(c, v);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    c.m[named]++;
    var (ᴛ4, ᴛ5, ᴛ6) = bump(c, v);
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    fmt.Println(c.m[named], len(c.m));
}

internal static partial void syncs<T>(T v, Func<reflect.Type> g, reflect.Type n) {
    fmt.Println("== sync");
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<reflect.Type>[]{array<reflect.Type>([g(), n]), array<reflect.Type>([n, g()])}.slice(), 2))) {
        var p = vᴛ1.Clone();

        ref var sΔ1 = ref heap(new sync.Map(), out var ᏑsΔ1);
        ᏑsΔ1.Store(p[0], (nint)1);
        var (ᴛ7, ᴛ8) = ᏑsΔ1.Swap(p[1], (nint)2);
        fmt.Println(ᴛ7, ᴛ8);
        var (ᴛ9, ᴛ10) = ᏑsΔ1.LoadOrStore(p[1], (nint)3);
        fmt.Println(ᴛ9, ᴛ10);
        var (ᴛ11, ᴛ12) = ᏑsΔ1.Load(p[0]);
        fmt.Println(ᴛ11, ᴛ12);
        fmt.Println(ᏑsΔ1.CompareAndSwap(p[1], (nint)2, (nint)4), ᏑsΔ1.CompareAndSwap(p[0], (nint)2, (nint)5));
        fmt.Println(ᏑsΔ1.CompareAndDelete(p[1], (nint)5), ᏑsΔ1.CompareAndDelete(p[1], (nint)4));
        ᏑsΔ1.Store(p[1], (nint)6);
        var (ᴛ13, ᴛ14) = ᏑsΔ1.LoadAndDelete(p[0]);
        fmt.Println(ᴛ13, ᴛ14);
        ᏑsΔ1.Store(p[0], (nint)7);
        ᏑsΔ1.Delete(p[1]);
        nint kΔ1 = 0;
        ᏑsΔ1.Range([GoFunc("syncs[...].func1")] (any a, any b) => {
            kΔ1++;
            return true;
        });
        fmt.Println(kΔ1);
    }
    ref var s = ref heap(new sync.Map(), out var Ꮡs);
    [GoFunc("syncs[...].func2")] any next(reflect.Type t) {
        var (x, _) = Ꮡs.LoadOrStore(t, @new<nint>());
        x._<ж<nint>>().Value++;
        return x._<ж<nint>>().Value;
    }
    fmt.Println(next(n), next(g()), next(n));
    ref var w = ref heap(new sync.WaitGroup(), out var Ꮡw);
    ref var many = ref heap(new sync.Map(), out var Ꮡmany);
    foreach (var i in range(8)) {
        Ꮡw.Add(1);
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("syncs[...].func3")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡw.Done, ref ᒐ);
            var t = n;
            if (i % 2 == 0) {
                t = g();
            }
            foreach (var _ᴛ1 in range(200)) {
                Ꮡmany.LoadOrStore(t, i);
                Ꮡmany.Load(t);
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡw.Wait();
    nint k = 0;
    Ꮡmany.Range([GoFunc("syncs[...].func4")] (any a, any b) => {
        k++;
        return true;
    });
    fmt.Println(k);
}

partial struct info {
    internal @string name;
    internal reflect.Type t;
}

internal static partial void caches(reflect.Type b, reflect.Type g) {
    fmt.Println("== caches");
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<reflect.Type>[]{array<reflect.Type>([b, g]), array<reflect.Type>([g, b])}.slice(), 2))) {
        var p = vᴛ1.Clone();

        [GoFunc("caches.func1")] nint /*n*/ count(ж<sync.Map> mΔ1) {
            nint n = default;
            mΔ1.Range([GoFunc("caches.func1.1")] (any k, any v) => {
                n++;
                return true;
            });
            return n;
        }
        ref var names = ref heap(new sync.Map(), out var Ꮡnames);
        ref var pointers = ref heap(new sync.Map(), out var Ꮡpointers);
        ref var records = ref heap(new sync.Map(), out var Ꮡrecords);
        foreach (var (_, t) in range(p.ΔRangeSnapshot())) {
            Ꮡnames.LoadOrStore(t, t.Kind().String() + " of " + fmt.Sprint(t.NumMethod()));
            Ꮡnames.LoadOrStore(t, t.String());
            Ꮡpointers.LoadOrStore(t, PointerTo(t));
        }
        var (x, _) = Ꮡrecords.LoadOrStore(p[0], Ꮡ(new info(p[0].String(), p[0])));
        var (y, loaded) = Ꮡrecords.LoadOrStore(p[1], Ꮡ(new info(p[1].String(), p[1])));
        fmt.Println(count(Ꮡnames), count(Ꮡpointers), count(Ꮡrecords), AreEqual(x, y), loaded);
        ref var m = ref heap(new sync.Map(), out var Ꮡm);
        Ꮡm.Store(p[0], p[0].String());
        var (old, ok) = Ꮡm.Swap(p[1], p[1].String());
        fmt.Println(AreEqual(old, p[0].String()), ok, Ꮡm.CompareAndSwap(p[0], p[1].String(), "x"));
        Ꮡm.LoadAndDelete(p[1]);
        (_, ok) = Ꮡm.Load(p[0]);
        fmt.Println(ok, count(Ꮡm));
        ref var all = ref heap(new sync.Map(), out var Ꮡall);
        foreach (var (_, t) in range(slice<reflect.Type>([TypeOf((nint)1), p[0], TypeOf(""), p[1], of<nint>(1), of((@string)"")]))) {
            Ꮡall.LoadOrStore(t, t.String());
        }
        fmt.Println(count(Ꮡall));
    }
    fmt.Println(ValueOf(b).Pointer() == ValueOf(g).Pointer(), ValueOf(b).Pointer() == ValueOf(TypeOf((nint)1)).Pointer());
}

internal static void two(reflect.Type a, reflect.Type b) {
    fmt.Println("== two names");
    var m = new map<reflect.Type, @string>{[a] = "a", [b] = "b"};
    m[a] += "1"u8;
    fmt.Println(len(m), m[a], m[b]);
    delete(m, a);
    fmt.Println(len(m), m[a] == "", m[b]);
    ref var s = ref heap(new sync.Map(), out var Ꮡs);
    Ꮡs.Store(a, (nint)1);
    Ꮡs.Store(b, (nint)2);
    var (ᴛ15, ᴛ16) = Ꮡs.Swap(a, (nint)3);
    fmt.Println(ᴛ15, ᴛ16);
    Ꮡs.Delete(b);
    var (ᴛ17, ᴛ18) = Ꮡs.Load(a);
    fmt.Println(ᴛ17, ᴛ18);
    var (ᴛ19, ᴛ20) = Ꮡs.Load(b);
    fmt.Println(ᴛ19, ᴛ20);
}

public static void Run() {
    maps<slice<Any>, slice<Anyᴅ>>(slice<Any>([(nint)1]));
    maps<map<@string, slice</*<-*/channel<nint>>>, map<@string, slice<global::go.golib.RecvChanᴅ<nint>>>>(new map<@string, slice</*<-*/channel<nint>>>{});
    maps<Action<Any>, Action<Anyᴅ>>([GoFunc("Run.func1")] (Any _) => {
    });
    maps<nint, nint>(1);
    syncs(slice<Any>([]), [GoFunc("Run.func2")] () => of(slice<Any>([])), TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))));
    syncs(new map<Any, nint>{}, [GoFunc("Run.func3")] () => of(new map<Any, nint>{}), TypeFor<map<Anyᴅ, nint>>());
    syncs((@string)"", [GoFunc("Run.func4")] () => of((@string)""), TypeOf("x"));
    caches(TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), of(slice<Any>([])));
    caches(TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), of(slice</*<-*/channel<nint>>([])));
    caches(TypeOf(""), of((@string)""));
    two(TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), TypeOf(global::go.golib.DeclaredType.Of(slice<Else>([]), typeof(slice<Elseᴅ>))));
    two(TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))));
    two(TypeOf(slice<nint>([])), TypeOf(slice<@string>([])));
    var m = new map<any, nint>{};
    MapOf(TypeFor<nint>(), TypeFor<nint>());
    var v = ValueOf(m);
    v.SetMapIndex(ValueOf(of(slice<Any>([]))), ValueOf((nint)1));
    v.SetMapIndex(ValueOf(TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), ValueOf((nint)2));
    fmt.Println(len(m), v.MapIndex(ValueOf(of(slice<Any>([])))));
    v.SetMapIndex(ValueOf(TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), new Value());
    fmt.Println(len(m));
    var x = new map<reflect.Type, nint>{[of(slice<Any>([]))] = 1, [TypeOf("")] = 2};
    var y = new map<reflect.Type, nint>{[TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))] = 5};
    foreach (var (k, e) in y) {
        x[k] = e;
    }
    fmt.Println(len(x), x[TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))]);
}

} // end tables_package
