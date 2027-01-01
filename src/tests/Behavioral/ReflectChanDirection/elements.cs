namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;

partial class main_package {

partial struct tables {
    public slice</*<-*/channel<nint>> List;
    public map<@string, channel/*<-*/<nint>> By;
    public array</*<-*/channel<nint>> Pair = new(2);
}
partial struct source {
}

internal static /*<-*/channel<nint> Done(this source _) { return default; }

internal static (/*<-*/channel<nint>, error) noChannel() { return (default, default); }

internal static partial void nilElements() {
    var (recv, send) = ((any)/*<-*/channel<nint>.RecvOnly, (any)channel/*<-*/<nint>.SendOnly);
    var list = new slice</*<-*/channel<nint>>(2);
    var by = new map<@string, channel/*<-*/<nint>>{["a"] = default};
    var keyed = new map</*<-*/channel<nint>, @string>{[default] = "none"};
    ref var t = ref heap<tables>(new tables(List: list, By: by), out var Ꮡt);

    [GoFunc("nilElements.func1")] void show(@string name, reflect.Value v, any want) {
        var xΔ1 = v.Interface();
        var (_, isRecv) = xΔ1._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
        var (_, isSend) = xΔ1._ᶜʰ<channel/*<-*/<nint>>(ᐧ, GoChanDir.Send);
        var seen = new map<any, bool>{[want] = true};
        ref var m = ref heap(new Δsync.Map(), out var Ꮡm);
        Ꮡm.Store(want, name);
        var (_, loaded) = Ꮡm.Load(xΔ1);
        var (_, wantRecv) = want._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
        fmt.Println(name, AreEqual(xΔ1, want), AreEqual(want, xΔ1), seen[xΔ1], loaded, isRecv == wantRecv || isSend == !wantRecv, v.IsNil());
    }

    show("slice", reflect.ValueOf(global::go.golib.DeclaredType.Of(list, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0), recv);
    show("slice made by reflect", reflect.MakeSlice(reflect.TypeOf(global::go.golib.DeclaredType.Of(list, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), 1, 1).Index(0), recv);
    show("array", reflect.ValueOf(global::go.golib.DeclaredType.Of(new /*<-*/channel<nint>[]{}.array(2), typeof(array<global::go.golib.RecvChanᴅ<nint>>))).Index(1), recv);
    show("array addressed", reflect.ValueOf(Ꮡt).Elem().Field(2).Index(0), recv);
    show("map", reflect.ValueOf(global::go.golib.DeclaredType.Of(by, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))).MapIndex(reflect.ValueOf("a")), send);
    show("map key", reflect.ValueOf(global::go.golib.DeclaredType.Of(keyed, typeof(map<global::go.golib.RecvChanᴅ<nint>, @string>))).MapKeys()[0], recv);
    var iter = reflect.ValueOf(global::go.golib.DeclaredType.Of(by, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))).MapRange();
    iter.Next();
    show("map range", iter.Value(), send);
    show("field, slice", reflect.ValueOf(t.ΔClone()).Field(0).Index(1), recv);
    show("field, map", reflect.ValueOf(t.ΔClone()).Field(1).MapIndex(reflect.ValueOf("a")), send);
    show("pointer to an element", reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡ(list, 1), typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Elem(), recv);
    show("result", reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>([GoWrapper("source.Done-fm")] () => new source().Done(), typeof(Func<global::go.golib.RecvChanᴅ<nint>>))).Call(default)[0], recv);
    show("method result", reflect.ValueOf(new source()).MethodByName("Done").Call(default)[0], recv);
    show("one of two results", reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<(/*<-*/channel<nint>, error)>>(noChannel, typeof(Func<(global::go.golib.RecvChanᴅ<nint>, error)>))).Call(default)[0], recv);

    switch (reflect.ValueOf(global::go.golib.DeclaredType.Of(list, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Interface().type()) {
    case /*<-*/channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        fmt.Println("switch: <-chan int");
        break;
    }
    default: {
        fmt.Println("switch: another");
        break;
    }}

    var c = new channel<nint>(0);
    list[0] = c.AsRecvOnly();
    var x = reflect.ValueOf(global::go.golib.DeclaredType.Of(list, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Interface();
    var (_, one) = x._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    var (_, two) = x._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    fmt.Println("set:", AreEqual(x, ((any)c.AsRecvOnly())), AreEqual(x, ((any)c)), one, two);
    var plain = reflect.ValueOf(slice<channel<nint>>([default, c]));
    fmt.Println("two-way:", AreEqual(plain.Index(0).Interface(), ((any)(channel<nint>)(default))), AreEqual(plain.Index(1).Interface(), ((any)c)), AreEqual(plain.Index(1).Interface(), ((any)c.AsRecvOnly())));
    oneChannelTwoWays(c);
}

internal partial struct oneChannelTwoWays_slot /*dyn*/ {
    public channel<nint> C;
}

internal static void oneChannelTwoWays(channel<nint> c) {
    var direct = reflect.ValueOf(c);
    var named = new map<@string, channel<nint>>{["c"] = c, ["nil"] = default};
    var cs = new channel<channel<nint>>(1);
    cs.ᐸꟷ(c);
    var (received, _) = reflect.ValueOf(cs).Recv();
    ref var slot = ref heap<oneChannelTwoWays_slot>(new oneChannelTwoWays_slot(c), out var Ꮡslot);
    var evalᴛ1 = reflect.ValueOf(named);
    var evalᴛ2 = reflect.ValueOf("c");
    var evalᴛ3 = evalᴛ1.MapIndex(evalᴛ2);
    var evalᴛ4 = reflect.ValueOf(new map<channel<nint>, nint>{[c] = 1});
    var evalᴛ5 = evalᴛ4.MapKeys();
    var cʗ1 = c;
    var evalᴛ6 = reflect.ValueOf([GoFunc("oneChannelTwoWays.func1")] channel<nint> () => cʗ1);
    var evalᴛ7 = evalᴛ6.Call(default);
    var ways = slice<reflect.Value>([
        evalᴛ3,
        evalᴛ5[0],
        evalᴛ7[0],
        received
    ]);
    var set = new map<reflect.Value, bool>{[direct] = true};
    foreach (var (_, v) in range(ways)) {
        fmt.Print(v == direct, " ", AreEqual(((any)v), ((any)direct)), " ", reflect.DeepEqual(v, direct), " ", set[v], "; ");
    }
    fmt.Println();
    var field = reflect.ValueOf(Ꮡslot).Elem().Field(0);
    fmt.Println("one slot:", field == reflect.ValueOf(Ꮡslot.of(oneChannelTwoWays_slot.ᏑC)).Elem(), reflect.DeepEqual(field, reflect.ValueOf(Ꮡslot.of(oneChannelTwoWays_slot.ᏑC)).Elem()));
    fmt.Println("nil:", reflect.ValueOf(named).MapIndex(reflect.ValueOf("nil")) == reflect.ValueOf((channel<nint>)(default)), direct == reflect.ValueOf(new channel<nint>(0)));
}

} // end main_package
