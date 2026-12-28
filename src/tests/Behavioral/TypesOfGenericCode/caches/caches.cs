global using Any = object;

namespace go.TypesOfGenericCode;

using bytes = bytes_package;
using gob = encoding.gob_package;
using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sync = sync_package;
using encoding;
using io = io_package;

partial class caches_package {

partial interface Named {
    nint M();
}
partial struct impl /*num:nint*/;

internal static nint M⁔(/*this*/ impl i) { return (nint)i; }

partial struct PA {
    public slice<any> L;
    public map<@string, any> M;
    public any F;
}
partial struct NA {
    public slice<Any> L;
    public map<@string, Any> M;
    public Any F;
}
partial struct Box<T> {
    public T V; /*`json:"v"`*/
    public slice<T> W;
}

internal static reflect.Type of<T>(T v) {
    v = v.ΔCopy();

    return reflect.TypeOf((v).OrTypedNilOf());
}

internal static @string js(any v) {
    var (b, err) = json.Marshal(v);
    return fmt.Sprint((@string)b, " ", err);
}
internal static @string un<T>(@string s) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return fmt.Sprintf("%T %v %v"u8, (v.ΔCopy()).OrTypedNilOf(), (v.ΔCopy()).OrTypedNilOf(), err);
}
internal static partial @string gb<T>(T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    var errΔ1 = gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode(Ꮡv); if (errΔ1 != nil) {
        return "enc "u8 + errΔ1.Error();
    }
    ref var w = ref heap(builtin.GoZero<T>(), out var Ꮡw);
    var err = gob.NewDecoder(new bytes_BufferжReader(Ꮡb)).Decode(Ꮡw);
    return fmt.Sprintf("%T %v %v"u8, (w.ΔCopy()).OrTypedNilOf(), (w.ΔCopy()).OrTypedNilOf(), err);
}
internal partial struct gany_h /*dyn*/ {
    public any X;
}

internal static partial @string gany(any v) {
    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    ref var h = ref heap<gany_h>(new gany_h(v), out var Ꮡh);
    var errΔ1 = gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode(Ꮡh); if (errΔ1 != nil) {
        return "enc "u8 + errΔ1.Error();
    }
    ref var w = ref heap(new gany_h(), out var Ꮡw);
    var err = gob.NewDecoder(new bytes_BufferжReader(Ꮡb)).Decode(Ꮡw);
    return fmt.Sprintf("%T %v %v"u8, w.X, w.X, err);
}

internal partial struct plain_v /*dyn*/ {
    public slice<channel<nint>> C;
}

internal static void plain() {
    fmt.Println(js(slice<any>([(nint)1, (@string)"a"])), js(new PA(L: [(nint)1], F: (nint)2)), js(new Box<any>(V: (nint)1)), js(new Box<slice<any>>(V: [(nint)1])));
    fmt.Println(js(slice<channel<nint>>([default])), js(new map<@string, channel<nint>>{["a"] = default}), js(new plain_v([default])));
    fmt.Println(un<slice<any>>(@"[1,""b""]"), un<slice<any>>(@"{""a"":1}"), un<map<@string, any>>(@"[1]"), un<Box<slice<any>>>(@"{""v"":3}"), un<slice<channel<nint>>>(@"[1]"));
    fmt.Println(gb(slice<any>([(nint)1, (@string)"x"])), gb(new PA(L: [(nint)1], M: new map<@string, any>{["k"] = (@string)"v"})));
    fmt.Println(gany(slice<any>([(nint)1, (nint)2])), gany(slice<channel<nint>>([])));
}
internal partial struct named_v /*dyn*/ {
    public slice</*<-*/channel<nint>> C;
}

