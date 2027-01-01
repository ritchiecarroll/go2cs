namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using time = time_package;
using alias = TypeNamedSystem.alias_package;
using api = TypeNamedSystem.api_package;
using dotted = TypeNamedSystem.dotted_package;
using sys = TypeNamedSystem.sys_package;
using TypeNamedSystem;
using fs = io.fs_package;
using io;

partial class main_package {

partial struct System<T> {
    internal T value;
}

public static partial System<T> Map<T>(this System<T> s, Func<T, T> f) { return new System<T>(f(s.value)); }
public static T Get<T>(this System<T> s) { return s.value.ΔCopy(); }

partial struct Microsoft {
    internal nint year;
}

public static error Close(this Microsoft m) { return fmt.Errorf("closed %d"u8, m.year); }
public static @string Name(this ref Microsoft m) { return fmt.Sprint("microsoft ", m.year); }
public static partial nint Do(this Microsoft m, Func<nint, nint> f) { return f(m.year); }

partial interface getter<T> {
    T Get();
}

partial struct byName /*[]global::go.TypeNamedSystem.sys_package.System*/;

internal static nint Len(this byName b) { return len(b); }
internal static partial bool Less(this byName b, nint i, nint j) { return b[i].Name() < b[j].Name(); }
internal static void Swap(this byName b, nint i, nint j) { (b[i], b[j]) = (b[j], b[i]); }

internal static partial void main() { GoFrame ᒐ = default; try {
    var s = sys.New("unix");
    var (_, err) = sys.FS(s).Open("x");
    fmt.Println(s.Close(), err, sys.Wrap(s).Close(), sys.WrapPointer(s).Name());

    sys.System m = new MicrosoftжSystem(Ꮡ(new Microsoft(2026)));
    var list = new byName(new sys.System[]{sys.New("b"), m, ((sys.Named)(@string)"a")}.slice());
    sort.Sort(list);

    foreach (var (_, each) in range<sys.System>(list)) {
        fmt.Printf("%T %s %v\n"u8, each, each.Name(), each.Close());
    }

    var pool = new sys.Pool<sys.System, sys.SystemΔshapeOf<sys.System>>();
    pool.Add(m);
    pool.Add((sys.Named)(@string)"z");
    var named = Ꮡ(new sys.Pool<sys.Named, sys.SystemΔshapeOf<sys.Named>>());
    named.Add((sys.Named)((@string)"n"));
    fmt.Println(pool.Names(), named.Names());

    var c = api.NewClient(7);
    fmt.Println(c.System().GC(), c.System().GC(), c.System().OrTypedNil(), c.System().Value);
    fmt.Println(c.Watch([GoFunc("main.func1")] (nint nΔ1) => fmt.Errorf("e%d"u8, nΔ1), [GoFunc("main.func2")] (nint nΔ2) => {
        fmt.Println("opt", nΔ2);
    }));
    fmt.Println(c.Watch([GoFunc("main.func3")] (nint _Δp0) => {
        throw panic(errors.New("boom"));
    }));
    fmt.Println(c.Hook("double", [GoFunc("main.func4")] (nint nΔ3) => 2 * nΔ3)());
    fmt.Println((ᐸꟷ(c.Later([GoFunc("main.func5")] () => "later")))());
    new api.System(Name: "each").Each([GoFunc("main.func6")] (@string nΔ4) => {
        fmt.Println(nΔ4);
        return true;
    })();
    
    var cʗ1 = c;
    Funcꓸꓸꓸ<Func<nint, error>, Action<nint>, error> watch = [GoWrapper("(*Client).Watch-fm", "TypeNamedSystem/api")] (Func<nint, error> p1, params variadic<Action<nint>> p2) => cʗ1.Watch(p1, p2);
    
    var gc = ((Func<ж<api.System>, @string>)(global::go.TypeNamedSystem.apiᴛSystem.GC));
    fmt.Println(watch([GoFunc("main.func7")] (nint nΔ5) => default), gc(c.System()));
    var cʗ2 = c;
    defer(ᴛ1 => cʗ2.Watch(ᴛ1), [GoFunc("main.func8")] error (nint nΔ6) => {
        fmt.Println("deferred", nΔ6);
        return default;
    }, ref ᒐ);

    var d = (api.Derived)new api.System(Name: "derived");
    var e = new api.Embeds(System: c.System(), Extra: [GoFunc("main.func9")] () => (3, errors.New("extra")));
    (var n, err) = e.Extra();
    fmt.Println(d.Name, e.System.GC(), e.Name, n, err);
    var op = new api.Op([GoFunc("main.func10")] (api.System sΔ1) => {
        sΔ1.Name += "!"u8;
        return sΔ1;
    });
    fmt.Println(op.Apply(c.System().Value), new api.Grid(new api.System[]{new(Name: "g")}.array(2)), new api.List(new api.System[]{new(Name: "l")}.slice()), new api.Table(new map<@string, api.System>{["k"] = new(Name: "t")}));

    fmt.Println(api.NewRunner("r").Run([GoFunc("main.func11")] (nint nΔ7) => nΔ7 + 1, [GoFunc("main.func12")] () => {
        fmt.Println("ran");
    })());

    ref var g = ref heap<System<@string>>(new System<@string>("v"), out var Ꮡg);

    getter<@string> get = g.Map([GoFunc("main.func13")] (@string sΔ2) => sΔ2 + sΔ2);
    fmt.Println(get.Get(), get, reflect.TypeOf(get), new Microsoft(1).Do([GoFunc("main.func14")] (nint nΔ8) => -nΔ8));

    foreach (var (_, v) in range(slice<any>([c.System().OrTypedNil(), c.System().Value, g, Ꮡg, new Microsoft(3), d, (op).OrTypedNilFunc(), e.System.OrTypedNil(), new api.Grid(new api.System[2].array())]))) {
        var (_, isSystem) = v._<sys.System>(ᐧ);
        var (_, stringer) = v._<fmt.Stringer>(ᐧ);
        var t = reflect.TypeOf(v);
        fmt.Println(t, t.Kind(), t.NumMethod(), isSystem, stringer);
    }

    var selᴛ1 = c.Later([GoFunc("main.func15")] () => "selected");
    var selᴛ2 = time.After((time.Duration)(10000000000L));
    switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out var f): {
        fmt.Println(f());
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        fmt.Println("timeout");
        break;
    }}

    alias.Aliases();
    dotted.Values();
    renamed();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
