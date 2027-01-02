namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer typ, data;
}

partial struct Δrecord {
    public @string Name;
    public nint N;
}

partial struct namedMap /*map[@string, nint]*/;
partial struct namedChan /*chan nint*/;
internal delegate nint namedFunc();
partial struct namedPointer /*global::go.unsafe_package.Pointer*/;
partial struct holder {
    internal ж<Δrecord> p;
}

internal static eface words(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return ~Ꮡv.Reinterpret<any, eface>();
}

internal static @unsafe.Pointer load(@unsafe.Pointer p) { return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)); }

internal static void store(@unsafe.Pointer p, @unsafe.Pointer word) { @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), word); }

internal static any /*back*/ pack(@unsafe.Pointer typ, @unsafe.Pointer data) {
    ref var back = ref heap<any>(out var Ꮡback);

    eface h = default;
    h.typ = typ;
    h.data = data;
    global::go.golib.HeaderStore.Store(Ꮡback.Reinterpret<any, eface>(), h);
    return back;
}

internal static void collect() {
    for (nint i = 0; i < 5; i++) {
        runtime.GC();
    }
}

internal static map<uintptr, @string> cache = new map<uintptr, @string>{};

internal static partial (@string name, bool hit) typeName(any v) {
    @string name = default;
    bool hit = default;

    var key = (uintptr)words(v).typ;
    (name, hit) = cache[key, ꟷ]; if (!hit) {
        name = reflect.TypeOf(v).String();
        cache[key] = name;
    }
    return (name, hit);
}

internal partial struct main_rows /*dyn*/ {
    internal @string name;
    internal any v;
    internal @unsafe.Pointer variable;
}

internal static void main() {
    var values = slice<any>([(@string)""u8, (nint)1, new Δrecord(), slice<nint>([]), new map<@string, nint>{}, Ꮡ(new Δrecord()), new namedMap(new map<@string, nint>{})]);
    foreach (var (_, v) in range(values)) {
        typeName(v);
    }
    collect();
    foreach (var (_, v) in range(values)) {
        var (name, hit) = typeName(v);
        fmt.Printf("%s: found after a collection %v\n"u8, name, hit);
    }
    fmt.Println("types cached:", len(cache));

    var p = Ꮡ(new Δrecord(Name: "p"));
    fmt.Println("pointer:", words(p.OrTypedNil()).data == @unsafe.Pointer.FromPinnedBox(p), (uintptr)words(p.OrTypedNil()).data == (uintptr)p);

    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    ref var nm = ref heap<namedMap>(new namedMap(new map<@string, nint>{["a"] = 1}), out var Ꮡnm);
    ref var c = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc);
    ref var nc = ref heap<namedChan>(new namedChan(1), out var Ꮡnc);
    var pʗ1 = p;
    ref var f = ref heap<Func<nint>>([GoFunc("main.func1")] () => pʗ1.N, out var Ꮡf);
    var rows = slice<main_rows>([new("map", m, @unsafe.Pointer.FromPinnedBox(Ꮡm)), new("named map", nm, @unsafe.Pointer.FromPinnedBox(Ꮡnm)), new("chan", c, @unsafe.Pointer.FromPinnedBox(Ꮡc)), new("named chan", nc, @unsafe.Pointer.FromPinnedBox(Ꮡnc))]);
    foreach (var (_, r) in range(rows)) {
        @unsafe.Pointer word = load(r.variable);
        fmt.Printf("%s: load == load %v, load == data word %v, load == reflect %v\n"u8, r.name, load(r.variable) == word,
            words(r.v).data == word && (uintptr)words(r.v).data == (uintptr)word, reflect.ValueOf(r.v).Pointer() == (uintptr)word);
        var number = (uintptr)word;
        collect();
        fmt.Printf("%s: after a collection load %v, data word %v\n"u8, r.name, (uintptr)load(r.variable) == number, (uintptr)words(r.v).data == number);
    }
    fmt.Println("func:", words((f).OrTypedNilFunc()).data == ~Ꮡ(@unsafe.Pointer.OfFunc(f)), words((f).OrTypedNilFunc()).data == words((f).OrTypedNilFunc()).data);
    fmt.Println("func through a pointer:", load(@unsafe.Pointer.FromPinnedBox(Ꮡf)) == words((f).OrTypedNilFunc()).data, (uintptr)load(@unsafe.Pointer.FromPinnedBox(Ꮡf)) == (uintptr)words((f).OrTypedNilFunc()).data);
    @unsafe.Pointer up = @unsafe.Pointer.FromPinnedBox(p);
    fmt.Println("unsafe.Pointer:", words(@unsafe.Pointer.OrTypedNil(up)).data == up, (uintptr)words(@unsafe.Pointer.OrTypedNil(up)).data == (uintptr)up, words(@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default)).data == nil);
    fmt.Println("two maps:", words(new map<@string, nint>{}).data == words(new map<@string, nint>{}).data);
    fmt.Println("nil:", words((map<@string, nint>)default).data == nil, words((namedMap)default).data == nil, words((channel<nint>)(default)).data == nil,
        words((namedChan)default).data == nil, words(((Action)(default)).OrTypedNilFunc()).data == nil, words((ж<Δrecord>)nil).data == nil);

    ref var back = ref heap<any>(out var Ꮡback);
    global::go.golib.HeaderStore.Store(Ꮡback.Reinterpret<any, eface>(), words(m));
    back._<map<@string, nint>>()["b"] = 2;
    fmt.Println("round trip:", m["b"], len(m));
    global::go.golib.HeaderStore.Store(Ꮡback.Reinterpret<any, eface>(), words(@unsafe.Pointer.OrTypedNil(up)));
    fmt.Println("round trip of an unsafe.Pointer:", back._<@unsafe.Pointer>() == up, (@unsafe.Pointer.To<Δrecord>(back._<@unsafe.Pointer>())).Name);

    packed(p, m, nm, c, f);
    structs(up);
    directions(c);
    lostDirections(c);
    twoNames(nm, nc);
    nilWords(p, m, c, f);
    stored(m, nm, c, f);
    uintptrWords(p, m, c, f);
}

