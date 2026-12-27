global using Any = object;
global using Named = go.main_package.Namer;

namespace go;

using crypto = crypto_package;
using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial interface Namer {
    @string Name();
}

partial struct user {
    public nint N;
}

internal static @string Name(this user u) { return fmt.Sprint("user", u.N); }

partial struct Δrecord {
    public Any A;
    public Named R;
    public cryptoꓸPublicKey K;
    public any P;
}

internal static reflect.Type typeOf<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }

internal static void @try(@string what, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(" ", what, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(" ", what, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void uses(reflect.Type t, any x) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(x), out var Ꮡv);
    var vʗ1 = v;
    @try("asks", [GoFunc("uses.func1")] () => {
        var empty = reflect.TypeFor<any>();
        return fmt.Sprint(t.Kind(), t.NumMethod(), vʗ1.Type().AssignableTo(t), vʗ1.Type().Implements(t), vʗ1.CanConvert(t), t.Implements(t), t.AssignableTo(empty), empty.AssignableTo(t));
    });
    var vʗ2 = v;
    @try("new", [GoFunc("uses.func2")] () => {
        var (p, q) = (reflect.New(t).Elem(), reflect.New(t).Elem());
        p.Set(vʗ2);
        q.Set(p);
        p.Set(reflect.Zero(t));
        return fmt.Sprint(q, " ", q.Elem().Type(), " ", p.IsNil(), " ", AreEqual(p.Type(), t));
    });
    var vʗ3 = v;
    @try("convert", [GoFunc("uses.func3")] () => {
        var w = vʗ3.Convert(t);
        return fmt.Sprint(w.Kind(), " ", w.Elem().Kind(), " ", w);
    });
    var vʗ4 = v;
    @try("map", [GoFunc("uses.func4")] () => {
        var m = reflect.MakeMap(reflect.MapOf(t, t));
        m.SetMapIndex(vʗ4, vʗ4);
        return fmt.Sprint(m.Len(), " ", m.MapIndex(vʗ4), " ", m.MapKeys()[0]);
    });
    var vʗ5 = v;
    @try("slice", [GoFunc("uses.func5")] () => {
        var s = reflect.Append(reflect.MakeSlice(reflect.SliceOf(t), 1, 2), vʗ5);
        s.Index(0).Set(vʗ5);
        return s;
    });
    var vʗ6 = v;
    @try("array", [GoFunc("uses.func6")] () => {
        var a = reflect.New(reflect.ArrayOf(2, t)).Elem();
        a.Index(1).Set(vʗ6);
        return a.Index(1);
    });
    var vʗ7 = v;
    @try("chan", [GoFunc("uses.func7")] () => {
        var c = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1);
        c.Send(vʗ7);
        var (r, ok) = c.Recv();
        return fmt.Sprint(r, " ", ok);
    });
    var vʗ8 = v;
    @try("func", [GoFunc("uses.func8")] () => {
        var f = reflect.MakeFunc(reflect.FuncOf([t], [t], false), [GoFunc("uses.func8.1")] (slice<reflect.Value> a) => a);
        return f.Call([vʗ8])[0];
    });
    var vʗ9 = v;
    @try("struct", [GoFunc("uses.func9")] () => {
        var s = reflect.New(reflect.StructOf([new(Name: "F", Type: t, Tag: (@string)@"k:""v""")])).Elem();
        s.Field(0).Set(vʗ9);
        return fmt.Sprint(s, " ", s.Type().Field(0).Tag.Get("k"));
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object storedˢ = (@string)"stored"u8;

internal partial struct main_i /*dyn*/ {
    public Any A;
}

internal partial struct main_iᴛ1 /*dyn*/ {
    public any A;
}

internal static void main() {
    var rt = reflect.TypeFor<Δrecord>();
    for (nint i = 0; i < rt.NumField(); i++) {
        fmt.Println(rt.Field(i).Name, rt.Field(i).Type, rt.Field(i).Type.Name());
        uses(rt.Field(i).Type, new user(i));
    }
    fmt.Println("type parameter");
    uses(typeOf<Any, Anyᴅ>(), (nint)7);
    uses(typeOf<Named, Namedᴅ>(), new user(7));

    var named = rt.Field(1).Type;
    fmt.Println(reflect.TypeFor<nint>().AssignableTo(named), reflect.TypeFor<nint>().Implements(named), reflect.ValueOf((nint)5).CanConvert(named), named.Method(0).Name);
    var namedʗ1 = named;
    @try("refused", [GoFunc("main.func1")] () => {
        reflect.New(namedʗ1).Elem().Set(reflect.ValueOf((nint)5));
        return storedˢ;
    });

    var s = reflect.MakeSlice(reflect.SliceOf(rt.Field(0).Type), 2, 2).Interface();
    var (_, own) = s._<slice<Any>>(ᐧ);
    fmt.Println(own);
    var st = reflect.StructOf(slice<reflect.StructField>([new(Name: "A", Type: rt.Field(0).Type)]));
    var plain = reflect.StructOf(slice<reflect.StructField>([new(Name: "A", Type: rt.Field(3).Type)]));
    fmt.Println(st, AreEqual(st, reflect.TypeOf(new main_i())), plain, AreEqual(plain, reflect.TypeOf(new main_iᴛ1())), AreEqual(st, plain));

    ref var r = ref heap(new Δrecord(), out var Ꮡr);
    var dst = reflect.ValueOf(Ꮡr).Elem();
    for (nint i = 0; i < dst.NumField(); i++) {
        var n = reflect.New(rt.Field(i).Type).Elem();
        n.Set(reflect.ValueOf(new user(10 + i)));
        dst.Field(i).Set(n);
    }
    var evalᴛ1 = r.R.Name();
    fmt.Println(r.A, evalᴛ1, r.K, r.P);
}

} // end main_package