internal static void named() {
    fmt.Println(js(global::go.golib.DeclaredType.Of(slice<Any>([(nint)1, (@string)"a"]), typeof(slice<Anyᴅ>))), js(new NA(L: [(nint)1], F: (nint)2)), js(new Box<Any>(V: (nint)1)), js(new Box<slice<Any>>(V: [(nint)1])));
    fmt.Println(js(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([default]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), js(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["a"] = default}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))), js(new named_v([default])));
    ref var v = ref heap<slice<Any>>(out var Ꮡv);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""a"":1}"u8), global::go.golib.DeclaredType.Of(Ꮡv, typeof(ж<slice<Anyᴅ>>))));
    ref var m = ref heap<map<@string, Any>>(out var Ꮡm);
    fmt.Println(json.Unmarshal(slice<byte>(@"[1]"u8), global::go.golib.DeclaredType.Of(Ꮡm, typeof(ж<map<@string, Anyᴅ>>))), json.Unmarshal(slice<byte>(@"{""q"":[1]}"u8), global::go.golib.DeclaredType.Of(Ꮡm, typeof(ж<map<@string, Anyᴅ>>))), global::go.golib.DeclaredType.Of(m, typeof(map<@string, Anyᴅ>)));
    ref var b = ref heap(new Box<slice<Any>>(), out var Ꮡb);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""v"":[3]}"u8), Ꮡb), b);
    ref var c = ref heap<slice</*<-*/channel<nint>>>(out var Ꮡc);
    fmt.Println(json.Unmarshal(slice<byte>(@"[1]"u8), global::go.golib.DeclaredType.Of(Ꮡc, typeof(ж<slice<global::go.golib.RecvChanᴅ<nint>>>))));
    fmt.Println(gb(new NA(L: [(nint)1], M: new map<@string, Any>{["k"] = (@string)"v"})));
    fmt.Println(gany(global::go.golib.DeclaredType.Of(slice<Any>([(nint)1, (nint)2]), typeof(slice<Anyᴅ>))), gany(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))));
}
internal static partial void maps(reflect.Type first, reflect.Type second) {
    var m = new map<reflect.Type, @string>{};
    m[first] = first.String();
    m[second] = second.String();
    ref var s = ref heap(new sync.Map(), out var Ꮡs);
    Ꮡs.Store(second, second.String());
    Ꮡs.Store(first, first.String());
    var (a, _) = Ꮡs.Load(first);
    var (b, _) = Ꮡs.Load(second);
    fmt.Println(len(m), m[first], m[second], a, b);
    delete(m, first);
    fmt.Println(len(m), m[second]);
    var x = new map<any, nint>{[first] = 1};
    x[second]++;
    fmt.Println(x[first] > 0, len(x));
}

internal partial struct Run_v /*dyn*/ {
    public slice<slice<any>> X;
}

internal partial struct Run_vᴛ1 /*dyn*/ {
    public slice<slice<Any>> X;
}

public static partial void Run() {
    gob.Register(slice<any>([]));
    gob.Register(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)));
    gob.Register((impl)0);
    named();
    plain();
    named();
    fmt.Println(js(slice<slice<any>>([[(nint)1]])), js(global::go.golib.DeclaredType.Of(slice<slice<Any>>([[(nint)1]]), typeof(slice<slice<Anyᴅ>>))), js(slice<slice<channel<nint>>>([[default]])), js(global::go.golib.DeclaredType.Of(slice<slice</*<-*/channel<nint>>>([[default]]), typeof(slice<slice<global::go.golib.RecvChanᴅ<nint>>>))));
    fmt.Println(gb(new Run_v([[(nint)1]])), gb(new Run_vᴛ1([[(@string)"a"]])));
    ref var u = ref heap<slice<slice<any>>>(out var Ꮡu);
    ref var w = ref heap<slice<slice<Any>>>(out var Ꮡw);
    fmt.Println(json.Unmarshal(slice<byte>(@"[3]"u8), Ꮡu), json.Unmarshal(slice<byte>(@"[3]"u8), global::go.golib.DeclaredType.Of(Ꮡw, typeof(ж<slice<slice<Anyᴅ>>>))));
    var (pc, nc, sc) = (reflect.TypeOf(slice<channel<nint>>([])), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))));
    var (pa, na) = (reflect.TypeOf(slice<any>([])), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))));
    maps(pc, nc);
    maps(nc, pc);
    maps(nc, sc);
    maps(sc, nc);
    maps(pa, na);
    maps(na, pa);
    var three = new map<reflect.Type, @string>{[nc] = "recv", [pc] = "both", [sc] = "send"};
    fmt.Println(three[nc], three[pc], three[sc], len(three));
    fmt.Println(reflect.SliceOf(pc), reflect.SliceOf(nc), reflect.SliceOf(sc), reflect.SliceOf(pc));
    fmt.Println(reflect.PointerTo(na), reflect.PointerTo(pa), reflect.ArrayOf(2, nc), reflect.ArrayOf(2, pc), reflect.ChanOf(reflect.BothDir, na), reflect.ChanOf(reflect.BothDir, pa));
    fmt.Println(reflect.FuncOf([na], [pa], false), reflect.FuncOf([pa], [na], false));
    fmt.Println(reflect.DeepEqual(global::go.golib.DeclaredType.Of(slice<Any>([global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>))]), typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(slice<Any>([global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>))]), typeof(slice<Anyᴅ>))), reflect.DeepEqual(new NA(L: [(nint)1]), new NA(L: [(nint)1])), reflect.DeepEqual(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([default]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([default]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))));
    var (mm, ok) = reflect.TypeFor<Named>().MethodByName("M");
    fmt.Println(mm.Name, ok, AreEqual(of<nint>(3), reflect.TypeFor<nint>()), AreEqual(nc, sc));
}

} // end caches_package