internal static partial void packed(ж<Δrecord> p, map<@string, nint> mʗp, namedMap nmʗp, channel<nint> cʗp, Func<nint> fʗp) {
    ref var m = ref heap(mʗp, out var Ꮡm);
    ref var nm = ref heap(nmʗp, out var Ꮡnm);
    ref var c = ref heap(cʗp, out var Ꮡc);
    ref var f = ref heap(fʗp, out var Ꮡf);

    pack(words(m).typ, load(@unsafe.Pointer.FromPinnedBox(Ꮡm)))._<map<@string, nint>>()["packed"] = 3;
    System.GC.KeepAlive(Ꮡm);
    c.ᐸꟷ(5);
    var evalᴛ1 = words(nm);
    var evalᴛ2 = load(@unsafe.Pointer.FromPinnedBox(Ꮡnm));
    var evalᴛ3 = pack(evalᴛ1.typ, evalᴛ2);
    var evalᴛ4 = words(c);
    var evalᴛ5 = load(@unsafe.Pointer.FromPinnedBox(Ꮡc));
    var evalᴛ6 = pack(evalᴛ4.typ, evalᴛ5);
    var evalᴛ7 = ᐸꟷ(evalᴛ6._ᶜʰ<channel<nint>>(GoChanDir.Both));
    var evalᴛ8 = words((f).OrTypedNilFunc());
    var evalᴛ9 = load(@unsafe.Pointer.FromPinnedBox(Ꮡf));
    var evalᴛ10 = pack(evalᴛ8.typ, evalᴛ9);
    var evalᴛ11 = evalᴛ10._ᶠ<Func<nint>>()();
    fmt.Println("packed:", m["packed"], evalᴛ3._<namedMap>()["a"],
        evalᴛ7, evalᴛ11);
    System.GC.KeepAlive(Ꮡnm);
    System.GC.KeepAlive(Ꮡc);
    System.GC.KeepAlive(Ꮡf);
    var evalᴛ12 = words(nm);
    var evalᴛ13 = load(@unsafe.Pointer.FromPinnedBox(Ꮡm));
    var evalᴛ14 = pack(evalᴛ12.typ, evalᴛ13);
    var evalᴛ15 = words((default(namedFunc)!).OrTypedNilFunc());
    var evalᴛ16 = load(@unsafe.Pointer.FromPinnedBox(Ꮡf));
    var evalᴛ17 = pack(evalᴛ15.typ, evalᴛ16);
    var evalᴛ18 = evalᴛ17._ᶠ<namedFunc>()();
    var evalᴛ19 = words((default(namedFunc)!).OrTypedNilFunc());
    var evalᴛ20 = words((f).OrTypedNilFunc());
    var evalᴛ21 = pack(evalᴛ19.typ, evalᴛ20.data);
    var evalᴛ22 = evalᴛ21._ᶠ<namedFunc>()();
    fmt.Println("packed as another type:", evalᴛ14._<namedMap>()["packed"],
        evalᴛ18, evalᴛ22);
    System.GC.KeepAlive(Ꮡm);
    System.GC.KeepAlive(Ꮡf);

    @unsafe.Pointer up = @unsafe.Pointer.FromPinnedBox(p);
    namedPointer v = (namedPointer)up;
    var evalᴛ23 = words(v);
    var evalᴛ24 = evalᴛ23.data == up;
    var evalᴛ25 = ((namedPointer)default);
    var evalᴛ26 = words(evalᴛ25);
    var evalᴛ27 = evalᴛ26.data == nil;
    var evalᴛ28 = words(v);
    var evalᴛ29 = pack(evalᴛ28.typ, up);
    var evalᴛ30 = words(v);
    var evalᴛ31 = pack(evalᴛ30.typ, nil);
    fmt.Println("named unsafe.Pointer:", evalᴛ24, evalᴛ27,
        (@unsafe.Pointer.To<Δrecord>(evalᴛ29._<namedPointer>())).Name, (@unsafe.Pointer)(evalᴛ31._<namedPointer>()) == nil);
}

