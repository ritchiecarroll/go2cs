namespace go;

using lib = ConstraintFuncType.lib_package;
using fmt = fmt_package;
using iter = iter_package;
using runtime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;
using ConstraintFuncType;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal delegate (bool, error) cond();
public delegate nint Wrapper(nint _);

public static partial nint Twice(this Wrapper w, nint v) { return w(w(v)); }

internal static partial bool poll<F>(F f)
    where F : /* ~func() (bool, error) */ global::System.Delegate
{
    var (ok, err) = global::go.golib.GoFuncConversion.As<Func<(bool, error)>>(f)();
    return ok && err == nil;
}

internal static Wrapper conv<F>(F f)
    where F : /* ~func(int) int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Wrapper>(f); }

internal static F back<F>(nint n)
    where F : /* ~func(int) int */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>([GoFunc("back[...].func1")] (nint v) => v + n));
}

internal static F compose<F>(F a, F b)
    where F : /* ~func(int) int */ global::System.Delegate
{
    if (a == default) {
        return b;
    }
    F c = builtin.GoZero<F>();
    c = global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("compose[...].func1")] (nint v) => global::go.golib.GoFuncConversion.As<Func<nint, nint>>(b)(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(a)(v))));
    return c;
}

internal static partial slice<T> /*out*/ collect<T, I>(I seq)
    where I : /* ~func(func(T) bool) */ global::System.Delegate
{
    slice<T> @out = default;

    global::go.golib.GoFuncConversion.As<Action<Func<T, bool>>>(seq)([GoFunc("collect[...].func1")] (T v) => {
        @out = append(@out, v.ΔCopy());
        return true;
    });
    return @out;
}

internal static partial nint apply(Func<nint, nint> f, nint v) { return f(v); }

internal static nint pass<F>(F f)
    where F : /* ~func(int) int */ global::System.Delegate
{ return apply(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f), 1) + apply(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(((F)f)), 2); }

partial struct Box<F>
    where F : /* ~func() int */ global::System.Delegate
{
    internal F f;
}

internal static partial nint call<F>(this Box<F> b)
    where F : /* ~func() int */ global::System.Delegate
{ return global::go.golib.GoFuncConversion.As<Func<nint>>(b.f)(); }

internal static iter.Seq<nint> count(nint n) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        foreach (var i in range(n)) {
            if (!yield(i)) {
                return;
            }
        }
    };
}

partial interface Constraint<T> {
    //  Type constraints: ~func() T
    // Derived operators: none
}

public static T Foo<T>()
    where T : /* Constraint[T] */ global::System.Delegate
{
    ref var t = ref heap(builtin.GoZero<T>(), out var Ꮡt);
    t = global::go.golib.GoFuncConversion.As<T>(new Func<T>([GoFunc("Foo[...].func1")] () => Ꮡt.ValueSlot));
    return t;
}

internal delegate @string handler(@string _Δp0, params ꓸꓸꓸnint _ʗp);

internal static partial @string Do(this handler h, @string s) { return "do "u8 + h(s, 1, 2); }

partial interface vari<ΔT> {
    //  Type constraints: ~func(string, ...int) string
    // Derived operators: none
}

partial struct mux<H>
    where H : /* vari */ global::System.Delegate
{
    internal map<@string, H> byName;
    internal slice<H> list;
    internal H last;
    internal any any;
}

internal static @string hello(@string s, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    return fmt.Sprint("hello ", s, n);
}

internal static ж<mux<H>> add<H>(this ж<mux<H>> Ꮡm, @string name, Funcꓸꓸꓸ<@string, nint, @string> h)
    where H : /* vari */ global::System.Delegate
{
    ref var m = ref Ꮡm.DerefOrNull();

    m.byName[name] = global::go.golib.GoFuncConversion.As<H>(h);
    m.list = append(m.list, global::go.golib.GoFuncConversion.As<H>(h), global::go.golib.GoFuncConversion.As<H>(new Funcꓸꓸꓸ<@string, nint, @string>(hello)));
    m.last = global::go.golib.GoFuncConversion.As<H>(h);
    m.any = (m.last).OrTypedNilOf();
    return Ꮡm;
}

internal static partial slice<@string> /*out*/ run<H>(this ref mux<H> m, @string s)
    where H : /* vari */ global::System.Delegate
{
    slice<@string> @out = default;

    foreach (var (_, h) in range(m.list)) {
        @out = append(@out, global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(h)(s), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(h)(s, 3), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(h)(s, slice<nint>([4, 5]).ꓸꓸꓸ));
    }
    return @out;
}

internal partial struct literals_s<H> /*dyn*/ {
    public H ΔH;
    public Funcꓸꓸꓸ<@string, nint, @string> F;
}

