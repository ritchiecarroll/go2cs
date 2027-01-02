namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct inner {
    internal nint w;
}

internal static void SetW(this ref inner i, nint w) { i.w = w; }
internal static nint GetW(this inner i) { return i.w; }

partial struct plain {
    internal nint v;
    /*embed*/ internal inner inner;
    internal inner @in;
    internal atomic.Int32 n;
}

internal static ж<plain> kept;

internal static void Set(this ref plain p, nint v) { p.v = v; }
internal static nint Get(this plain p) { return p.v; }

internal static void Keep(this ж<plain> Ꮡp, nint v) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.v = v;
    kept = Ꮡp;
}

internal static ж<plain> Add(this ж<plain> Ꮡp, nint v) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.v += v;
    return Ꮡp;
}

internal static nint Many(this ref plain p, params ꓸꓸꓸnint vsʗp) {
    var vs = vsʗp.sslice();

    p.v += len(vs);
    return p.v;
}

internal static partial Action<nint> value(this ж<plain> Ꮡp, nint v) {
    var f = Ꮡp.nilcheck().Set;
    f(v);
    return f;
}

internal static Func<nint> valueGet(this ref plain p) {
    var recvʗ1 = (p);
    return [GoWrapper("plain.Get-fm")] () => recvʗ1.Get();
}

internal static partial void valueKeep(this ж<plain> Ꮡp, nint v) {
    var f = Ꮡp.nilcheck().Keep;
    f(v);
}

internal static void paren(this ж<plain> Ꮡp, nint v) { Ꮡp.nilcheck().Keep(v); }
internal static void parens(this ж<plain> Ꮡp, nint v) { Ꮡp.nilcheck().Keep(v); }
internal static void keep(this ж<plain> Ꮡp, nint v) { Ꮡp.nilcheck().Keep(v); }
internal static ж<plain> add(this ж<plain> Ꮡp, nint v) { return Ꮡp.nilcheck().Add(v); }
internal static ж<plain> addPlain(this ж<plain> Ꮡp, nint v) { return Ꮡp.Add(v); }
internal static void set(this ref plain p, nint v) { (p).Set(v); }
internal static ж<plain> chain(this ж<plain> Ꮡp, nint v) { return Ꮡp.nilcheck().Add(v).Add(v); }

internal static partial void promoted(this ж<plain> Ꮡp, nint v) {
    var f = Ꮡp.nilcheck().SetW;
    f(v);
}

internal static void promotedCall(this ref plain p, nint v) { (p).SetW(v); }

internal static Func<nint> promotedGet(this ref plain p) {
    var recvʗ1 = (p);
    return [GoWrapper("inner.GetW-fm")] () => recvʗ1.GetW();
}

internal static partial void field(this ж<plain> Ꮡp, nint v) {
    var f = Ꮡp.Ꮡin.SetW;
    f(v);
}

internal static int32 atomicCall(this ж<plain> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return p.n.Add(1);
}

internal static partial int32 atomicValue(this ж<plain> Ꮡp) {
    var f = Ꮡp.Ꮡn.Add;
    return f(2);
}

internal static partial void passed(this ж<plain> Ꮡp, nint v) { apply(Ꮡp.nilcheck().Set, v); }