partial struct wordHolder {
    internal @unsafe.Pointer p;
}
partial struct wordAndNumber {
    internal @unsafe.Pointer p;
    internal nint n;
}

internal static void structs(@unsafe.Pointer up) {
    fmt.Println("struct of an unsafe.Pointer:", words(new wordHolder(up)).data == nil, words(new wordHolder()).data == nil,
        rebuilt(new wordHolder(up))._<wordHolder>().p == up, rebuilt(new wordHolder())._<wordHolder>().p == nil);
    var both = rebuilt(new wordAndNumber(up, 2))._<wordAndNumber>();
    fmt.Println("beside a number:", words(new wordAndNumber(up, 2)).data == nil, both.p == up, both.n);
    ref var v = ref heap<any>(out var Ꮡv);

    v = new wordHolder(up);
    global::go.golib.HeaderStore.Store(Ꮡv.Reinterpret<any, eface>(), words(new wordHolder()));
    fmt.Println("nil over a live one:", v._<wordHolder>().p == nil);
}

internal static any rebuilt(any v) { return pack(words(v).typ, words(v).data); }

partial struct otherMap /*map[@string, nint]*/;
partial struct otherChan /*chan nint*/;
partial struct overNamed /*namedChan*/;
partial struct recvChan /*<-chan nint*/;
partial struct sendChan /*chan<- nint*/;
partial struct recvField {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
}

