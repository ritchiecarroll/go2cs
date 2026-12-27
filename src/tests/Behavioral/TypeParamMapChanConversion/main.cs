namespace go;

using fmt = fmt_package;
using sort = sort_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Dict /*map[@string, nint]*/;
partial struct Other /*map[@string, nint]*/;
partial struct Pipe /*chan nint*/;
partial struct Recv /*<-chan nint*/;
partial struct Send /*chan<- nint*/;

internal static M conv<M, K, V>(map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return builtin.MapToType<M, K, V>(@in); }
internal static M ret<M, K, V>(map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return builtin.MapToType<M, K, V>(@in); }
internal static M decl<M, K, V>(map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    M m = builtin.MapToType<M, K, V>(@in);
    M n = builtin.GoZero<M>();
    n = builtin.MapToType<M, K, V>(@in);
    _ = n;
    return m;
}
internal static map<K, V> back<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return m.AsMap(); }
internal static map<K, V> backRet<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return m.AsMap(); }
internal static map<K, V> backVar<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    map<K, V> p = m.AsMap();
    var q = m.AsMap();
    q = m.AsMap();
    _ = q;
    return p;
}
internal static M same<M>(M m)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return (M)m; }
internal static Dict named<M>(M m)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return (Dict)(m.AsMap()); }
internal static M fromNamed<M>(Dict d)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return builtin.MapToType<M, @string, nint>((map<@string, nint>)(d)); }
internal static B across<A, B>(A a)
    where A : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<A>, new()
    where B : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<B>, new()
{ return builtin.MapToType<B, @string, nint>(a.AsMap()); }
internal static bool isNil<M>(map<@string, nint> @in)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return builtin.MapToType<M, @string, nint>(@in).IsNil; }
internal static nint pass<M>(M m)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return size(m.AsMap()) + size(m.AsMap()); }
internal static nint size(map<@string, nint> m) { return len(m); }
internal static void take<M>(M m, @string k)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ m[k] = 100; }

internal static void give<M>(map<@string, nint> @in)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    take<M>(builtin.MapToType<M, @string, nint>(@in), "given");
    take(builtin.MapToType<M, @string, nint>(@in), "conv");
}

internal static (M, slice<M>, map<@string, M>) many<M>(map<@string, nint> @in)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    return (builtin.MapToType<M, @string, nint>(@in), slice<M>([builtin.MapToType<M, @string, nint>(@in), builtin.MapToType<M, @string, nint>(@in)]), new map<@string, M>{["x"] = builtin.MapToType<M, @string, nint>(@in)});
}
internal partial struct field_s<M> /*dyn*/ {
    internal M m;
}

internal static M field<M>(map<@string, nint> @in)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    var s = new field_s<M>(builtin.MapToType<M, @string, nint>(@in));
    s.m = builtin.MapToType<M, @string, nint>(@in);
    return s.m;
}

internal static (M, bool) nilled<M>()
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    var m = (M)default;
    return (m, m.IsNil);
}

internal partial struct litMaps_R1 /*dyn*/ {
    internal map<@string, nint> m;
}

internal static (slice<map<@string, nint>>, litMaps_R1) litMaps<M>(M m)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    var c = new channel<map<@string, nint>>(1);
    c.ᐸꟷ(m.AsMap());
    return (slice<map<@string, nint>>([m.AsMap(), ᐸꟷ(c)]), new litMaps_R1(m.AsMap()));
}
internal static bool nilledC<C>()
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{ return GoReflect.IsNilGoValue(((C)default)); }
internal static (slice<channel<nint>>, slice</*<-*/channel<nint>>, map<@string, channel<nint>>) lits<C>(C c)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    return (slice<channel<nint>>([c.AsChannel()]), slice</*<-*/channel<nint>>([c.AsChannel().AsRecvOnly()]), new map<@string, channel<nint>>{["c"] = c.AsChannel()});
}
internal static any ifaces<M>(map<@string, nint> @in)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{ return builtin.MapToType<M, @string, nint>(@in); }

partial struct box<M, K, V>
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    internal M m;
}

internal static void set<M, K, V>(this ref box<M, K, V> b, map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ b.m = builtin.MapToType<M, K, V>(@in); }
internal static map<K, V> plain<M, K, V>(this box<M, K, V> b)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return b.m.AsMap(); }
internal static box<M, K, V> newBox<M, K, V>(map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return new box<M, K, V>(m: builtin.MapToType<M, K, V>(@in)); }