internal static void deferred(this ж<plain> Ꮡp, nint v) { GoFrame ᒐ = default; try {
    defer(Ꮡp.nilcheck().Set, v, ref ᒐ);
    defer(Ꮡp.nilcheck().Keep, v + 1, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawned(this ж<plain> Ꮡp, nint v) {
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("(*plain).spawned.func1")] () => {
        (Ꮡp.Value).Set(v);
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
}

internal static partial void expr(this ж<plain> Ꮡp, nint v) {
    var f = ((Action<ж<plain>, nint>)(main_package.Set));
    f(Ꮡp, v);
}

internal static partial nint variadic(this ж<plain> Ꮡp) {
    Funcꓸꓸꓸ<nint, nint> f = Ꮡp.nilcheck().Many;
    return f(1, 2, 3);
}

internal static plain /*x*/ only(this ref plain p) {
    plain x = new(nil);

    x = p;
    (p).v = 7;
    return x;
}

internal static partial void addr(this ж<plain> Ꮡp, nint v) {
    var recvʗ1 = (Ꮡp.nilcheck());
    var f = [GoWrapper("(*plain).Set-fm")] (nint p1) => recvʗ1.Set(p1);
    f(v);
}

internal static partial void shadow(this ж<plain> Ꮡp, nint v) {
    ref var p = ref Ꮡp.DerefOrNull();

    {
        var pΔ1 = Ꮡ(new plain());
        var f = pΔ1.nilcheck().Set;
        f(99);
    }
    (p).v = v;
}

internal static partial Action<nint> twice(this ж<plain> Ꮡp, ж<plain> q) {
    var f = q.nilcheck().Set;
    var g = Ꮡp.nilcheck().Set;
    f(1);
    return g;
}

internal static partial void goKeep(this ж<plain> Ꮡp, nint v, channel<bool> done) { goǃ(Ꮡp.nilcheck().Signal, v, done); }

internal static void Signal(this ж<plain> Ꮡp, nint v, channel<bool> done) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.v = v;
    kept = Ꮡp;
    done.ᐸꟷ(true);
}

partial struct list /*[]nint*/;

internal static void Push(this ref list l, nint v) { l = append(l, v); }

internal static partial void pushTwice(this ж<list> Ꮡl, nint v) {
    var f = Ꮡl.nilcheck().Push;
    f(v);
    f(v);
}

internal static nint Len(this list l) { return len(l); }

internal static partial nint length(this ref list l) {
    var recvʗ1 = (l);
    var f = [GoWrapper("list.Len-fm")] () => recvʗ1.Len();
    l = default;
    return f();
}

partial struct num /*num:nint*/;

internal static void Inc(this ref num n) { n++; }

internal static partial void incTwice(this ж<num> Ꮡn) {
    var f = Ꮡn.nilcheck().Inc;
    f();
    f();
}

partial struct box<T> {
    internal T v;
}

internal static void Set<T>(this ref box<T> b, T v) { assign(ref b.v, v); }
internal static Action<T> viaDeref<T>(this ж<box<T>> Ꮡb) { return Ꮡb.nilcheck().Set; }

internal static partial void apply(Action<nint> f, nint v) { f(v); }

internal static partial void main() {
    var p = Ꮡ(new plain());
    p.value(1)(2);
    fmt.Println(p.v);
    var g = p.valueGet();
    p.v = 3;
    fmt.Println(g(), p.v);
    p.valueKeep(4);
    fmt.Println(p.v, kept == p);
    kept = default;
    p.paren(5);
    fmt.Println(p.v, kept == p);
    kept = default;
    p.parens(6);
    fmt.Println(p.v, kept == p);
    kept = default;
    p.keep(7);
    fmt.Println(p.v, kept == p);
    fmt.Println(p.add(1) == p, p.addPlain(1) == p, p.chain(1) == p, p.v);
    p.set(8);
    p.promoted(9);
    fmt.Println(p.v, p.w);
    p.promotedCall(10);
    var h = p.promotedGet();
    p.w = 0;
    fmt.Println(h(), p.w);
    p.field(11);
    var evalᴛ1 = p.atomicCall();
    var evalᴛ2 = p.atomicValue();
    var evalᴛ3 = p.n.Load();
    fmt.Println(p.@in.w, evalᴛ1, evalᴛ2, evalᴛ3);
    p.passed(12);
    fmt.Println(p.v);
    p.deferred(13);
    fmt.Println(p.v);
    p.spawned(14);
    fmt.Println(p.v);
    p.expr(15);
    var evalᴛ4 = p.variadic();
    fmt.Println(p.v, evalᴛ4);
    p.addr(16);
    fmt.Println(p.v);
    p.shadow(17);
    fmt.Println(p.v);
    var q = Ꮡ(new plain());
    p.twice(q)(18);
    fmt.Println(p.v, q.v);
    var x = p.only();
    fmt.Println(x.v, p.v);
    var done = new channel<bool>(0);
    kept = default;
    p.goKeep(19, done);
    ᐸꟷ(done);
    fmt.Println(p.v, kept == p);
    ref var l = ref heap<list>(out var Ꮡl);
    Ꮡl.pushTwice(1);
    var evalᴛ5 = l.length();
    fmt.Println(l, evalᴛ5, l == nil);
    ref var n = ref heap(new num(), out var Ꮡn);
    Ꮡn.incTwice();
    fmt.Println(n);
    ref var b = ref heap<box<@string>>(new box<@string>(), out var Ꮡb);
    Ꮡb.viaDeref()("b");
    fmt.Println(b.v);
    ref var z = ref heap(new plain(), out var Ꮡz);
    Ꮡz.value(20);
    Ꮡz.keep(21);
    fmt.Println(z.v, kept == Ꮡz);
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("recovered", recover());
        }, ref ᒐ);
        ж<plain> np = default;
        np.value(1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
