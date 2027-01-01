global using Any = object;
global using Else = object;

namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using lib = SliceOfDefinedInterface.lib_package;
using SliceOfDefinedInterface;
using encoding;

partial class main_package {

partial interface Str {
    @string String();
}
partial struct Named /*[]Any*/;

partial struct Holder {
    public slice<Any> A;
    public map<@string, Any> M;
    public slice<Str> S;
}

internal static any gen<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

internal static bool @is<T>(any v) {
    var (_, ok) = v._<T>(ᐧ, []);
    return ok;
}

internal static partial @string name<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>().String(); }
internal static @string kind(any v) {
    switch (v.type()) {
    case slice<any>: {
        return "[]any";
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(out var _): {
        return "[]Any";
    }
    case map<@string, any>: {
        return "map any";
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>(out var _): {
        return "map Any";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Action<any>>(out var _): {
        return "func any";
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(Action<Anyᴅ>))._ᶠ<Action<Any>>(out var _): {
        return "func Any";
    }
    case ж<slice<any>>: {
        return "*[]any";
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(ж<slice<Anyᴅ>>))._<ж<slice<Any>>>(out var _): {
        return "*[]Any";
    }
    case array<any> ᴛ0 when ᴛ0.Length == 2: {
        return "[2]any";
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var _, 2): {
        return "[2]Any";
    }
    case null: {
        return "nil";
    }}

    return "other";
}

internal static partial void @try(@string n, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(n, "panic:", e);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ref var a = ref heap<slice<Any>>(slice<Any>([(nint)1, (@string)"x"]), out var Ꮡa);
    var m = new map<@string, Any>{["k"] = (nint)1};
    var f = [GoFunc("main.func1")] (Any _Δp0) => {
    };
    ж<slice<Any>> np = default;
    Action<Any> nf = default;
    fmt.Printf("%T %T %T %T %T %T %T\n"u8, global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>)), global::go.golib.DeclaredType.Of<Action<Any>>(f, typeof(Action<Anyᴅ>)), global::go.golib.DeclaredType.Of(Ꮡa, typeof(ж<slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of(np.OrTypedNil(), typeof(ж<slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of<Action<Any>>(nf, typeof(Action<Anyᴅ>)), global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>)));
    fmt.Println(kind(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), kind(global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>))), kind(global::go.golib.DeclaredType.Of<Action<Any>>(f, typeof(Action<Anyᴅ>))), kind(global::go.golib.DeclaredType.Of(Ꮡa, typeof(ж<slice<Anyᴅ>>))), kind(global::go.golib.DeclaredType.Of(np.OrTypedNil(), typeof(ж<slice<Anyᴅ>>))), kind(global::go.golib.DeclaredType.Of<Action<Any>>(nf, typeof(Action<Anyᴅ>))), kind(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>))));
    fmt.Println(kind(slice<any>([(nint)1])), kind(new map<@string, any>{}), kind([GoFunc("main.func2")] (any _Δp0) => {
    }), kind(Ꮡ(slice<any>([]))), kind(new any[]{}.array(2)), kind(default));
    var evalᴛ1 = fmt.Sprint(slice<any>([a[0]]).ꓸꓸꓸ);
    fmt.Println(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>)), evalᴛ1, len(a));
    fmt.Printf("%v %+v %#v\n"u8, global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>)), global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)));
    any x = global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>));
    var (_, ok1) = x.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
    var (_, ok2) = x._<slice<any>>(ᐧ);
    fmt.Println(ok1, ok2);
    var xʗ1 = x;
    @try("assert", [GoFunc("main.func3")] () => {
        _ = xʗ1._<slice<any>>();
    });
    x.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>()[0] = (nint)7;
    fmt.Println(a[0]);
    fmt.Println(AreEqual(((any)global::go.golib.DeclaredType.Of(array<Any>([(nint)1, (nint)2]), typeof(array<Anyᴅ>))), ((any)global::go.golib.DeclaredType.Of(array<Any>([(nint)1, (nint)2]), typeof(array<Anyᴅ>)))), AreEqual(((any)global::go.golib.DeclaredType.Of(np.OrTypedNil(), typeof(ж<slice<Anyᴅ>>))), ((any)global::go.golib.DeclaredType.Of(((ж<slice<Any>>)nil), typeof(ж<slice<Anyᴅ>>)))));
    fmt.Println(reflect.DeepEqual(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(slice<Any>([(nint)7, (@string)"x"]), typeof(slice<Anyᴅ>))), reflect.DeepEqual((any)global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))));
    var set = new map<any, nint>{[global::go.golib.DeclaredType.Of(array<Any>([(nint)1]), typeof(array<Anyᴅ>))] = 1, [global::go.golib.DeclaredType.Of(array<Any>([(nint)2]), typeof(array<Anyᴅ>))] = 2};
    fmt.Println(len(set), set[global::go.golib.DeclaredType.Of(array<Any>([(nint)1]), typeof(array<Anyᴅ>))], set[global::go.golib.DeclaredType.Of(array<Any>([(nint)2]), typeof(array<Anyᴅ>))]);
    var (b, err) = json.Marshal(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)));
    fmt.Println((@string)b, err);
    (b, _) = json.Marshal(global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>)));
    fmt.Println((@string)b);
    ref var back = ref heap<slice<Any>>(out var Ꮡback);
    fmt.Println(json.Unmarshal(slice<byte>(@"[1,{""a"":2}]"u8), global::go.golib.DeclaredType.Of(Ꮡback, typeof(ж<slice<Anyᴅ>>))), global::go.golib.DeclaredType.Of(back, typeof(slice<Anyᴅ>)));
    sort.Slice(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), [GoFunc("main.func4")] (nint i, nint j) => fmt.Sprint(slice<any>([Ꮡa.ValueSlot[0]]).ꓸꓸꓸ) > fmt.Sprint(Ꮡa.ValueSlot[j]));
    fmt.Println(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)));
    var h = new Holder(A: a, M: m);
    var t = reflect.TypeOf(h);
    for (nint i = 0; i < t.NumField(); i++) {
        fmt.Println(t.Field(i).Name, t.Field(i).Type, reflect.ValueOf(h).Field(i).Type(), reflect.ValueOf(h).Field(i).Kind());
    }
    var fv = reflect.ValueOf(h).Field(0).Interface();
    (_, ok1) = fv.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
    (_, ok2) = fv._<slice<any>>(ᐧ);
    fmt.Println(ok1, ok2, fv);
    fmt.Println(reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Index(0).Type(), reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Index(0).Kind(), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Elem().Name());
    var rv = reflect.Append(reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), reflect.ValueOf((nint)5));
    fmt.Println(rv.Type(), rv, reflect.DeepEqual(rv.Interface(), global::go.golib.DeclaredType.Of(append(a, (Any)((nint)5)), typeof(slice<Anyᴅ>))));
    var (r2, ok) = rv.Interface().AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
    fmt.Println(global::go.golib.DeclaredType.Of(r2, typeof(slice<Anyᴅ>)), ok);
    var rs = reflect.MakeSlice(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), 1, 1);
    fmt.Println(AreEqual(rs.Type(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), AreEqual(reflect.SliceOf(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Elem()), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)))), AreEqual(reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Else>([]), typeof(slice<Elseᴅ>))), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)))));
    fmt.Printf("%T %T\n"u8, (Named)a, global::go.golib.DeclaredType.Of(((slice<Any>)((Named)a)), typeof(slice<Anyᴅ>)));
    fmt.Println(name<slice<Any>, slice<Anyᴅ>>(), name<map<@string, Any>, map<@string, Anyᴅ>>(), name<Func<Any, Any>, Func<Anyᴅ, Anyᴅ>>(), name<slice<any>, slice<any>>());
    fmt.Println(@is<slice<Any>>(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), @is<slice<Any>>(global::go.golib.DeclaredType.Of(h.A, typeof(slice<Anyᴅ>))), kind(global::go.golib.DeclaredType.Of(h.A, typeof(slice<Anyᴅ>))), @is<slice<Any>>(gen(a)));
    fmt.Stringer s = default;
    fmt.Printf("%T %T %T\n"u8, slice<Str>([]), slice<fmt.Stringer>([s]), global::go.golib.DeclaredType.Of(slice<slice<Any>>([a]), typeof(slice<slice<Anyᴅ>>)));
    var la = slice<libꓸAny>([(nint)1]);
    fmt.Printf("%T %T\n"u8, global::go.golib.DeclaredType.Of(la, typeof(slice<go.SliceOfDefinedInterface.lib_package.Anyᴅ>)), global::go.golib.DeclaredType.Of(new map<@string, libꓸAny>{}, typeof(map<@string, go.SliceOfDefinedInterface.lib_package.Anyᴅ>)));
    fmt.Println(kind(global::go.golib.DeclaredType.Of(la, typeof(slice<go.SliceOfDefinedInterface.lib_package.Anyᴅ>))), lib.IsArgs(global::go.golib.DeclaredType.Of(la, typeof(slice<go.SliceOfDefinedInterface.lib_package.Anyᴅ>))), lib.IsArgs(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), lib.IsArgs(new lib.Args(new libꓸAny[]{(nint)1}.slice())), reflect.TypeOf(new lib.Args(new libꓸAny[]{}.slice())).Elem());
    arrays();
    more();
}

} // end main_package