internal static void twoNames(namedMap nmʗp, namedChan ncʗp) {
    ref var nm = ref heap(nmʗp, out var Ꮡnm);
    ref var nc = ref heap(ncʗp, out var Ꮡnc);

    var evalᴛ1 = words((otherMap)default);
    var evalᴛ2 = load(@unsafe.Pointer.FromPinnedBox(Ꮡnm));
    var evalᴛ3 = pack(evalᴛ1.typ, evalᴛ2);
    var evalᴛ4 = words((otherMap)default);
    var evalᴛ5 = words(nm);
    var evalᴛ6 = pack(evalᴛ4.typ, evalᴛ5.data);
    fmt.Println("one map, two names:", evalᴛ3._<otherMap>()["a"], evalᴛ6._<otherMap>()["a"]);
    System.GC.KeepAlive(Ꮡnm);
    fmt.Println("one channel, two names:", ((channel<nint>)(pack(words((otherChan)default).typ, load(@unsafe.Pointer.FromPinnedBox(Ꮡnc)))._<otherChan>())) == ((channel<nint>)nc),
        cap(pack(words((recvChan)default).typ, load(@unsafe.Pointer.FromPinnedBox(Ꮡnc)))._<recvChan>()) == cap(nc));
    System.GC.KeepAlive(Ꮡnc);
    fmt.Println("a type over the named one:", pack(words((overNamed)default).typ, load(@unsafe.Pointer.FromPinnedBox(Ꮡnc)))._<overNamed>() != nil);
    System.GC.KeepAlive(Ꮡnc);
    ref var toMap = ref heap<otherMap>(out var ᏑtoMap);
    ref var toChan = ref heap<otherChan>(out var ᏑtoChan);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoMap), load(@unsafe.Pointer.FromPinnedBox(Ꮡnm)));
    System.GC.KeepAlive(Ꮡnm);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoChan), load(@unsafe.Pointer.FromPinnedBox(Ꮡnc)));
    System.GC.KeepAlive(Ꮡnc);
    toMap["two names"] = 6;
    fmt.Println("stored under another name:", nm["two names"], ((channel<nint>)toChan) == ((channel<nint>)nc));
    delete(nm, "two names"u8);
}

internal static void directions(channel<nint> c) {
    /*<-*/channel<nint> recv = c.AsRecvOnly();
    var (named, receive) = (reflect.TypeOf((namedChan)default), reflect.TypeOf((recvChan)default));
    foreach (var (_, vᴛ1) in range(slice<reflect.Value>([reflect.ValueOf(c), reflect.ValueOf(recv.AsRecvOnly()), reflect.ValueOf(new recvField(c.AsRecvOnly())).Field(0), reflect.ValueOf((recvChan)c), reflect.ValueOf((sendChan)c), reflect.ValueOf((recvChan)default)]))) {
        ref var v = ref heap(new reflect.Value(), out var Ꮡv);
        v = vᴛ1;

        foreach (var (_, t) in range(slice<reflect.Type>([named, receive]))) {
            var tʗ1 = t;
            var vʗ1 = v;

            var tʗ2 = t;
            var vʗ2 = v;

                var tʗ3 = t;
                var vʗ3 = v;
            fmt.Println(v.Type(), "to", t, refused([GoFunc("directions.func1")] () => {
                fmt.Print(vʗ1.Convert(tʗ1).Type(), " ");
            }), refused([GoFunc("directions.func2")] () => {
                reflect.New(tʗ2).Elem().Set(vʗ2);
            }),
                refused([GoFunc("directions.func3")] () => {
                    reflect.MakeMap(reflect.MapOf(reflect.TypeOf((nint)0), tʗ3)).SetMapIndex(reflect.ValueOf((nint)1), vʗ3);
                }));
        }
    }
}

internal partial struct lostDirections_type /*dyn*/ {
    internal @string name;
    internal reflect.Value v;
}

