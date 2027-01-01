namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using strconv = strconv_package;
using strings = strings_package;
using fnlib = GenericDelegateAdapter.fnlib_package;
using GenericDelegateAdapter;

partial class main_package {

partial struct Field {
    public @string Key, Val;
}

internal delegate Field anyFieldC<T>(@string _Δp0, T _Δp1);

internal static partial Field Any⁔<T>(/*this*/ anyFieldC<T> f, @string key, any val) {
    var (v, _) = val._<T>(ᐧ, []);
    return f(key, v);
}

partial interface AnyField {
    Field Any(@string _Δp0, any _Δp1);
}

public static Field Bool(@string key, bool v) { return new Field(key, fmt.Sprint(v)); }
public static Field Int(@string key, nint v) { return new Field(key, fmt.Sprint(v)); }
public static Field Strings(@string key, slice<@string> v) { return new Field(key, strings.Join(v, ",")); }
public static partial Field Object(@string key, fnlib.Marshaler v) {
    if (v == nil) {
        return new Field(key, "<nil>");
    }
    return new Field(key, v.MarshalLog());
}

partial struct obj {
    internal @string name;
}

internal static @string MarshalLog(this obj o) { return "obj:"u8 + o.name; }

internal partial interface Any_c /*dyn*/ {
    Field Any(@string _Δp0, any _Δp1);
}

public static partial Field Any(@string key, any value) {
    Any_c c = default;
    switch (value.type()) {
    case {} ᴛ0 when ᴛ0._<fnlib.Marshaler>(out var _): {
        c = new anyFieldCᴠAny_c<fnlib.Marshaler>(new anyFieldC<fnlib.Marshaler>(Object));
        break;
    }
    case bool: {
        c = new anyFieldCᴠAny_c<bool>(new anyFieldC<bool>(Bool));
        break;
    }
    case nint: {
        c = new anyFieldCᴠAny_c<nint>(new anyFieldC<nint>(Int));
        break;
    }
    case slice<@string>: {
        c = new anyFieldCᴠAny_c<slice<@string>>(new anyFieldC<slice<@string>>(Strings));
        break;
    }
    default: {
        return new Field(key, "unsupported");
    }}

    return c.Any(key, value);
}

internal delegate Field ordFieldC<T>(@string _Δp0, T _Δp1)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
;

internal static partial Field Any⁔<T>(/*this*/ ordFieldC<T> f, @string key, any val)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var (v, _) = val._<T>(ᐧ);
    return f(key, v);
}

public static Field Max(@string key, nint v) { return new Field(key, fmt.Sprint(max(v, 10))); }

partial interface stringer {
    @string String();
}

internal delegate Field stringerFieldC<T>(@string _Δp0, T _Δp1)
    where T : stringer
;

internal static partial Field Any⁔<T>(/*this*/ stringerFieldC<T> f, @string key, any val)
    where T : stringer
{
    var (v, ok) = val._<T>(ᐧ);
    if (!ok) {
        return new Field(key, "not a stringer");
    }
    return f(key, v);
}

public partial struct level /*num:nint*/;

public static @string String(this level l) { return array<@string>(["debug", "info", "warn"])[l]; }

public static Field Level(@string key, level v) { return new Field(key, v.String()); }

internal static AnyField wrap<T>(Func<@string, T, Field> f) {
    return new anyFieldCᴠAnyField<T>((f is {} fnᴛ1 ? new anyFieldC<T>(fnᴛ1) : null));
}

partial interface handler {
    @string Handle(any _);
}

internal delegate T counter<T>();

internal static partial T Next<T>(this counter<T> c) { return c(); }

internal partial interface main_next /*dyn*/ {
    nint Next();
}

internal partial interface main_get /*dyn*/ {
    @string Get();
}

