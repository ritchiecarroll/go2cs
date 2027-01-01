namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using utf8 = unicode.utf8_package;
using hooks = DefinedFuncTypeIdentity.hooks_package;
using DefinedFuncTypeIdentity;
using System.Runtime.CompilerServices;
using unicode;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

public delegate nint Width(@string _);

public delegate @string Sprinter(@string format, params ꓸꓸꓸany argsʗp);

public delegate error Failer(@string format, params ꓸꓸꓸany argsʗp);

partial struct options {
    public Width Width;
    public Sprinter Format;
    public Failer Fail;
}

internal static Width measure = new Width(utf8.RuneCountInStringᶠ);

internal static Sprinter _ᴛ1ʗ = new Sprinter(fmt.Sprintfᶠ);

internal static options preset = new options(Width: new Width(utf8.RuneCountInStringᶠ), Format: new Sprinter(fmt.Sprintfᶠ));

internal static void defaults(this ref options o) {
    if (o.Width == nil) {
        o.Width = new Width(utf8.RuneCountInStringᶠ);
    }
    if (o.Format == nil) {
        o.Format = new Sprinter(fmt.Sprintfᶠ);
    }
    if (o.Fail == nil) {
        o.Fail = new Failer(fmt.Errorfᶠ);
    }
}

internal static Width widthOf() { return new Width(utf8.RuneCountInStringᶠ); }

internal static (Width, error) widthAnd() { return (new Width(utf8.RuneCountInStringᶠ), default); }

internal static (Width w, nint n) namedWidth() {
    Width w = default;
    nint n = default;

    w = new Width(utf8.RuneCountInStringᶠ);
    n = 1;
    return (w, n);
}

internal static partial nint apply(Width w) { return w("héé"); }

internal static nint bytesOf(@string s) { return len(s); }

internal static partial void each(Func<Func<@string, nint>, bool> yield) { yield(bytesOf); }

partial struct counted /*num:nint*/;

internal static nint plus(this counted c, @string s) { return (nint)c + len(s); }

internal delegate nint methodWidth(counted _Δp0, @string _Δp1);

