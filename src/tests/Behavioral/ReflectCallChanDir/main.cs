namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct T {
    internal nint n;
}

public static @string Recv(this T _, /*<-*/channel<nint> c) { return kind(c.AsRecvOnly()); }
public static @string Send(this T _, channel/*<-*/<nint> c) { return kind(c.AsSendOnly()); }
public static @string Both(this T _, channel<nint> c) { return kind(c); }

partial struct E {
    /*embed*/ public T T;
}

partial interface I {
    @string Recv(/*<-*/channel<nint> _);
    @string Send(channel/*<-*/<nint> _);
    @string Both(channel<nint> _);
}

partial struct Named /*chan nint*/;

partial struct NamedR /*<-chan nint*/;

[GoDescriptorType(Self = typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>))] public delegate @string RF(/*<-*/channel<nint> _);

internal static @string kind(any c) { return fmt.Sprintf("%T"u8, c); }

internal static @string recv(/*<-*/channel<nint> c) { return kind(c.AsRecvOnly()); }
internal static @string send(channel/*<-*/<nint> c) { return kind(c.AsSendOnly()); }
internal static @string both(channel<nint> c) { return kind(c); }
internal static @string named(Named c) { return kind(c); }
internal static @string namedR(NamedR c) { return kind(c); }

internal static @string many(nint n, params variadic</*<-*/channel<nint>> csʗp) {
    var cs = csʗp.sslice();

    return fmt.Sprint(n, len(cs), cap(cs[0]));
}

internal static @string @fixed(/*<-*/channel<nint> c, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    return fmt.Sprint(kind(c.AsRecvOnly()), n);
}

internal static /*<-*/channel<nint> give() { return default; }
internal static @string two(channel/*<-*/<nint> a, /*<-*/channel<nint> b) { return kind(a.AsSendOnly()) + kind(b.AsRecvOnly()); }

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

[GoLazy] partial class lazyᴛassignable { internal static map<@string, map<@string, bool>> assignable = new map<@string, map<@string, bool>>{
    ["<-chan"] = new map<@string, bool>{["<-chan"] = true, ["chan"] = true, ["Named"] = true, ["nil <-chan"] = true},
    ["chan<-"] = new map<@string, bool>{["chan<-"] = true, ["chan"] = true, ["Named"] = true},
    ["chan"] = new map<@string, bool>{["chan"] = true, ["Named"] = true}
}; }

internal partial struct main_args /*dyn*/ {
    internal @string n;
    internal reflect.Value v;
}

internal partial struct main_callees /*dyn*/ {
    internal @string n;
    internal bool open;
    internal array<reflect.Value> f = new(3, () => new(nil));
}

internal partial struct main_st /*dyn*/ {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
    public channel/*<-*/<nint> S = channel/*<-*/<nint>.SendOnly;
    public channel<nint> B;
}

