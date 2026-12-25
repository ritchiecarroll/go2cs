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

internal static void nilElements() {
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

    show("slice", reflect.ValueOf(list).Index(0), recv);
    show("slice made by reflect", reflect.MakeSlice(reflect.TypeOf(list), 1, 1).Index(0), recv);
    show("array", reflect.ValueOf(new /*<-*/channel<nint>[]{}.array(2)).Index(1), recv);
    show("array addressed", reflect.ValueOf(Ꮡt).Elem().Field(2).Index(0), recv);
    show("map", reflect.ValueOf(by).MapIndex(reflect.ValueOf("a")), send);
    show("map key", reflect.ValueOf(keyed).MapKeys()[0], recv);
    var iter = reflect.ValueOf(by).MapRange();
    iter.Next();
    show("map range", iter.Value(), send);
    show("field, slice", reflect.ValueOf(t.ΔClone()).Field(0).Index(1), recv);
    show("field, map", reflect.ValueOf(t.ΔClone()).Field(1).MapIndex(reflect.ValueOf("a")), send);
    show("pointer to an element", reflect.ValueOf(Ꮡ(list, 1)).Elem(), recv);
    show("result", reflect.ValueOf(() => new source().Done()).Call(default)[0], recv);
    show("method result", reflect.ValueOf(new source()).MethodByName("Done").Call(default)[0], recv);
    show("one of two results", reflect.ValueOf(noChannel).Call(default)[0], recv);

    switch (reflect.ValueOf(list).Index(0).Interface().type()) {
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
    var x = reflect.ValueOf(list).Index(0).Interface();
    var (_, one) = x._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    var (_, two) = x._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    fmt.Println("set:", AreEqual(x, ((any)c.AsRecvOnly())), AreEqual(x, ((any)c)), one, two);
    var plain = reflect.ValueOf(slice<channel<nint>>([default, c]));
    fmt.Println("two-way:", AreEqual(plain.Index(0).Interface(), ((any)(channel<nint>)(default))), AreEqual(plain.Index(1).Interface(), ((any)c)), AreEqual(plain.Index(1).Interface(), ((any)c.AsRecvOnly())));
}

} // end main_package
