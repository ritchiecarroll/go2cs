namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct closeWaiter /*chan EmptyStruct*/;

internal static void Init(this ref closeWaiter cw) {
    cw = new closeWaiter(0);
}

internal static void Close(this closeWaiter cw) {
    close<EmptyStruct>(cw);
}

internal static void Wait(this closeWaiter cw) {
    ᐸꟷ<EmptyStruct>(cw);
}

partial struct intQueue /*chan nint*/;

internal static partial void main() {
    closeWaiter cw = default;
    cw.Init();
    cw.Close();
    cw.Wait();
    fmt.Println("waited");

    var q = new intQueue(3);
    q.ᐸꟷ(10);
    q.ᐸꟷ(20);
    fmt.Println(len(q), cap(q));

    nint v = ᐸꟷ<nint>(q);
    fmt.Println(v);

    (v, var ok) = ᐸꟷ<nint>(q, ꟷ);
    fmt.Println(v, ok);

    close<nint>(q);
    (v, ok) = ᐸꟷ<nint>(q, ꟷ);
    fmt.Println(v, ok);

    var drain = new intQueue(2);
    drain.ᐸꟷ(7);
    drain.ᐸꟷ(8);
    close<nint>(drain);
    nint sum = 0;
    foreach (var x in drain) {
        sum += x;
    }
    fmt.Println(sum);

    var sel = new intQueue(1);
    sel.ᐸꟷ(42);
    var selᴛ1 = sel;
    switch (select(ᐸꟷ<nint>(selᴛ1, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out var y): {
        fmt.Println(y);
        break;
    }}

    var pipe = new intQueue(0);
    fmt.Println(len(pipe), cap(pipe));
    var pipeʗ1 = pipe;
    goǃ([GoFunc("main.func1")] () => {
        pipeʗ1.ᐸꟷ(77);
    });
    fmt.Println(ᐸꟷ<nint>(pipe));

    directionalKeys();
}

[GoType("map[/*<-*/channel<EmptyStruct>, EmptyStruct]")] partial struct watchSet;
[GoType("map[channel/*<-*/<nint>, Func<nint, nint, (nint, error)>]")] partial struct sendSet;

internal static void add(this watchSet w, /*<-*/channel<EmptyStruct> c) {
    if (w != nil) {
        w[c] = new EmptyStruct();
    }
}

internal static partial void directionalKeys() {
    var w = new watchSet(new map</*<-*/channel<EmptyStruct>, EmptyStruct>{});
    var c = new channel<EmptyStruct>(0);
    w.add(c.AsRecvOnly());
    w.add(c.AsRecvOnly());
    var (_, ok) = w[c, ꟷ];
    fmt.Println(len(w), ok);

    var d = new channel<nint>(1);
    foreach (var (k, f) in (new sendSet(new map<channel/*<-*/<nint>, Func<nint, nint, (nint, error)>>{[d.AsSendOnly()] = [GoFunc("directionalKeys.func1")] (nint a, nint b) => (a * b, default)}))) {
        var (n, err) = f(3, 4);
        k.ᐸꟷ(n);
        fmt.Println(ᐸꟷ(d), err);
    }
}

} // end main_package
