global using Any = object;
global using Else = object;

namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using encoding;

partial class main_package {

[GoType("[]/*<-*/channel<nint>")] partial struct SR;
[GoType("map[@string, channel/*<-*/<nint>]")] partial struct MS;
[GoType("map[/*<-*/channel<nint>, Any]")] partial struct MK;
[GoType("[2]/*<-*/channel<nint>")] partial struct AR;
[GoDescriptorType(Self = typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))] public delegate channel/*<-*/<nint> FR(/*<-*/channel<nint> _);
[GoDescriptorType(Self = typeof(Func<slice<Anyᴅ>, slice<global::go.golib.RecvChanᴅ<nint>>>))] public delegate slice</*<-*/channel<nint>> FA(slice<Any> _);
[GoType("ж<slice</*<-*/channel<nint>>>")] partial struct PR;
[GoType("chan slice</*<-*/channel<nint>>")] [GoChanDir(GoChanDir.Recv)] partial struct CR;
partial struct CA /*chan Any*/;
partial struct SA /*[]Any*/;
partial struct MA /*map[@string, Any]*/;
partial struct AA /*[2]Any*/;
partial struct PA /*ж<slice<Any>>*/;
partial struct SA2 /*SA*/;
partial struct SS_N /*dyn*/ {
    public slice<Any> Q;
}

partial struct SS {
    public slice</*<-*/channel<nint>> A;
    public SR B;
    public FR F;
    public SS_N N;
}

internal static partial void rel(@string n, reflect.Type a, reflect.Type b) {
    fmt.Println(n, a, b, a.AssignableTo(b), b.AssignableTo(a), a.ConvertibleTo(b), AreEqual(a, b));
}

