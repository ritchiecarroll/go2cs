namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

internal static /*<-*/channel<nint> pkgRecv;
internal static void initᴛpkgRecv() { pkgRecv = pkgChan.AsRecvOnly(); }
internal static channel<nint> pkgChan = new channel<nint>(3);

internal static @string kindOf<T>(T v) {
    v = v.ΔCopy();

    switch (((any)(v).OrTypedNilOf()).type()) {
    case nint: {
        return "int";
    }
    case /*<-*/channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        return "recv";
    }}

    return "other";
}

internal static nint asRecv<T>(T v) {
    v = v.ΔCopy();

    var c = ((any)(v).OrTypedNilOf())._ᶜʰ</*<-*/channel<nint>>(GoChanDir.Recv);
    return cap(c);
}

internal static bool isNilRecv<T>(T v) {
    v = v.ΔCopy();

    return AreEqual(((any)(v.ΔCopy()).OrTypedNilOf()), ((any)/*<-*/channel<nint>.RecvOnly)) && new map<any, bool>{[/*<-*/channel<nint>.RecvOnly] = true}[(v).OrTypedNilOf()];
}

internal static T zero<T>() {
    T z = builtin.GoZero<T>();
    return z;
}

partial struct cell<T> {
    internal T v;
}

internal static @string kind⁔<T>(/*this*/ cell<T> c) { return kindOf(c.v); }

internal partial struct generic_st /*dyn*/ {
    public channel<nint> C;
}

internal static void generic() {
    /*<-*/channel<nint> none = /*<-*/channel<nint>.RecvOnly;
    var made = new slice</*<-*/channel<nint>>(1);
    var missing = new map<@string, /*<-*/channel<nint>>{}["x"];

    fmt.Println("nil:", kindOf(none), kindOf</*<-*/channel<nint>>(default), kindOf(zero</*<-*/channel<nint>>()), kindOf(made[0]), kindOf(missing), new cell</*<-*/channel<nint>>().kind());
    fmt.Println("nil assert:", asRecv(none), asRecv(made[0]), isNilRecv(none), isNilRecv(missing), isNilRecv(zero</*<-*/channel<nint>>()));
    fmt.Println("live:", kindOf(pkgRecv), asRecv(pkgRecv), isNilRecv(pkgRecv), AreEqual(((any)pkgRecv.AsRecvOnly()), ((any)pkgChan.AsRecvOnly())), kindOf(pkgChan));

    var elem = reflect.ValueOf(global::go.golib.DeclaredType.Of(made, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Interface();
    var value = reflect.ValueOf(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["n"] = default}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))).MapIndex(reflect.ValueOf("n")).Interface();
    var (_, ok) = elem._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    fmt.Println("reflect:", ok, AreEqual(elem, ((any)none.AsRecvOnly())), AreEqual(value, ((any)none.AsRecvOnly())));

    channel<nint> two = default;
    var st = new generic_st();
    var keys = new map<any, @string>{[two] = "two-way", [none.AsRecvOnly()] = "recv"};
    fmt.Println("two-way:", AreEqual(((any)two), ((any)none.AsRecvOnly())), AreEqual(((any)st.C), ((any)none.AsRecvOnly())), len(keys), keys[two], keys[none.AsRecvOnly()], keys[st.C]);
    fmt.Println("field:", AreEqual(reflect.ValueOf(st).Field(0).Interface(), ((any)none.AsRecvOnly())), AreEqual(reflect.ValueOf(st).Field(0).Interface(), ((any)two)));
}

} // end main_package