internal static partial void main() {
    foreach (var (_, v) in range(slice<any>([true, (nint)42, new obj("a"), slice<@string>(["x", "y"]), 1.5D]))) {
        var f = Any("k", v);
        fmt.Println(f.Key, f.Val);
    }

    AnyField named = new anyFieldCᴠAnyField<bool>(new anyFieldC<bool>(Bool));
    fmt.Println(named.Any("named", false));
    named = new anyFieldCᴠAnyField<nint>(new anyFieldC<nint>(Int));
    fmt.Println(named.Any("named", (nint)7));

    AnyField ord = new ordFieldCᴠAnyField<nint>(new ordFieldC<nint>(Max));
    fmt.Println(ord.Any("ord", (nint)3));

    AnyField st = new stringerFieldCᴠAnyField<level>(new stringerFieldC<level>(Level));
    fmt.Println(st.Any("level", (level)2), st.Any("level", (nint)5));

    var w = wrap<bool>(Bool);
    fmt.Println(w.Any("wrap", true));
    w = wrap<nint>(Int);
    fmt.Println(w.Any("wrap", (nint)9));

    var (_, isBool) = named._ᶠ<anyFieldC<nint>>(ᐧ);
    var (_, isInt) = named._ᶠ<anyFieldC<bool>>(ᐧ);
    fmt.Println(isBool, isInt);

    handler h = new fnlib_Handlerᴠhandler<nint>(new fnlib.Handler<nint>([GoFunc("main.func1")] (nint nΔ1) => fmt.Sprint("int ", nΔ1 * 2)));
    fmt.Println(h.Handle((nint)21), h.Handle("x"));
    h = new fnlib_Handlerᴠhandler<@string>(new fnlib.Handler<@string>(strings.ToUpper));
    fmt.Println(h.Handle("shout"));

    nint n = 0;
    main_next next = new counterᴠmain_next(new counter<nint>([GoFunc("main.func2")] () => {
        n++;
        return n;
    }));
    next.Next();
    fmt.Println(next.Next());

    main_get get = new fnlib_Getterᴠmain_get(new fnlib.Getter<@string>([GoFunc("main.func3")] () => "got"));
    fmt.Println(get.Get());

    atRunTime();
}

internal static any boxed<T>(Func<T, @string> f) { return ((f is {} fnᴛ1 ? new fnlib.Handler<T>(fnᴛ1) : null)).OrTypedNilFunc(); }

internal partial interface atRunTime_type /*dyn*/ {
    nint Get();
}

internal partial interface atRunTime_typeᴛ1 /*dyn*/ {
    @string Next();
}

internal static partial void atRunTime() {
    foreach (var (_, v) in range(new any[]{
        new fnlib.Handler<float64>([GoFunc("atRunTime.func1")] (float64 f) => fmt.Sprint("float ", f)),
        boxed([GoFunc("atRunTime.func2")] (byte b) => fmt.Sprint("byte ", b)),
        Ꮡ(slice<fnlib.Handler<bool>>([strconv.FormatBool]), 0),
        new fnlib.Getter<nint>([GoFunc("atRunTime.func3")] () => 7),
        new ordFieldC<nint>(Int),
        new counter<@string>([GoFunc("atRunTime.func4")] () => "next")
    }.slice())) {
        var (h, okΔ1) = v._<handler>(ᐧ); if (okΔ1) {
            fmt.Println("handler", h.Handle(1.5D), h.Handle((byte)3), h.Handle(true));
        }
        var (g, okΔ2) = v._<atRunTime_type>(ᐧ); if (okΔ2) {
            fmt.Println("getter", g.Get());
        }
        var (a, okΔ3) = v._<AnyField>(ᐧ); if (okΔ3) {
            fmt.Println("field", a.Any("k", (nint)5));
        }
        var (n, okΔ4) = v._<atRunTime_typeᴛ1>(ᐧ); if (okΔ4) {
            fmt.Println("counter", n.Next());
        }
        var (_, ok) = v._<fmt.Stringer>(ᐧ);
        fmt.Printf("%T %v\n"u8, v, ok);
    }
}

} // end main_package
