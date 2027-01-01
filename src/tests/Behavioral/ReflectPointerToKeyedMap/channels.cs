namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct done /*<-chan EmptyStruct*/;

partial struct feed /*chan<- slice<nint>*/;

partial struct of<T> /*<-chan T*/;

[GoType("chan channel/*<-*/<nint>")] [GoChanDir(GoChanDir.Recv, GoChanDir.Send)] partial struct relay;

partial struct behind /*ж<done>*/;

partial struct lists /*[]feed*/;

internal static partial void reached<T>(@string label, T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var (t, p) = (reflect.TypeOf((v.ΔCopy()).OrTypedNilOf()), reflect.TypeOf((ж<T>)nil));
    fmt.Println(label, AreEqual(reflect.PointerTo(t), p), AreEqual(reflect.New(t).Type(), p), AreEqual(reflect.TypeOf(Ꮡv), p), AreEqual(p.Elem(), t),
        AreEqual(reflect.SliceOf(t), reflect.TypeOf(slice<T>(default))), AreEqual(reflect.SliceOf(t), reflect.TypeOf(slice<T>([v.ΔCopy()]))),
        AreEqual(reflect.ChanOf(reflect.RecvDir, t).Elem(), t), AreEqual(reflect.PointerTo(reflect.PointerTo(t)), reflect.TypeOf((ж<ж<T>>)nil)), p);
}

internal static partial void pointers() {
    reached("done", (done)default);
    reached("done made", (done)new channel<EmptyStruct>(0));
    reached("feed", (feed)new channel<slice<nint>>(1));
    reached("of", (of<nint>)default);
    reached("relay", (relay)default);
    reached("behind", (behind)nil);
    reached("lists", new lists(new feed[]{default}.slice()));

    var known = new map<reflect.Type, @string>{[reflect.TypeOf((ж<done>)nil)] = "done", [reflect.TypeOf((ж<feed>)nil)] = "feed"};
    var evalᴛ1 = reflect.TypeOf((done)default);
    var evalᴛ2 = reflect.New(evalᴛ1);
    var evalᴛ3 = evalᴛ2.Type();
    var evalᴛ4 = reflect.TypeOf((feed)default);
    var evalᴛ5 = reflect.PointerTo(evalᴛ4);
    fmt.Println(known[evalᴛ3], known[evalᴛ5]);

    fmt.Println(reflect.PointerTo(reflect.TypeOf((done)default)).Elem().ChanDir(), reflect.TypeOf((ж<relay>)nil).Elem().Elem().ChanDir(),
        reflect.SliceOf(reflect.TypeOf((feed)default)).Elem().ChanDir(), reflect.TypeOf(global::go.golib.DeclaredType.Of(ж</*<-*/channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv)), typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Elem());
}

} // end main_package
