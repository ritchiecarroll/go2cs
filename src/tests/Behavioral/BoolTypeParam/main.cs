namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct flag /*bool*/;

internal static @string String(this flag f) {
    if (f) {
        return "up";
    }
    return "down";
}

partial struct nested /*bool*/;

partial interface boolean<ΔT> {
    //  Type constraints: ~bool
    // Derived operators: none
}

internal static (bool, bool, bool) isTrue<T>(T v)
    where T : /* ~bool */ new()
{ return (AreEqual(v, builtin.BoolToType<T>(true)), !AreEqual(builtin.BoolToType<T>(true), v), AreEqual(v, (builtin.BoolToType<T>(1 > 2)))); }

internal static @string label<T>(T v)
    where T : /* boolean */ new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, builtin.BoolToType<T>(true)): {
        return "on";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.BoolToType<T>(false)): {
        return "off";
    }}

    return "neither";
}

internal static slice<T> logic<T>(T a, T b, @string s)
    where T : /* ~bool */ new()
{
    var c = builtin.BoolToType<T>(!builtin.TypeToBool(a) && builtin.TypeToBool(b) || s == "x"u8);
    var d = builtin.BoolToType<T>(!(builtin.TypeToBool(a) || builtin.TypeToBool(b)));
    T e = builtin.BoolToType<T>(s != "x"u8);
    const bool yes = true;
    if (!builtin.TypeToBool(a)) {
        c = builtin.BoolToType<T>(yes);
    }
    if (builtin.TypeToBool(a) && (builtin.TypeToBool(b)) || len(s) > 9) {
        e = builtin.BoolToType<T>(false);
    }
    a = builtin.BoolToType<T>(!!builtin.TypeToBool(a));
    return [a, b, c, d, e, builtin.BoolToType<T>(AreEqual(a, b)), builtin.BoolToType<T>(true), builtin.BoolToType<T>(!(AreEqual(a, b)))];
}

internal static nint /*n*/ loop<T>(T v)
    where T : /* ~bool */ new()
{
    nint n = default;

    for (; !builtin.TypeToBool(v); n++) {
        v = builtin.BoolToType<T>(n > 2);
    }
    while (builtin.TypeToBool(v)) {
        v = builtin.BoolToType<T>(false);
        n += 10;
    }
    return n;
}

internal static (T, T, T, U, bool, flag, nested) convert<T, U>(T v, bool b, flag f)
    where T : /* ~bool */ new()
    where U : /* ~bool */ new()
{
    return (builtin.BoolToType<T>(b), builtin.BoolToType<T>(f), builtin.BoolToType<T>(!b && len("x") == 1), builtin.BoolToType<U>(builtin.TypeToBool(v)), builtin.TypeToBool(v), (flag)builtin.TypeToBool(v), (nested)builtin.TypeToBool(builtin.BoolToType<T>(!builtin.TypeToBool(v))));
}

partial struct option<T>
    where T : /* ~bool */ new()
{
    internal @string name;
    internal T v;
    internal error err;
}

internal static T toggle<T>(this ref option<T> o)
    where T : /* ~bool */ new()
{
    o.v = builtin.BoolToType<T>(!builtin.TypeToBool(o.v));
    return o.v;
}

internal static partial T when<T>(this option<T> o, Func<T> yes, Func<T> no)
    where T : /* ~bool */ new()
{
    if (builtin.TypeToBool(o.v)) {
        return yes();
    }
    return builtin.BoolToType<T>(builtin.TypeToBool(no()) && true);
}

internal static nint /*n*/ count<T>(params variadic<T> vsʗp)
    where T : /* ~bool */ new()
{
    nint n = default;
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        if (builtin.TypeToBool(v)) {
            n++;
        }
    }
    return n;
}

internal static (T v, error err) parse<T>(@string s)
    where T : /* ~bool */ new()
{
    T v = builtin.GoZero<T>();
    error err = default;

    switch (ᐧ) {
    case {} when s == "yes"u8 && builtin.TypeToBool(builtin.BoolToType<T>(!builtin.TypeToBool(v))): {
        return (builtin.BoolToType<T>(true), default);
    }
    case {} when s == "no"u8: {
        return (v, err);
    }}

    return (builtin.BoolToType<T>(false), errors.New("parse "u8 + s));
}

internal static (@string, bool) own<T>(T v)
    where T : /* ~bool */ new()
{
    var (_, ok) = ((any)v)._<T>(ᐧ);
    return (fmt.Sprintf("%T"u8, (any)v), ok);
}

internal static @string kind<T>(T v)
    where T : /* ~bool */ new()
{
    switch (((any)v).type()) {
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _): {
        return "Stringer";
    }
    case bool: {
        return "bool";
    }
    case {} ᴛ0 when ᴛ0._<T>(out var _): {
        return "T";
    }}

    return "neither";
}

internal static void main() {
    var (ᴛ1, ᴛ2) = own(true);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = own((flag)true);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(kind(true), kind((flag)true), kind((nested)true));
    var (ᴛ5, ᴛ6, ᴛ7) = isTrue(true);
    fmt.Println(ᴛ5, ᴛ6, ᴛ7);
    var (ᴛ8, ᴛ9, ᴛ10) = isTrue((flag)true);
    fmt.Println(ᴛ8, ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12, ᴛ13) = isTrue((nested)false);
    fmt.Println(ᴛ11, ᴛ12, ᴛ13);
    fmt.Println(label(true), label((flag)true), label((flag)false), label((nested)true));
    foreach (var i in range(4)) {
        fmt.Println(logic((flag)((i & 1) == 0), (flag)((i & 2) == 0), "x"), logic((i & 1) == 0, (i & 2) == 0, "longer text"));
    }
    fmt.Println(loop(false), loop((flag)true));
    var (ᴛ14, ᴛ15, ᴛ16, ᴛ17, ᴛ18, ᴛ19, ᴛ20) = convert<flag, nested>(true, false, true);
    fmt.Println(ᴛ14, ᴛ15, ᴛ16, ᴛ17, ᴛ18, ᴛ19, ᴛ20);
    var (ᴛ21, ᴛ22, ᴛ23, ᴛ24, ᴛ25, ᴛ26, ᴛ27) = convert<bool, flag>(false, true, false);
    fmt.Println(ᴛ21, ᴛ22, ᴛ23, ᴛ24, ᴛ25, ᴛ26, ᴛ27);
    var o = new option<flag>(name: "o");
    fmt.Println(o.toggle(), o.v, o);
    fmt.Println(o.when([GoFunc("main.func1")] () => false, [GoFunc("main.func2")] () => true), o.toggle(),
        o.when([GoFunc("main.func3")] () => false, [GoFunc("main.func4")] () => true));
    fmt.Println(count<flag>(true, false, true), count<nested>());
    foreach (var (_, s) in range(slice<@string>(["yes", "no", "what"]))) {
        var (v, err) = parse<flag>(s);
        fmt.Printf("%v %T %v\n"u8, v, v, err);
    }
    var m = new map<any, nint>{[((flag)true)] = 1, [true] = 2};
    var (k, _) = parse<flag>("yes");
    fmt.Println(m[k], m[(bool)k]);
}

} // end main_package