internal static slice<Funcꓸꓸꓸ<@string, nint, @string>> literals<H>(H h, Funcꓸꓸꓸ<@string, nint, @string> f)
    where H : /* vari */ global::System.Delegate
{
    var a = array<H>([global::go.golib.GoFuncConversion.As<H>(f), h]);
    var m = new map<nint, H>{[1] = global::go.golib.GoFuncConversion.As<H>(f), [2] = global::go.golib.GoFuncConversion.As<H>(new Funcꓸꓸꓸ<@string, nint, @string>(hello))};
    var c = new channel<H>(1);
    c.ᐸꟷ(global::go.golib.GoFuncConversion.As<H>(f));
    var s = new literals_s<H>(global::go.golib.GoFuncConversion.As<H>(f), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(h));
    var evalᴛ1 = ᐸꟷ(c);
    return [global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(h), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(a[0]), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(m[2]), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(evalᴛ1), global::go.golib.GoFuncConversion.As<Funcꓸꓸꓸ<@string, nint, @string>>(s.ΔH), s.F];
}

internal static partial @string /*r*/ panics<F>(F f)
    where F : /* ~func() */ global::System.Delegate { @string r = default; GoFrame ᒐ = default; try
{
    defer([GoFunc("panics[...].func1")] () => {
        r = fmt.Sprint(recover());
    }, ref ᒐ);
    global::go.golib.GoFuncConversion.As<Action>(f)();
    r = "none";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static partial void deferred<F>(F f)
    where F : /* ~func() */ global::System.Delegate { GoFrame ᒐ = default; try
{
    defer(global::go.golib.GoFuncConversion.As<Action>(f), ref ᒐ);
    defer(() => fmt.Print("in deferred, "), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void spawned<F>(F f)
    where F : /* ~func(*sync.WaitGroup) */ global::System.Delegate
{
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(2);
    goǃ(global::go.golib.GoFuncConversion.As<Action<ж<Δsync.WaitGroup>>>(f), Ꮡwg);
    goǃ(global::go.golib.GoFuncConversion.As<Action<ж<Δsync.WaitGroup>>>(global::go.golib.GoFuncConversion.As<F>(new Action<ж<Δsync.WaitGroup>>([GoFunc("spawned[...].func1")] (ж<Δsync.WaitGroup> w) => {
        time.Sleep(time.Millisecond);
        w.Done();
    }))), Ꮡwg);
    Ꮡwg.Wait();
}

internal static partial @string choose<F>(F f)
    where F : /* func() | func(int) */ global::System.Delegate
{
    switch (((any)(f).OrTypedNilOf()).type()) {
    case {} Δv when Δv._ᶠ<Action>(out var v): {
        v();
        return "func()";
    }
    case {} Δv when Δv._ᶠ<Action<nint>>(out var v): {
        v(1);
        return "func(int)";
    }}
    return "?";
}

internal static partial @string names<F>(F f)
    where F : /* ~func() string */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<Func<@string>>(f)() + " "u8 + global::go.golib.GoFuncConversion.As<Func<@string>>(global::go.golib.GoFuncConversion.As<F>(new Func<@string>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("names[...].func1")] () => {
        var (pc, _, _, _) = runtime.Caller(0);
        @string n = runtime.FuncForPC(pc).Name();
        return n.slice(strings.LastIndex(n, ".") + 1);
    })))();
}

internal static (F, Func<nint>, error) two<F>(F f)
    where F : /* ~func() int */ global::System.Delegate
{ return (global::go.golib.GoFuncConversion.As<F>(new Func<nint>([GoFunc("two[...].func1")] () => 1)), global::go.golib.GoFuncConversion.As<Func<nint>>(f), default); }

internal static F wrap<F>(F f, nint times)
    where F : /* ~func(int) (int, error) */ global::System.Delegate
{
    foreach (var _ᴛ1 in range(times)) {
        var inner = f;
        var innerʗ1 = inner;
        f = global::go.golib.GoFuncConversion.As<F>(new Func<nint, (nint, error)>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("wrap[...].func1")] (nint v) => {
            var (n, err) = global::go.golib.GoFuncConversion.As<Func<nint, (nint, error)>>(innerʗ1)(v);
            if (err != nil) {
                return (0, err);
            }
            return (n * 2, default);
        }));
    }
    return f;
}

internal delegate void done();

internal static @string name(this done d) { return "done"; }

[GoLocalName("Bar", Number = 1)] internal delegate more_Bar more_Bar();

