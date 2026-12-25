namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct watcher {
    internal @string name;
    internal /*<-*/channel<EmptyStruct> done = /*<-*/channel<EmptyStruct>.RecvOnly;
}

partial struct sender {
    /*embed*/ internal watcher watcher;
    internal channel/*<-*/<@string> @out = channel/*<-*/<@string>.SendOnly;
    internal slice</*<-*/channel<nint>> all;
}

partial struct done /*<-chan EmptyStruct*/;

partial struct defined {
    internal done d;
    internal nint n;
}

partial struct nested {
    internal channel</*<-*/channel<nint>> c = channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    internal map<@string, channel/*<-*/<nint>> m;
    internal array</*<-*/channel<nint>> a = new(2);
}

partial struct holder<T> {
    internal T v;
}

internal static watcher made() { return new watcher(); }

internal static watcher /*w*/ namedResult() {
    watcher w = default;

    return w;
}

internal static watcher /*w*/ namedSet() {
    watcher w = default;

    w.name = "a";
    return w;
}

internal static bool sameZero<T>(T zʗp) {
    ref var z = ref heap(zʗp.ΔCopy(), out var Ꮡz);

    return reflect.DeepEqual(Ꮡz, @new<T>());
}

internal partial struct channels_x /*dyn*/ {
    internal channel<nint> c;
}

internal partial struct channels_y /*dyn*/ {
    internal /*<-*/channel<nint> c = /*<-*/channel<nint>.RecvOnly;
}

internal static void channels() {
    ref var w = ref heap(new watcher(), out var Ꮡw);
    var evalᴛ1 = new watcher();
    var evalᴛ2 = reflect.DeepEqual(w, evalᴛ1);
    var evalᴛ3 = reflect.DeepEqual(Ꮡw, @new<watcher>());
    var evalᴛ4 = made();
    var evalᴛ5 = reflect.DeepEqual(w, evalᴛ4);
    var evalᴛ6 = namedResult();
    fmt.Println(evalᴛ2, evalᴛ3, evalᴛ5, reflect.DeepEqual(w, evalᴛ6));
    fmt.Println(reflect.DeepEqual(namedResult(), new watcher()), reflect.DeepEqual(namedSet(), new watcher(name: "a")), reflect.DeepEqual(namedSet(), new watcher()));
    w.name = "x";
    fmt.Println(reflect.DeepEqual(w, new watcher(name: "x")), reflect.DeepEqual(append(slice<watcher>([]), w), slice<watcher>([new(name: "x")])));
    fmt.Println(reflect.DeepEqual(new map<nint, watcher>{}[1], new watcher()), reflect.DeepEqual(new slice<watcher>(2), slice<watcher>([new(), new()])));
    fmt.Println(reflect.DeepEqual(reflect.Zero(reflect.TypeOf(w)).Interface(), new watcher()), reflect.DeepEqual(reflect.New(reflect.TypeOf(w)).Interface(), Ꮡ(new watcher())));

    sender s = new(nil);
    fmt.Println(reflect.DeepEqual(s, new sender()), reflect.DeepEqual(s, new sender(all: [])), reflect.DeepEqual(s.watcher, new watcher()));
    ref var d = ref heap(new defined(), out var Ꮡd);
    fmt.Println(reflect.DeepEqual(d, new defined()), reflect.DeepEqual(Ꮡd, Ꮡ(new defined(n: 1))));
    nested n = new();
    fmt.Println(reflect.DeepEqual(n.ΔClone(), new nested()), reflect.DeepEqual(new nested(m: new map<@string, channel/*<-*/<nint>>{["a"] = default}), new nested(m: new map<@string, channel/*<-*/<nint>>{["a"] = default})));
    /*<-*/channel<nint> r = /*<-*/channel<nint>.RecvOnly;
    fmt.Println(reflect.DeepEqual(new map<nint, /*<-*/channel<nint>>{[1] = default}, new map<nint, /*<-*/channel<nint>>{[1] = r}), reflect.DeepEqual(slice</*<-*/channel<nint>>([default]), slice</*<-*/channel<nint>>([r])), reflect.DeepEqual(new /*<-*/channel<nint>[]{}.array(1), array</*<-*/channel<nint>>([r])));
    fmt.Println(reflect.DeepEqual(new holder</*<-*/channel<nint>>(), new holder</*<-*/channel<nint>>(v: r)), reflect.DeepEqual(new holder<watcher>(), new holder<watcher>(v: new watcher())));
    fmt.Println(sameZero(w), sameZero(new watcher()), sameZero(s), sameZero(n), sameZero(d));

    var (c, e) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
    fmt.Println(reflect.DeepEqual(new watcher(done: c.AsRecvOnly()), new watcher(done: c.AsRecvOnly())), reflect.DeepEqual(new watcher(done: c.AsRecvOnly()), new watcher(done: e.AsRecvOnly())), reflect.DeepEqual(new watcher(done: c.AsRecvOnly()), new watcher()));
    w = new watcher();
    w.done = c.AsRecvOnly();
    fmt.Println(reflect.DeepEqual(w, new watcher(done: c.AsRecvOnly())), reflect.DeepEqual(Ꮡw, Ꮡ(new watcher(done: e.AsRecvOnly()))), reflect.DeepEqual(new defined(d: c), new defined(d: c)));

    fmt.Println(reflect.DeepEqual(c, c.AsRecvOnly()), reflect.DeepEqual(c.AsRecvOnly(), c.AsRecvOnly()), reflect.DeepEqual((channel<nint>)(default), r.AsRecvOnly()));
    fmt.Println(reflect.DeepEqual(new channels_x(), new channels_y()), reflect.DeepEqual(slice<any>([c]), slice<any>([c.AsRecvOnly()])));
}

} // end main_package
