global using Any = object;
global using Any2 = object;
global using Any3 = object;
global using Rd2 = go.main_package.Rd;
global using Rd3 = go.main_package.Rd;
global using Err = go.error;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = ReflectDefinedInterfaceType.lib_package;
using ReflectDefinedInterfaceType;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Rd {
    @string Read();
}

partial struct @file {
    internal @string s;
}

internal static @string Read(this @file f) { return "file "u8 + f.s; }

partial struct ptrFile {
    internal nint n;
}

internal static @string Read(this ref ptrFile p) {
    p.n++;
    return fmt.Sprint("ptr ", p.n);
}

partial struct rec {
    public Any A;
    public Any2 B;
    public Any3 C;
    public Rd2 R;
    public Rd3 R3;
    public Err E;
    public libꓸAny L;
    public libꓸRd2 LR;
    public map<@string, Any> M;
    public slice<Any> S;
    public ж<Any> P;
    public array<Any> Arr = new(2);
    public Func<Any, Rd2> F;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void fields() {
    var t = reflect.TypeFor<rec>();
    foreach (var i in range(8)) {
        var ft = t.Field(i).Type;
        fmt.Println(ft, ft.Name(), ft.Kind(), ft.NumMethod(), AreEqual(ft, t.Field(i).Type));
        foreach (var (_, v) in range(slice<any>([(nint)7, (@string)"s", new @file("f"), Ꮡ(new ptrFile()), errors.New("e"), slice<nint>([1])]))) {
            var vt = reflect.TypeOf(v);
            fmt.Print(" ", vt, " ", vt.AssignableTo(ft), vt.Implements(ft), vt.ConvertibleTo(ft));
            var ftʗ1 = ft;
            var vʗ1 = v;
            @try(" set", [GoFunc("fields.func1")] () => {
                var p = reflect.New(ftʗ1);
                p.Elem().Set(reflect.ValueOf(vʗ1));
                var e = p.Elem();
                fmt.Print(" ", e.Kind(), " ", AreEqual(e.Type(), ftʗ1), " ", e.IsNil(), " ", e.Elem().Type(), " ", e.NumMethod());
                e.SetZero();
                fmt.Print(" ", e.IsNil());
            });
            var ftʗ2 = ft;
            var vʗ2 = v;
            @try(" convert", [GoFunc("fields.func2")] () => {
                var c = reflect.ValueOf(vʗ2).Convert(ftʗ2);
                fmt.Print(" ", AreEqual(c.Type(), ftʗ2), " ", c.Elem().Type());
            });
            fmt.Println();
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object throughˢ = (@string)"through"u8;

internal static partial void composites() {
    var t = reflect.TypeFor<rec>();
    var (at, rt) = (t.Field(0).Type, t.Field(3).Type);
    var atʗ1 = at;
    @try("map", [GoFunc("composites.func1")] () => {
        var m = reflect.MakeMap(reflect.MapOf(reflect.TypeFor<@string>(), atʗ1));
        m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf((nint)5));
        fmt.Println(m.Len(), m.MapIndex(reflect.ValueOf("k")), m.Interface().AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>()["k"]);
    });
    var atʗ2 = at;
    @try("mapkey", [GoFunc("composites.func2")] () => {
        var m = reflect.MakeMap(reflect.MapOf(atʗ2, reflect.TypeFor<nint>()));
        m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf((nint)5));
        m.SetMapIndex(reflect.ValueOf((nint)2), reflect.ValueOf((nint)6));
        fmt.Println(m.Len(), m.Interface().AsGoType(typeof(map<Anyᴅ, nint>))._<map<Any, nint>>()[(nint)2]);
    });
    var atʗ3 = at;
    var rtʗ1 = rt;
    @try("slice", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("composites.func3")] () => {
        var s = reflect.MakeSlice(reflect.SliceOf(atʗ3), 1, 4);
        s.Index(0).Set(reflect.ValueOf("x"));
        s = reflect.Append(s, reflect.ValueOf((nint)3));
        var evalᴛ1 = s.Len();
        var evalᴛ2 = s.Interface();
        var evalᴛ3 = evalᴛ2.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>();
        var evalᴛ4 = s.Index(0);
        var evalᴛ5 = evalᴛ4.Kind();
        fmt.Println(evalᴛ1, s, evalᴛ3[1], evalᴛ5);
        var rs = reflect.MakeSlice(reflect.SliceOf(rtʗ1), 0, 1);
        rs = reflect.Append(rs, reflect.ValueOf(new @file("in slice")));
        fmt.Println(rs.Interface().AsGoType(typeof(slice<Rd2ᴅ>))._<slice<Rd2>>()[0].Read());
    });
    var atʗ4 = at;
    @try("array", [GoFunc("composites.func4")] () => {
        var a = reflect.New(reflect.ArrayOf(2, atʗ4)).Elem();
        a.Index(1).Set(reflect.ValueOf(1.5D));
        fmt.Println(a.Len(), a, a.Interface().AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(2)[1]);
    });
    var atʗ5 = at;
    @try("chan", [GoFunc("composites.func5")] () => {
        var c = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, atʗ5), 1);
        c.Send(reflect.ValueOf((nint)9));
        var (v, ok) = c.Recv();
        fmt.Println(v, ok);
    });
    var atʗ6 = at;
    var rtʗ2 = rt;
    @try("func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("composites.func6")] () => {
        var ft = reflect.FuncOf([atʗ6], [rtʗ2], false);
        var rtʗ3 = rtʗ2;
        var f = reflect.MakeFunc(ft, [GoFunc("composites.func6.1")] (slice<reflect.Value> @in) => slice<reflect.Value>([reflect.ValueOf(new @file(fmt.Sprint(@in[0]))).Convert(rtʗ3)]));
        fmt.Println(f.Call(slice<reflect.Value>([reflect.ValueOf((nint)8)]))[0].Interface()._<Rd>().Read());
        fmt.Println(f.Interface().AsGoType(typeof(Func<Anyᴅ, Rd2ᴅ>))._ᶠ<Func<Any, Rd2>>()((nint)1).Read());
    });
    var rtʗ4 = rt;
    var tʗ1 = t;
    @try("funcfield", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("composites.func7")] () => {
        var rtʗ5 = rtʗ4;
        var f = reflect.MakeFunc(tʗ1.Field(12).Type, [GoFunc("composites.func7.1")] (slice<reflect.Value> @in) => slice<reflect.Value>([reflect.ValueOf(new @file("made")).Convert(rtʗ5)]));
        ref var r = ref heap<rec>(new rec(), out var Ꮡr);
        reflect.ValueOf(Ꮡr).Elem().Field(12).Set(f);
        fmt.Println(Ꮡr.Value.F(default).Read());
    });
    var atʗ7 = at;
    @try("ptr", [GoFunc("composites.func8")] () => {
        var p = reflect.New(atʗ7);
        p.Elem().Set(reflect.ValueOf((nint)4));
        var q = p.Interface().AsGoType(typeof(ж<Anyᴅ>))._<ж<Any>>();
        fmt.Println(q.ValueSlot);
        q.ValueSlot = throughˢ;
        fmt.Println(p.Elem());
    });
}