internal static partial void more() {
    fmt.Println(Foo<more_Bar>()() != nil);
    var m = (Ꮡ(new mux<handler>(byName: new map<@string, handler>{}))).add("x", [GoFunc("more.func1")] (@string s, params ꓸꓸꓸnint nʗp) => {
        var n = nʗp.sslice();
        return fmt.Sprint(s, len(n));
    });
    fmt.Println(m.run("a"), m.byName["x"].Do("b"));
    var (_, isHandler) = m.any._ᶠ<handler>(ᐧ);
    fmt.Println(isHandler, m.any._ᶠ<handler>().Do("c"));
    foreach (var (_, f) in range(literals<handler>(new handler(hello), hello))) {
        fmt.Print(f("z", 9), "; ");
    }
    fmt.Println();
    fmt.Println(panics([GoFunc("more.func2")] () => {
        throw panic("p");
    }), panics(new done([GoFunc("more.func3")] () => {
    })), strings.Contains(panics(default(done)!), "nil pointer"));
    deferred(new done([GoFunc("more.func4")] () => {
        fmt.Println("deferred");
    }));
    spawned([GoFunc("more.func5")] (ж<Δsync.WaitGroup> wΔ1) => {
        time.Sleep(time.Millisecond);
        wΔ1.Done();
    });
    fmt.Println(choose([GoFunc("more.func6")] () => {
    }), choose([GoFunc("more.func7")] (nint _Δp0) => {
    }));
    fmt.Println(names([GoFunc("more.func8")] @string () => "f"));
    var (a, b, _) = two([GoFunc("more.func9")] nint () => 2);
    fmt.Println(a(), b());
    var w = wrap([GoFunc("more.func10")] (nint, error) (nint v) => (v, default), 3);
    var (ᴛ1, ᴛ2) = w(5);
    fmt.Println(ᴛ1, ᴛ2);
    F0 np = default;
    fmt.Println(isNil(np), isNil(new F0([GoFunc("more.func11")] () => {
    })));
    fmt.Printf("%T %v\n"u8, boxed(np), boxed(np) == nil);
}

public delegate void F0();

internal static bool isNil<F>(F f)
    where F : /* ~func() */ global::System.Delegate
{ return f == default; }
internal static any boxed<F>(F f)
    where F : /* ~func() */ global::System.Delegate
{ return (f).OrTypedNilOf(); }

partial struct tree {
    internal Func<nint, nint> f;
}

internal static nint m(this ref tree t, nint v) { return v * 2; }

internal static partial (nint, F) mv<F>(ж<tree> Ꮡt)
    where F : /* ~func(int) int */ global::System.Delegate
{
    ref var t = ref Ꮡt.DerefOrNull();

    F f = global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>(Ꮡt.m));
    var g = global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>(Ꮡt.m));
    t.f = global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f);
    return (global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(1) + global::go.golib.GoFuncConversion.As<Func<nint, nint>>(g)(2) + t.f(3), global::go.golib.GoFuncConversion.As<F>(t.f));
}

internal static partial nint rec<F>(nint n, F f)
    where F : /* ~func(int) int */ global::System.Delegate
{
    if (n == 0) {
        return global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(0);
    }
    return rec(n - 1, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("rec[...].func1")] nint (nint v) => global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(v) + 1);
}

internal static Func<F> outer<F>(F f)
    where F : /* ~func(int) int */ global::System.Delegate
{
    return [GoFunc("outer[...].func1")] () => global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("outer[...].func1.1")] (nint v) => global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(v) + 100));
}

partial struct cfg {
    internal nint n;
}
internal delegate void cfgOpt(ж<cfg> _);

internal static cfgOpt withN(nint n) {
    return [GoFunc("withN.func1")] (ж<cfg> c) => {
        c.n += n;
    };
}

internal static partial void edges() {
    var (n, f) = mv<Func<nint, nint>>(Ꮡ(new tree()));
    fmt.Println(n, f(7));
    fmt.Println(rec(3, [GoFunc("edges.func1")] nint (nint v) => v));
    fmt.Println(outer([GoFunc("edges.func2")] nint (nint v) => v)()(1));
    var evalᴛ1 = withN(1);
    var evalᴛ2 = withN(2);
    var evalᴛ3 = lib.Build<cfg, cfgOpt>(evalᴛ1, evalᴛ2);
    var evalᴛ4 = lib.Build<nint, Action<ж<nint>>>([GoFunc("edges.func3")] (ж<nint> p) => {
        p.Value = 5;
    });
    fmt.Println(evalᴛ3.n, evalᴛ4.Value);
}

internal static partial void main() {
    more();
    edges();
    fmt.Println(poll([GoFunc("main.func1")] (bool, error) () => (true, default)), poll(new cond([GoFunc("main.func2")] () => (false, default))));
    var w = conv([GoFunc("main.func3")] nint (nint v) => v * 3);
    fmt.Println(w.Twice(2), conv(w).Twice(1));
    var b = back<Wrapper>(5);
    fmt.Println(b.Twice(1), back<Func<nint, nint>>(6)(1));
    fmt.Printf("%T %T\n"u8, (b).OrTypedNilFunc(), (back<Func<nint, nint>>(1)).OrTypedNilFunc());
    fmt.Println(compose(w, b)(1), compose((Wrapper)(default), b)(1), compose<Wrapper>(w, [GoFunc("main.func4")] (nint v) => -v).Twice(1));
    // for v := range lib.Filter(count(10), (func(v int) bool literal))
    var seqᴛ1 = lib.Filter<nint, iter.Seq<nint>>(count(10), [GoFunc("main.func5")] (nint v) => v % 3 == 0);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (nint v) => {
        rangeᴛ1.Enter();
        fmt.Print(v, " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println(collect<nint, iter.Seq<nint>>(lib.Filter<nint, iter.Seq<nint>>(count(6), [GoFunc("main.func6")] (nint v) => v > 3)));
    fmt.Println(pass(w), pass([GoFunc("main.func7")] nint (nint v) => v));
    fmt.Println(new Box<Func<nint>>([GoFunc("main.func8")] () => 7).call());
}

} // end main_package