internal static channel<E> plainC<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.AsChannel(); }
internal static channel<E> plainRet<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.AsChannel(); }
internal static /*<-*/channel<E> recvOnly<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.AsChannel().AsRecvOnly(); }
internal static /*<-*/channel<E> recvRet<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.AsChannel().AsRecvOnly(); }
internal static channel/*<-*/<E> sendOnly<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.AsChannel().AsSendOnly(); }
internal static C toC<C, E>(channel<E> c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return builtin.ChanToType<C, E>(c); }
internal static C toCRet<C, E>(channel<E> c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return builtin.ChanToType<C, E>(c); }
internal static any dir<C>(C c)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{ return c.AsChannel().AsRecvOnly(); }
internal static Pipe namedC<C>(C c)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{ return (Pipe)(c.AsChannel()); }

internal static void passC<C>(C c, nint v)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    put(c.AsChannel().AsSendOnly(), v);
    put(c.AsChannel().AsSendOnly(), v);
}

internal static void put(channel/*<-*/<nint> c, nint v) { c.ᐸꟷ(v); }
internal static /*<-*/channel<nint> recvParam<C>(C c)
    where C : /* ~<-chan int */ IChannel<nint>, ISupportMake<C>, new()
{ return c.AsChannel().AsRecvOnly(); }

internal static (E, bool) @try<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{
    var cᴛ1 = c.AsChannel();
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v, out var ok): {
        return (v, ok);
    }
    default: {
        E z = builtin.GoZero<E>();
        return (z, false);
    }}
}
internal static (E v, bool got) tryRecv<C, E>(C c)
    where C : /* ~<-chan E */ IChannel<E>, ISupportMake<C>, new()
{
    E v = builtin.GoZero<E>();
    bool got = default;

    var cᴛ1 = c.AsChannel();
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out v): {
        return (v, true);
    }
    default: {
        break;
    }}
    return (v, got);
}
internal static bool trySend<C, E>(C c, E v)
    where C : /* ~chan<- E */ IChannel<E>, ISupportMake<C>, new()
{
    v = v.ΔCopy();

    var cᴛ1 = c.AsChannel().ᐸꟷ(v.ΔCopy(), ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        return true;
    }
    default: {
        return false;
    }}
}
internal static @string both<C, D>(C c, D d, /*<-*/channel<bool> stop)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
    where D : /* ~chan string */ IChannel<@string>, ISupportMake<D>, new()
{
    @string r = "";
    for (nint n = 0; n < 4; n++) {
        var cᴛ1 = c.AsChannel();
        var dᴛ1 = d.AsChannel();
        var stopᴛ1 = stop;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ), ᐸꟷ(dᴛ1, ꓸꓸꓸ), ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            r += fmt.Sprint(v, " ");
            break;
        }
        case 1 when dᴛ1.ꟷᐳ(out var s, out var ok): {
            r += fmt.Sprint(s, ok, " ");
            break;
        }
        case 2 when stopᴛ1.ꟷᐳ(out _): {
            return r + "stop"u8;
        }}
    }
    return r;
}
internal static void relay<C>(C @in, C @out)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    foreach (nint v in @in) {
        var outᴛ1 = @out.AsChannel().ᐸꟷ(v * 2, ꓸꓸꓸ);
        switch (select(outᴛ1)) {
        case 0: {
            break;
        }}
    }
    @out.Close();
}
internal static @string nilCase<C>(C c)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    var cᴛ1 = c.AsChannel();
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out _): {
        return "got";
    }
    default: {
        return "default";
    }}
}

internal static slice<@string> keys(map<@string, nint> m) {
    slice<@string> ks = default;
    foreach (var (k, _) in m) {
        ks = append(ks, k);
    }
    sort.Strings(ks);
    return ks;
}