internal static reflect.Type typeOf<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }

internal static partial void set<T, Tᴺ>(any v) {
    @try("set", [GoFunc("set[...].func1")] () => {
        var p = reflect.New(reflect.TypeFor<Tᴺ>());
        p.Elem().Set(reflect.ValueOf(v));
        fmt.Println((p.Interface().IfGoType(typeof(ж<Tᴺ>))._<ж<T>>([]).ValueSlot.ΔCopy()).OrTypedNilOf());
    });
}

internal static @string kind<T, Tᴺ>(any v) {
    _ = reflect.TypeFor<Tᴺ>();
    var (_, ok) = v.IfGoType(typeof(map<@string, Tᴺ>))._<map<@string, T>>(ᐧ, []); if (ok) {
        return "map";
    }
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1.IfGoType(typeof(ж<Tᴺ>))._<ж<T>>(out var vΔ1, []): {
        return fmt.Sprint("pointer ", (vΔ1.ValueSlot.ΔCopy()).OrTypedNilOf());
    }
    case {} ΔvΔ1 when ΔvΔ1.IfGoType(typeof(slice<Tᴺ>))._<slice<T>>(out var vΔ1, []): {
        return fmt.Sprint("slice ", len(vΔ1));
    }
    case {} ΔvΔ1 when ΔvΔ1.IfGoType(typeof(Func<Tᴺ, Tᴺ>))._ᶠ<Func<T, T>>(out var vΔ1, ""): {
        return fmt.Sprint("func ", vΔ1 == nil);
    }}
    return "other";
}