internal static partial void defined() {
    var c = new channel<nint>(1);
    foreach (var (_, xΔ1) in range(slice<any>([new SR(new /*<-*/channel<nint>[]{}.slice()), new MS(new map<@string, channel/*<-*/<nint>>{}), new MK(new map</*<-*/channel<nint>, Any>{}), new AR(new /*<-*/channel<nint>[2].array()), (CR)default, (CA)default, new SA(new Any[]{}.slice()), new MA(new map<@string, Any>{}), new AA(new Any[2].array()), new SA2(new Any[]{}.slice()), slice<SR>([]), new map<@string, SA>{}]))) {
        var t = reflect.TypeOf(xΔ1);
        fmt.Println(t, t.Kind(), t.Elem(), t.Elem().Kind());
        if (t.Kind() == reflect.Map) {
            fmt.Println(" key", t.Key());
        }
    }
    foreach (var (_, xΔ2) in range(new any[]{(default(FR)!).OrTypedNilFunc(), (default(FA)!).OrTypedNilFunc(), global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, channel/*<-*/<nint>>>([GoFunc("defined.func1")] channel/*<-*/<nint> (/*<-*/channel<nint> _Δp0) => default, typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>)), global::go.golib.DeclaredType.Of<Func<slice<Any>, slice</*<-*/channel<nint>>>>([GoFunc("defined.func2")] slice</*<-*/channel<nint>> (slice<Any> _Δp0) => default, typeof(Func<slice<Anyᴅ>, slice<global::go.golib.RecvChanᴅ<nint>>>))}.slice())) {
        var t = reflect.TypeOf(xΔ2);
        fmt.Println(t, t.In(0), t.Out(0));
    }
    fmt.Println(reflect.TypeOf((PR)nil), reflect.TypeOf((PR)nil).Elem(), reflect.TypeOf((PA)nil).Elem());
    rel("sr", reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(new SR(new /*<-*/channel<nint>[]{}.slice())));
    rel("sr2", reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))), reflect.TypeOf(new SR(new /*<-*/channel<nint>[]{}.slice())));
    rel("ms", reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, channel/*<-*/<nint>>{}, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))), reflect.TypeOf(new MS(new map<@string, channel/*<-*/<nint>>{})));
    rel("ar", reflect.TypeOf(global::go.golib.DeclaredType.Of(new /*<-*/channel<nint>[]{}.array(2), typeof(array<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(new AR(new /*<-*/channel<nint>[2].array())));
    rel("fr", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, channel/*<-*/<nint>>>([GoFunc("defined.func3")] channel/*<-*/<nint> (/*<-*/channel<nint> _Δp0) => default, typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))), reflect.TypeOf((default(FR)!).OrTypedNilFunc()));
    rel("fr2", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, channel/*<-*/<nint>>>([GoFunc("defined.func4")] channel/*<-*/<nint> (channel/*<-*/<nint> _Δp0) => default, typeof(Func<global::go.golib.SendChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))), reflect.TypeOf((default(FR)!).OrTypedNilFunc()));
    rel("fa", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<slice<Any>, slice</*<-*/channel<nint>>>>([GoFunc("defined.func5")] slice</*<-*/channel<nint>> (slice<Any> _Δp0) => default, typeof(Func<slice<Anyᴅ>, slice<global::go.golib.RecvChanᴅ<nint>>>))), reflect.TypeOf((default(FA)!).OrTypedNilFunc()));
    rel("sa", reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), reflect.TypeOf(new SA(new Any[]{}.slice())));
    rel("sa2", reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Else>([]), typeof(slice<Elseᴅ>))), reflect.TypeOf(new SA(new Any[]{}.slice())));
    rel("sa3", reflect.TypeOf(new SA(new Any[]{}.slice())), reflect.TypeOf(new SA2(new Any[]{}.slice())));
    rel("ma", reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, Any>{}, typeof(map<@string, Anyᴅ>))), reflect.TypeOf(new MA(new map<@string, Any>{})));
    rel("cr", reflect.TypeOf(global::go.golib.DeclaredType.Of(/*<-*/channel<slice</*<-*/channel<nint>>>.RecvOnly, typeof(/*<-*/channel<slice<global::go.golib.RecvChanᴅ<nint>>>))), reflect.TypeOf((CR)default));
    var sa = new SA(new Any[]{(nint)1, (@string)"x"}.slice());
    var v = reflect.ValueOf(sa);
    fmt.Println(v.Index(0).Type(), v.Index(0).Kind(), v.Index(0).Elem().Kind(), reflect.Append(v, reflect.ValueOf(2.5D)));
    var ms = reflect.MakeSlice(reflect.TypeOf(sa), 2, 4);
    ms.Index(0).Set(reflect.ValueOf((nint)9));
    var evalᴛ1 = ms.Type();
    var evalᴛ2 = ms.Interface();
    var evalᴛ3 = evalᴛ2._<SA>();
    var evalᴛ4 = ms.Slice(0, 1);
    var evalᴛ5 = evalᴛ4.Type();
    fmt.Println(ms, evalᴛ1, evalᴛ3[0], evalᴛ5);
    var mm = reflect.MakeMap(reflect.TypeOf(new MA(new map<@string, Any>{})));
    mm.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf((nint)3));
    fmt.Println(mm, mm.MapIndex(reflect.ValueOf("k")).Type(), mm.Interface()._<MA>()["k"]);
    ref var sr = ref heap<SR>(new SR(new /*<-*/channel<nint>[]{c.AsRecvOnly(), default}.slice()), out var Ꮡsr);
    c.ᐸꟷ(4);
    fmt.Println(reflect.ValueOf(sr).Index(0).Type(), reflect.ValueOf(sr).Index(1).Type());
    var (x, ok) = reflect.ValueOf(sr).Index(0).Recv();
    fmt.Println(x, ok);
    var sv = reflect.ValueOf(global::go.golib.DeclaredType.Of(((slice</*<-*/channel<nint>>)sr), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));
    fmt.Println(sv.Convert(reflect.TypeOf(new SR(new /*<-*/channel<nint>[]{}.slice()))).Type(), reflect.ValueOf(sr).Convert(sv.Type()).Type(), len(sv.Convert(reflect.TypeOf(new SR(new /*<-*/channel<nint>[]{}.slice()))).Interface()._<SR>()));
    ref var h = ref heap(new SS(), out var Ꮡh);
    var hv = reflect.ValueOf(Ꮡh).Elem();
    hv.Field(0).Set(reflect.ValueOf(sr));
    hv.Field(1).Set(sv);
    var cʗ1 = c;
    hv.Field(2).Set(reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, channel/*<-*/<nint>>>([GoFunc("defined.func6")] channel/*<-*/<nint> (/*<-*/channel<nint> _Δp0) => cʗ1.AsSendOnly(), typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))));
    fmt.Println(len(h.A), len(h.B), h.F(default) == c, hv.Field(3).Type(), hv.Type().Field(3).Type.Field(0).Type);
    var (b, err) = json.Marshal(new map<@string, any>{["a"] = sa, ["b"] = new MA(new map<@string, Any>{["q"] = new SA(new Any[]{default}.slice())}), ["c"] = new AA(new Any[]{(nint)1, (nint)2}.array())});
    fmt.Println((@string)b, err);
    ref var back = ref heap<SA>(out var Ꮡback);
    fmt.Println(json.Unmarshal(slice<byte>(@"[1,[2],{""z"":null}]"u8), Ꮡback), back);
    ref var bm = ref heap<MA>(out var Ꮡbm);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""a"":[2],""b"":{""z"":null}}"u8), Ꮡbm), bm);
    fmt.Println(reflect.DeepEqual(sa, new SA(new Any[]{(nint)1, (@string)"x"}.slice())), reflect.DeepEqual(sa, global::go.golib.DeclaredType.Of(((slice<Any>)sa), typeof(slice<Anyᴅ>))), AreEqual(((any)new AA(new Any[]{(nint)1, (nint)2}.array())), ((any)new AA(new Any[]{(nint)1, (nint)2}.array()))));
    fmt.Printf("%v %#v %T\n"u8, sa, new MA(new map<@string, Any>{["a"] = (nint)1}), global::go.golib.DeclaredType.Of(((slice<Any>)sa), typeof(slice<Anyᴅ>)));
    var @out = reflect.ValueOf((h.F).OrTypedNilFunc()).Call(slice<reflect.Value>([reflect.ValueOf(c.AsRecvOnly())]));
    fmt.Println(@out[0].Type());
    var ca = new CA(1);
    ca.ᐸꟷ((@string)"in");
    var (_, got, _) = reflect.Select(slice<reflect.SelectCase>([new(Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ca))]));
    fmt.Println(got.Type(), got.Elem());
    ref var ar = ref heap<AR>(new AR(new /*<-*/channel<nint>[]{c.AsRecvOnly(), default}.array()), out var Ꮡar);
    var part = reflect.ValueOf(Ꮡar).Elem().Slice(0, 1);
    fmt.Println(part.Type(), part.Len(), part.Index(0).Type(), reflect.ValueOf(sr).Slice(1, 2).Type());
    var grown = reflect.ValueOf(Ꮡsr).Elem();
    grown.Grow(8);
    grown.SetLen(3);
    fmt.Println(grown.Index(2).IsNil(), grown.Index(2).Type(), len(sr));
}

} // end main_package