internal static void lostDirections(channel<nint> c) {
    /*<-*/channel<nint> recv = c.AsRecvOnly();
    channel/*<-*/<nint> send = c.AsSendOnly();
    var (receivers, senders) = (new channel</*<-*/channel<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)), new channel<channel/*<-*/<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Send }, null)));
    receivers.ᐸꟷ(recv);
    senders.ᐸꟷ(send);
    var key = reflect.ValueOf("k");
    var evalᴛ1 = reflect.ValueOf(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["k"] = recv}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>)));
    var evalᴛ2 = evalᴛ1.MapIndex(key);
    var evalᴛ3 = reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([recv]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));
    var evalᴛ4 = evalᴛ3.Index(0);
    var evalᴛ5 = array</*<-*/channel<nint>>([recv]);
    var evalᴛ6 = reflect.ValueOf(global::go.golib.DeclaredType.Of(evalᴛ5, typeof(array<global::go.golib.RecvChanᴅ<nint>>)));
    var evalᴛ7 = evalᴛ6.Index(0);
    var recvʗ1 = recv;
    var evalᴛ8 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>([GoFunc("lostDirections.func1")] /*<-*/channel<nint> () => recvʗ1, typeof(Func<global::go.golib.RecvChanᴅ<nint>>)));
    var evalᴛ9 = evalᴛ8.Call(default);
    var evalᴛ10 = received(receivers.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)));
    var evalᴛ11 = reflect.ValueOf(global::go.golib.DeclaredType.Of(new map<@string, channel/*<-*/<nint>>{["k"] = send}, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>)));
    var evalᴛ12 = evalᴛ11.MapIndex(key);
    var evalᴛ13 = reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([send]), typeof(slice<global::go.golib.SendChanᴅ<nint>>)));
    var evalᴛ14 = evalᴛ13.Index(0);
    var evalᴛ15 = array<channel/*<-*/<nint>>([send]);
    var evalᴛ16 = reflect.ValueOf(global::go.golib.DeclaredType.Of(evalᴛ15, typeof(array<global::go.golib.SendChanᴅ<nint>>)));
    var evalᴛ17 = evalᴛ16.Index(0);
    var sendʗ1 = send;
    var evalᴛ18 = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>>>([GoFunc("lostDirections.func2")] channel/*<-*/<nint> () => sendʗ1, typeof(Func<global::go.golib.SendChanᴅ<nint>>)));
    var evalᴛ19 = evalᴛ18.Call(default);
    var evalᴛ20 = received(senders.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Send }, null)));
    var evalᴛ21 = reflect.ValueOf(new map<@string, channel<nint>>{["k"] = c});
    var evalᴛ22 = evalᴛ21.MapIndex(key);
    foreach (var (_, vᴛ1) in range(slice<lostDirections_type>([
        new("recv map", evalᴛ2),
        new("recv slice", evalᴛ4),
        new("recv array", evalᴛ7),
        new("recv result", evalᴛ9[0]),
        new("recv received", evalᴛ10),
        new("send map", evalᴛ12),
        new("send slice", evalᴛ14),
        new("send array", evalᴛ17),
        new("send result", evalᴛ19[0]),
        new("send received", evalᴛ20),
        new("both map", evalᴛ22)
    ]))) {
        ref var from = ref heap(new lostDirections_type(), out var Ꮡfrom);
        from = vᴛ1;

        foreach (var (_, t) in range(slice<reflect.Type>([reflect.TypeOf((namedChan)default), reflect.TypeOf((recvChan)default), reflect.TypeOf((sendChan)default), reflect.TypeOf(recv.AsRecvOnly()), reflect.TypeOf(send.AsSendOnly())]))) {
            var fromʗ1 = from;
            var tʗ1 = t;

            var fromʗ2 = from;
            var tʗ2 = t;
            fmt.Println(from.name, "to", t, refused([GoFunc("lostDirections.func3")] () => {
                fmt.Print(fromʗ1.v.Convert(tʗ1).Type(), " ");
            }), refused([GoFunc("lostDirections.func4")] () => {
                reflect.New(tʗ2).Elem().Set(fromʗ2.v);
            }));
        }
    }
}

internal static reflect.Value received(any from) {
    var (v, _) = reflect.ValueOf(from).Recv();
    return v;
}