internal static partial void kinds() {
    var at = reflect.TypeFor<rec>().Field(0).Type;
    fmt.Println(kind<Any, Anyᴅ>(reflect.New(at).Interface()), kind<Any, Anyᴅ>(reflect.MakeSlice(reflect.SliceOf(at), 2, 2).Interface()),
        kind<Any, Anyᴅ>(reflect.MakeMap(reflect.MapOf(reflect.TypeFor<@string>(), at)).Interface()),
        kind<Any, Anyᴅ>(reflect.Zero(reflect.FuncOf([at], [at], false)).Interface()),
        kind<nint, nint>(reflect.New(at).Interface()), kind<nint, nint>(@new<nint>()), kind<Rd2, Rd2ᴅ>(global::go.golib.DeclaredType.Of(slice<Rd2>([default]), typeof(slice<Rd2ᴅ>))));
}

internal static partial void fill() {
    ref var r = ref heap<rec>(new rec(), out var Ꮡr);
    var rv = reflect.ValueOf(Ꮡr).Elem();
    foreach (var i in range(3)) {
        var nΔ1 = reflect.New(rv.Field(i).Type()).Elem();
        nΔ1.Set(reflect.ValueOf(i));
        rv.Field(i).Set(nΔ1);
    }
    var n = reflect.New(rv.Field(3).Type()).Elem();
    n.Set(reflect.ValueOf(Ꮡ(new ptrFile())));
    rv.Field(3).Set(n);
    var evalᴛ1 = r.R.Read();
    var evalᴛ2 = r.R.Read();
    fmt.Println(r.A, r.B, r.C, evalᴛ1, evalᴛ2);
    fmt.Println(reflect.Zero(rv.Field(0).Type()).IsNil(), reflect.Zero(rv.Field(3).Type()).IsNil());
    var (m, ok) = rv.Field(3).Type().MethodByName("Read");
    fmt.Println(m.Name, m.Type, ok, rv.Field(4).Type().Method(0).Name);
    var evalᴛ3 = n.Method(0);
    var evalᴛ4 = evalᴛ3.Call(default);
    var evalᴛ5 = n.MethodByName("Read");
    var evalᴛ6 = evalᴛ5.Call(default);
    fmt.Println(evalᴛ4[0], evalᴛ6[0]);
    fmt.Println(rv.Field(0).Type().AssignableTo(rv.Field(1).Type()), rv.Field(3).Type().AssignableTo(rv.Field(0).Type()),
        rv.Field(0).Type().AssignableTo(rv.Field(3).Type()), rv.Field(3).Type().Implements(reflect.TypeFor<Rd>()),
        reflect.TypeFor<Rd>().AssignableTo(rv.Field(3).Type()), rv.Field(3).Type().ConvertibleTo(rv.Field(4).Type()),
        AreEqual(rv.Field(0).Type(), rv.Field(1).Type()), AreEqual(rv.Field(3).Type(), rv.Field(4).Type()));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object libˢ = (@string)"lib"u8;

internal static void main() {
    fields();
    composites();
    fill();
    fmt.Println(typeOf<Any, Anyᴅ>(), typeOf<Rd2, Rd2ᴅ>(), typeOf<libꓸAny, go.ReflectDefinedInterfaceType.lib_package.Anyᴅ>());
    set<Any, Anyᴅ>((nint)1);
    set<Rd2, Rd2ᴅ>(new @file("generic"));
    set<Rd2, Rd2ᴅ>((nint)1);
    set<libꓸAny, go.ReflectDefinedInterfaceType.lib_package.Anyᴅ>(libˢ);
    kinds();
}

} // end main_package