internal static partial void storeValues() {
    options o = default;
    o.defaults();
    var wrapped = o.Fail("wrapped: %w", Δio.EOF);
    fmt.Println("options", o.Width("é"), o.Format("%03d", (nint)7), wrapped, errors.Is(wrapped, Δio.EOF));
    fmt.Println("package", measure("héé"), preset.Width("é"), preset.Format("%x", (nint)255));

    var (r, err) = widthAnd();
    var (n, one) = namedWidth();
    fmt.Println("results", widthOf()("é"), r("éé"), err, n("ééé"), one);

    var plain = bytesOf;
    Func<@string, nint> unnamed = bytesOf;
    Func<@string, nint> none = default;
    ref var l = ref heap<Width>(out var Ꮡl);

    l = new Width(utf8.RuneCountInStringᶠ);
    var p = Ꮡl;
    p.ValueSlot = new Width(utf8.RuneCountInStringᶠ);
    fmt.Println("variable", l("é"), p.ValueSlot("éé"));

    var list = slice<Width>([new Width(utf8.RuneCountInStringᶠ), default, (plain is {} fnᴛ1 ? new Width(fnᴛ1) : null)]);
    list[1] = new Width(utf8.RuneCountInStringᶠ);
    list = append(list, new Width(utf8.RuneCountInStringᶠ), (unnamed is {} fnᴛ2 ? new Width(fnᴛ2) : null));
    var arr = new array<Width>(3){[1] = new Width(utf8.RuneCountInStringᶠ), [2] = (unnamed is {} fnᴛ3 ? new Width(fnᴛ3) : null)};
    arr[0] = new Width((utf8.RuneCountInStringᶠ));
    var table = new map<@string, Width>{["r"] = new Width(utf8.RuneCountInStringᶠ), ["b"] = (unnamed is {} fnᴛ4 ? new Width(fnᴛ4) : null)};
    table["s"] = new Width(utf8.RuneCountInStringᶠ);
    fmt.Println("elements", list[0]("é"), list[1]("é"), list[2]("é"), list[3]("é"), list[4]("é"), arr[0]("é"), arr[1]("é"), arr[2]("é"), table["r"]("é"), table["b"]("é"), table["s"]("é"));

    var nested = new map<@string, map<nint, Width>>{["x"] = new map<nint, Width>{}};
    nested["x"].Set(0, new Width(utf8.RuneCountInStringᶠ));
    nested["x"].Set(1, (plain is {} fnᴛ5 ? new Width(fnᴛ5) : null));
    nested["x"].Set(2, (unnamed is {} fnᴛ6 ? new Width(fnᴛ6) : null));
    nested["x"].Set(3, [GoWrapper("counted.plus-fm")] (@string p1) => ((counted)10).plus(p1));
    nested["x"].Set(4, bytesOf);
    nested["x"].Set(5, (none is {} fnᴛ7 ? new Width(fnᴛ7) : null));
    nested["x"].Set(6, [GoFunc("storeValues.func1")] (@string s) => -len(s));
    var methods = new map<nint, map<nint, methodWidth>>{[0] = new map<nint, methodWidth>{}};
    methods[0].Set(0, new methodWidth(((Func<counted, @string, nint>)(main_package.plus))));
    var back = new map<nint, map<nint, Func<@string, nint>>>{[0] = new map<nint, Func<@string, nint>>{}};
    back[0].Set(0, (l is {} fnᴛ8 ? new Func<@string, nint>(fnᴛ8) : null));
    fmt.Println("nested", nested["x"][0]("é"), nested["x"][1]("é"), nested["x"][2]("é"), nested["x"][3]("é"), nested["x"][4]("é"), nested["x"][5] == nil, nested["x"][6]("é"), methods[0][0](20, "é"), back[0][0]("é"));

    var ch = new channel<Width>(2);
    ch.ᐸꟷ(new Width(utf8.RuneCountInStringᶠ));
    var chᴛ1 = ch.ᐸꟷ(new Width(utf8.RuneCountInStringᶠ), ꓸꓸꓸ);
    switch (builtin.trySelect(chᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    fmt.Println("channel", (ᐸꟷ(ch))("é"), (ᐸꟷ(ch))("éé"));

    ref var x = ref heap<Width>(out var Ꮡx);
    Sprinter f = default;
    (x, f) = (new Width(utf8.RuneCountInStringᶠ), new Sprinter(fmt.Sprintfᶠ));
    fmt.Println("tuple", x("é"), f("%q", (@string)"q"));

    x = (unnamed is {} fnᴛ9 ? new Width(fnᴛ9) : null);
    nint two = 2;
    fmt.Println("declared again", x("é"), two);
    Ꮡx.ValueSlot = new Width(utf8.RuneCountInStringᶠ);
    nint three = 3;
    fmt.Println("declared again", x("é"), three);

    foreach (var (_, vᴛ1) in range(slice<Func<@string, nint>>([bytesOf, default, utf8.RuneCountInStringᶠ]))) {
        x = (vᴛ1 is {} fnᴛ10 ? new Width(fnᴛ10) : null);

        fmt.Print("range ", x == nil, " ");
    }
    foreach (var (_, vᴛ2) in new map<@string, Func<@string, nint>>{["b"] = bytesOf}) {
        x = (vᴛ2 is {} fnᴛ11 ? new Width(fnᴛ11) : null);

        fmt.Print("map ", x("é"), " ");
    }
    // for x = range each
    var rangeᴛ1 = new golib.RangeFuncState();
    each([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues-range1")] (Func<@string, nint> pᴛ1) => {
        Ꮡx.ValueSlot = (pᴛ1 is {} fnᴛ12 ? new Width(fnᴛ12) : null);
        rangeᴛ1.Enter();
        fmt.Print("func ", Ꮡx.ValueSlot("é"), " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    var fs = new channel<Func<@string, nint>>(1);
    fs.ᐸꟷ(bytesOf);
    close(fs);
    foreach (var iᴛ1 in fs) {
        x = (iᴛ1 is {} fnᴛ13 ? new Width(fnᴛ13) : null);
        fmt.Print("channel ", x("é"));
    }
    fmt.Println();

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func2")] (Width w) => {
        fmt.Println("literal", w("é"));
    })(new Width(utf8.RuneCountInStringᶠ));
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func3")] (Width w, @string tag) => {
        fmt.Println(tag, w("é"));
    })((unnamed is {} fnᴛ14 ? new Width(fnᴛ14) : null), "literal two");
    func([GoFunc("storeValues.func4")] (Width w) => {
        fmt.Println("literal nil", w == nil);
    })((none is {} fnᴛ15 ? new Width(fnᴛ15) : null));
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func5")] (methodWidth m) => {
        fmt.Println("literal method", m(1, "ab"));
    })(new methodWidth(((Func<counted, @string, nint>)(main_package.plus))));
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func6")] (Func<@string, nint> g) => {
        fmt.Println("literal back", g("é"));
    })((l is {} fnᴛ16 ? new Func<@string, nint>(fnᴛ16) : null));
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func7")] () => { GoFrame ᒐ = default; try {
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storeValues.func7.1")] (Width w) => {
            fmt.Println("deferred", w("é"));
        }, new Width(utf8.RuneCountInStringᶠ), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("argument", apply(new Width(utf8.RuneCountInStringᶠ)), apply((unnamed is {} fnᴛ17 ? new Width(fnᴛ17) : null)), apply(new Width(bytesOf)));

    var h = new hooks.Text(utf8.RuneCountInStringᶠ);
    h = new hooks.Text(utf8.RuneCountInStringᶠ);
    fmt.Println("foreign", h("éé"));
}

} // end main_package