internal static void main() {
    var c = new channel<nint>(1);
    var args = slice<main_args>([new("<-chan", reflect.ValueOf(c.AsRecvOnly())), new("chan<-", reflect.ValueOf(c.AsSendOnly())), new("chan", reflect.ValueOf(c)), new("chan string", reflect.ValueOf(new channel<@string>(0))),
        new("Named", reflect.ValueOf((Named)c)), new("nil <-chan", reflect.Zero(reflect.TypeOf(c.AsRecvOnly())))]);
    ref var t = ref heap<T>(new T(1), out var Ꮡt);
    ref var i = ref heap<I>(out var Ꮡi);

    i = t;
    var iv = reflect.ValueOf(Ꮡi).Elem();
    var evalᴛ1 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>(recv, typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>)));
    var evalᴛ2 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>(send, typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>)));
    var evalᴛ3 = reflect.ValueOf(both);
    var evalᴛ4 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>([GoFunc("main.func1")] @string (/*<-*/channel<nint> cΔ1) => kind(cΔ1.AsRecvOnly()), typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>)));
    var evalᴛ5 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>([GoFunc("main.func2")] @string (channel/*<-*/<nint> cΔ2) => kind(cΔ2.AsSendOnly()), typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>)));
    var evalᴛ6 = reflect.ValueOf([GoFunc("main.func3")] @string (channel<nint> cΔ3) => kind(cΔ3));
    var tʗ1 = t;
    var evalᴛ7 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>([GoWrapper("T.Recv-fm")] (/*<-*/channel<nint> p1) => tʗ1.Recv(p1), typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>)));
    var tʗ2 = t;
    var evalᴛ8 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>([GoWrapper("T.Send-fm")] (channel/*<-*/<nint> p1) => tʗ2.Send(p1), typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>)));
        var tʗ3 = t;
    var callees = slice<main_callees>([
        new("func", false, array<reflect.Value>([evalᴛ1, evalᴛ2, evalᴛ3])),
        new("literal", true, array<reflect.Value>([evalᴛ4, evalᴛ5, evalᴛ6])),
        new("method value", true, array<reflect.Value>([evalᴛ7, evalᴛ8, reflect.ValueOf([GoWrapper("T.Both-fm")] (channel<nint> p1) => tʗ3.Both(p1))])),
        new("method", false, array<reflect.Value>([reflect.ValueOf(t).MethodByName("Recv"), reflect.ValueOf(t).MethodByName("Send"), reflect.ValueOf(t).MethodByName("Both")])),
        new("promoted", false, array<reflect.Value>([reflect.ValueOf(new E(t)).MethodByName("Recv"), reflect.ValueOf(new E(t)).MethodByName("Send"), reflect.ValueOf(new E(t)).MethodByName("Both")])),
        new("interface", false, array<reflect.Value>([iv.MethodByName("Recv"), iv.MethodByName("Send"), iv.MethodByName("Both")])),
        new("interface value", true, array<reflect.Value>([reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>(i.Recv, typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>))), reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>(i.Send, typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>))), reflect.ValueOf(i.Both)]))
    ]);
    foreach (var (_, vᴛ1) in range(callees)) {
        ref var f = ref heap(new main_callees(), out var Ꮡf);
        f = vᴛ1.ΔClone();

        foreach (var (k, p) in range(slice<@string>(["<-chan", "chan<-", "chan"]))) {
            foreach (var (_, vᴛ2) in range(args)) {
                ref var a = ref heap(new main_args(), out var Ꮡa);
                a = vᴛ2;

                if (f.open && !assignable[p][a.n]) {
                    continue;
                }
                var aʗ1 = a;
                var fʗ1 = f;
                @try(fmt.Sprintf("%s(%s) of %s:"u8, f.n, p, a.n), [GoFunc("main.func4")] () => fʗ1.f[k].Call([aʗ1.v])[0]);
            }
        }
    }
    foreach (var (_, vᴛ3) in range(args)) {
        ref var a = ref heap(new main_args(), out var Ꮡa);
        a = vᴛ3;

        var x = slice<reflect.Value>([a.v]);
        var xʗ1 = x;
        @try("RF of "u8 + a.n + ":"u8, [GoFunc("main.func5")] () => reflect.ValueOf(new RF(recv)).Call(xʗ1)[0]);
        var aʗ2 = a;
        @try("fixed of "u8 + a.n + ":"u8, [GoFunc("main.func6")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ</*<-*/channel<nint>, nint, @string>>(@fixed, typeof(Funcꓸꓸꓸ<global::go.golib.RecvChanᴅ<nint>, nint, @string>))).Call(slice<reflect.Value>([aʗ2.v, reflect.ValueOf((nint)3)]))[0]);
        var aʗ3 = a;
        @try("CallSlice of "u8 + a.n + ":"u8, [GoFunc("main.func7")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ</*<-*/channel<nint>, nint, @string>>(@fixed, typeof(Funcꓸꓸꓸ<global::go.golib.RecvChanᴅ<nint>, nint, @string>))).CallSlice(slice<reflect.Value>([aʗ3.v, reflect.ValueOf(slice<nint>([3, 4]))]))[0]);
        var aʗ4 = a;
        var tʗ4 = t;
        @try("Method.Func of "u8 + a.n + ":"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
            var (mΔ1, _) = reflect.TypeOf(tʗ4).MethodByName("Recv");
            return mΔ1.Func.Call(slice<reflect.Value>([reflect.ValueOf(tʗ4), aʗ4.v]))[0];
        });
        var aʗ5 = a;
        var tʗ5 = t;
        @try("expression of "u8 + a.n + ":"u8, [GoFunc("main.func9")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<T, /*<-*/channel<nint>, @string>>(((Func<T, /*<-*/channel<nint>, @string>)(main_package.Recv)), typeof(Func<T, global::go.golib.RecvChanᴅ<nint>, @string>))).Call(slice<reflect.Value>([reflect.ValueOf(tʗ5), aʗ5.v]))[0]);

        if (a.n == "<-chan"u8 || a.n == "chan<-"u8 || a.n == "nil <-chan"u8) {
            var xʗ2 = x;
            @try("Named of "u8 + a.n + ":"u8, [GoFunc("main.func10")] () => reflect.ValueOf(named).Call(xʗ2)[0]);
        }

        if (!assignable["<-chan"][a.n]) {
            continue;
        }

        var xʗ3 = x;
        @try("NamedR of "u8 + a.n + ":"u8, [GoFunc("main.func11")] () => reflect.ValueOf(namedR).Call(xʗ3)[0]);
        var aʗ6 = a;
        @try("variadic of "u8 + a.n + ":"u8, [GoFunc("main.func12")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<nint, /*<-*/channel<nint>, @string>>(many, typeof(Funcꓸꓸꓸ<nint, global::go.golib.RecvChanᴅ<nint>, @string>))).Call(slice<reflect.Value>([reflect.ValueOf((nint)7), aʗ6.v, aʗ6.v]))[0]);
        var xʗ4 = x;
        @try("MakeFunc of "u8 + a.n + ":"u8, [GoFunc("main.func13")] () => {
            var f = reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>(recv, typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>))), [GoFunc("main.func13.1")] (slice<reflect.Value> @in) => slice<reflect.Value>([reflect.ValueOf(fmt.Sprint("made ", @in[0].Cap()))]));
            return f.Call(xʗ4)[0];
        });
        var xʗ5 = x;
        @try("MakeFunc result "u8 + a.n + ":"u8, [GoFunc("main.func14")] () => {
            var xʗ6 = xʗ5;
            return reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>(give, typeof(Func<global::go.golib.RecvChanᴅ<nint>>))), [GoFunc("main.func14.1")] (slice<reflect.Value> _Δp0) => xʗ6).Call(default)[0].Cap();
        });
        var m = new map<@string, /*<-*/channel<nint>>{};
        var aʗ7 = a;
        var mʗ1 = m;
        @try("SetMapIndex of "u8 + a.n + ":"u8, [GoFunc("main.func15")] () => {
            reflect.ValueOf(global::go.golib.DeclaredType.Of(mʗ1, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))).SetMapIndex(reflect.ValueOf("k"), aʗ7.v);
            return cap(mʗ1["k"]);
        });
        var s = slice</*<-*/channel<nint>>([default]);
        var aʗ8 = a;
        var sʗ1 = s;
        @try("Append of "u8 + a.n + ":"u8, [GoFunc("main.func16")] () => {
            var sΔ1 = reflect.Append(reflect.ValueOf(global::go.golib.DeclaredType.Of(sʗ1, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), aʗ8.v);
            return fmt.Sprint(sΔ1.Len(), sΔ1.Index(1).Cap());
        });
        var aʗ9 = a;
        var sʗ2 = s;
        @try("Set of an element, "u8 + a.n + ":"u8, [GoFunc("main.func17")] () => {
            reflect.ValueOf(global::go.golib.DeclaredType.Of(sʗ2, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Set(aʗ9.v);
            return cap(sʗ2[0]);
        });
        ref var r = ref heap<array</*<-*/channel<nint>>>(new /*<-*/channel<nint>[]{}.array(2), out var Ꮡr);
        var aʗ10 = a;
        @try("Set of an array's, "u8 + a.n + ":"u8, [GoFunc("main.func18")] () => {
            reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<array<global::go.golib.RecvChanᴅ<nint>>>))).Elem().Index(1).Set(aʗ10.v);
            return cap(Ꮡr.Value[1]);
        });
        var cc = new channel</*<-*/channel<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
        var aʗ11 = a;
        var ccʗ1 = cc;
        @try("Send of "u8 + a.n + ":"u8, [GoFunc("main.func19")] () => {
            reflect.ValueOf(ccʗ1.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Send(aʗ11.v);
            return cap(ᐸꟷ(ccʗ1));
        });
    }

    ref var st = ref heap(new main_st(), out var Ꮡst);
    ref var e = ref heap<reflect.Value>(reflect.ValueOf(Ꮡst).Elem(), out var Ꮡe);
    ref var b = ref heap<channel<nint>>(out var Ꮡb);
    foreach (var (_, vᴛ4) in range(args)) {
        ref var a = ref heap(new main_args(), out var Ꮡa);
        a = vᴛ4;

        foreach (var iΔ1 in range(3)) {
            var aʗ12 = a;
            var eʗ1 = e;
            @try(fmt.Sprint("field ", iΔ1, " of ", a.n, ":"), [GoFunc("main.func20")] () => {
                eʗ1.Field(iΔ1).Set(aʗ12.v);
                return eʗ1.Field(iΔ1).Cap();
            });
        }
        var aʗ13 = a;
        @try("variable of "u8 + a.n + ":"u8, [GoFunc("main.func21")] () => {
            reflect.ValueOf(Ꮡb).Elem().Set(aʗ13.v);
            return cap(Ꮡb.ValueSlot);
        });
    }
    var argsʗ1 = args;
    @try("two", [GoFunc("main.func22")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, /*<-*/channel<nint>, @string>>(two, typeof(Func<global::go.golib.SendChanᴅ<nint>, global::go.golib.RecvChanᴅ<nint>, @string>))).Call([argsʗ1[1].v, argsʗ1[0].v])[0]);
    var argsʗ2 = args;
    @try("two swapped", [GoFunc("main.func23")] () => reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, /*<-*/channel<nint>, @string>>(two, typeof(Func<global::go.golib.SendChanᴅ<nint>, global::go.golib.RecvChanᴅ<nint>, @string>))).Call([argsʗ2[0].v, argsʗ2[1].v])[0]);
    types();
}

} // end main_package