internal static partial void main() {
    var @in = new map<@string, nint>{["a"] = 1};
    var d = conv<Dict, @string, nint>(@in);
    d["b"] = 2;
    fmt.Println(@in, len(ret<Dict, @string, nint>(@in)), len(decl<map<@string, nint>, @string, nint>(@in)), len(decl<Dict, @string, nint>(@in)));
    var p = back<Dict, @string, nint>(d);
    p["c"] = 3;
    fmt.Println(len(@in), len(backRet<Dict, @string, nint>(d)), len(backVar<Dict, @string, nint>(d)), len(back<map<@string, nint>, @string, nint>(@in)));
    fmt.Printf("%T %T %T %T %T\n"u8, d, p, same(d), named(d), fromNamed<Other>(d));
    fmt.Printf("%T %v %v %v\n"u8, across<Dict, Other>(d), isNil<Dict>(default), isNil<Dict>(@in), isNil<map<@string, nint>>(default));
    give<Dict>(@in);
    give<map<@string, nint>>(@in);
    fmt.Println(pass(d), keys(@in));
    var (x, y, z) = many<Dict>(@in);
    x["d"] = 4;
    fmt.Println(len(y[0]), len(y[1]), len(z["x"]), len(field<Other>(@in)));
    var (_, isDict) = ifaces<Dict>(@in)._<Dict>(ᐧ);
    var (_, isPlain) = ifaces<map<@string, nint>>(@in)._<map<@string, nint>>(ᐧ);
    fmt.Println(isDict, isPlain);
    var b = newBox<Dict, @string, nint>(@in);
    b.set(new map<@string, nint>{["z"] = 26});
    fmt.Println(b.plain(), b.m);

    var (ms, st) = litMaps(new Dict(new map<@string, nint>{["l"] = 1}));
    ms[0].Set("m", 2);
    fmt.Println(len(ms[1]), len(st.m));
    var (nd, isNilD) = nilled<Dict>();
    fmt.Println(nd == nil, isNilD, nilledC<Pipe>());
    var c = new channel<nint>(4);
    var k = new Pipe(4);
    plainC<Pipe, nint>(k).ᐸꟷ(1);
    plainRet<Pipe, nint>(k).ᐸꟷ(2);
    sendOnly<Pipe, nint>(k).ᐸꟷ(3);
    fmt.Println(ᐸꟷ(recvOnly<Pipe, nint>(k)), ᐸꟷ(recvRet<Pipe, nint>(k)), len(k), cap(plainC<Pipe, nint>(k)));
    toC<Pipe, nint>(c).ᐸꟷ(4);
    toCRet<Pipe, nint>(c).ᐸꟷ(5);
    fmt.Println(ᐸꟷ(c), ᐸꟷ(c));
    fmt.Printf("%T %T %T %T %T %T\n"u8, dir(c), dir(k), toC<Pipe, nint>(c), plainC<Pipe, nint>(k), namedC(c), (recvOnly<Pipe, nint>(k)).AsRecvOnly());
    passC(k, 7);
    fmt.Println(ᐸꟷ<nint>(k), ᐸꟷ<nint>(k), ᐸꟷ<nint>(k));
    c.ᐸꟷ(8);
    fmt.Println(ᐸꟷ(recvParam<Recv>(c)));
    var (ᴛ1, ᴛ2) = @try<Pipe, nint>(k);
    fmt.Println(ᴛ1, ᴛ2);
    k.ᐸꟷ(9);
    var (ᴛ3, ᴛ4) = @try<Pipe, nint>(k);
    fmt.Println(ᴛ3, ᴛ4);
    c.ᐸꟷ(10);
    var (ᴛ5, ᴛ6) = tryRecv<Recv, nint>((Recv)c);
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = tryRecv</*<-*/channel<nint>, nint>(c.AsRecvOnly());
    fmt.Println(ᴛ7, ᴛ8);
    var one = new channel<nint>(1);
    fmt.Println(trySend<Send, nint>((Send)one, 11), trySend<Send, nint>((Send)one, 12), trySend<channel/*<-*/<nint>, nint>(one.AsSendOnly(), 13), ᐸꟷ(one));
    close<nint>(k);
    var (ᴛ9, ᴛ10) = @try<Pipe, nint>(k);
    fmt.Println(ᴛ9, ᴛ10);
    var (s, stop) = (new channel<@string>(2), new channel<bool>(1));
    s.ᐸꟷ("s");
    var stopʗ1 = stop;
    @string r = both(new Pipe(0), s, func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] /*<-*/channel<bool> () => {
        var stopʗ2 = stopʗ1;
        goǃ([GoFunc("main.func1.1")] () => {
            stopʗ2.ᐸꟷ(true);
        });
        return stopʗ1.AsRecvOnly();
    })());
    fmt.Println(r == "strue stop"u8 || r == "stop"u8);
    var (i, o) = (new Pipe(0), new Pipe(0));
    goǃ(relay, i, o);
    var iʗ1 = i;
    goǃ([GoFunc("main.func2")] () => {
        iʗ1.ᐸꟷ(1);
        iʗ1.ᐸꟷ(2);
        close<nint>(iʗ1);
    });
    foreach (var v in o) {
        fmt.Print(v, " ");
    }
    fmt.Println(nilCase<Pipe>(default), nilCase<channel<nint>>(default));
    var (l1, l2, l3) = lits(new Pipe(5));
    l1[0].ᐸꟷ(1);
    fmt.Printf("%d %d %d %T %T\n"u8, len(l1[0]), len(l2[0]), len(l3["c"]), l1[0], (l2[0]).AsRecvOnly());
    fmt.Println(plainC<Pipe, nint>(k) == plainRet<Pipe, nint>(k), ((channel<nint>)k) == plainC<Pipe, nint>(k), plainC<Pipe, nint>(default) == nil);
}

} // end main_package