internal static partial bool /*no*/ refused(Action f) { bool no = default; GoFrame ᒐ = default; try {
    defer([GoFunc("refused.func1")] () => {
        no = recover() != nil;
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return no; }

internal static void nilWords(ж<Δrecord> Ꮡp, map<@string, nint> mʗp, channel<nint> c, Func<nint> f) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var m = ref heap(mʗp, out var Ꮡm);

    fmt.Println("nil word:", pack(words(m).typ, nil)._<map<@string, nint>>() == nil, pack(words(c).typ, nil)._ᶜʰ<channel<nint>>(GoChanDir.Both) == nil,
        pack(words((f).OrTypedNilFunc()).typ, nil)._ᶠ<Func<nint>>() == nil, pack(words(new holder(Ꮡp)).typ, nil)._<holder>().p == nil, pack(words(Ꮡp.OrTypedNil()).typ, nil)._<ж<Δrecord>>() == nil);
    var Δarray = pack(words(array<ж<Δrecord>>([Ꮡp])).typ, nil);
    fmt.Printf("nil word of an array: %T %d %v\n"u8, Δarray, /* len(array.([1]*record)) */ (nint)1, Δarray._<array<ж<Δrecord>>>(1)[0] == nil);
    @unsafe.Pointer word = words(new holder()).data;
    fmt.Println("another value's nil word:", pack(words(m).typ, word)._<map<@string, nint>>() == nil, pack(words(new ж<Δrecord>[]{}.array(1)).typ, word)._<array<ж<Δrecord>>>(1)[0] == nil,
        pack(words(Ꮡ(new holder())).typ, word)._<ж<holder>>() == nil, pack(words(Ꮡm).typ, words((map<@string, nint>)default).data)._<ж<map<@string, nint>>>() == nil);
}

internal static partial void stored(map<@string, nint> mʗp, namedMap nm, channel<nint> c, Func<nint> fʗp) {
    ref var m = ref heap(mʗp, out var Ꮡm);
    ref var f = ref heap(fʗp, out var Ꮡf);

    ref var toMap = ref heap<map<@string, nint>>(out var ᏑtoMap);
    ref var toNamed = ref heap<namedMap>(out var ᏑtoNamed);
    ref var toChan = ref heap<channel<nint>>(out var ᏑtoChan);
    ref var toFunc = ref heap<namedFunc>(out var ᏑtoFunc);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoMap), words(m).data);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoNamed), load(@unsafe.Pointer.FromPinnedBox(Ꮡm)));
    System.GC.KeepAlive(Ꮡm);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoChan), words(c).data);
    store(@unsafe.Pointer.FromPinnedBox(ᏑtoFunc), load(@unsafe.Pointer.FromPinnedBox(Ꮡf)));
    System.GC.KeepAlive(Ꮡf);
    toMap["stored"] = 4;
    var evalᴛ1 = toChan == c;
    var evalᴛ2 = toFunc();
    fmt.Println("stored:", m["stored"], toNamed["stored"], evalᴛ1, evalᴛ2);

    var number = (uintptr)load(@unsafe.Pointer.FromPinnedBox(Ꮡf));
    fmt.Println("one func, two types:", load(@unsafe.Pointer.FromPinnedBox(ᏑtoFunc)) == words((f).OrTypedNilFunc()).data, words((toFunc).OrTypedNilFunc()).data == words((f).OrTypedNilFunc()).data);
    f = default;
    collect();
    store(@unsafe.Pointer.FromPinnedBox(Ꮡf), load(@unsafe.Pointer.FromPinnedBox(ᏑtoFunc)));
    System.GC.KeepAlive(ᏑtoFunc);
    fmt.Println("after a collection:", f(), (uintptr)load(@unsafe.Pointer.FromPinnedBox(Ꮡf)) == number);

    foreach (var (_, variable) in range(slice<@unsafe.Pointer>([@unsafe.Pointer.FromPinnedBox(ᏑtoMap), @unsafe.Pointer.FromPinnedBox(ᏑtoNamed), @unsafe.Pointer.FromPinnedBox(ᏑtoChan), @unsafe.Pointer.FromPinnedBox(ᏑtoFunc)]))) {
        store(variable, nil);
    }
    fmt.Println("stored nil:", toMap == nil, toNamed == nil, toChan == nil, toFunc == nil, len(m) > 0);

    reflect.ValueOf(ᏑtoNamed).Elem().Set(reflect.ValueOf(m));
    var named = reflect.ValueOf(c).Convert(reflect.TypeOf((namedChan)default)).Interface()._<namedChan>();
    fmt.Println("reflect:", toNamed["stored"], cap(named) == cap(c));
}

internal static any _ᴛ1ʗ = new map<nint, namedChan>{};
internal static any _ᴛ2ʗ = new map<nint, recvChan>{};

} // end main_package
