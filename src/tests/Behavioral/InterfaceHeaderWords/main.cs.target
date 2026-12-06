namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static any /*i*/ packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);

    global::go.golib.HeaderStore.Store(Ꮡi.Reinterpret<any, eface>(), new eface(rtype: rtype, data: data));
    return i;
}

partial struct ifaceHeader {
    internal array<any> _ = new(0);
    public @unsafe.Pointer Type;
    public @unsafe.Pointer Data;
}

internal static @unsafe.Pointer typeOf(any tʗp) {
    ref var t = ref heap(tʗp, out var Ꮡt);

    return (Ꮡt.Reinterpret<any, ifaceHeader>()).Value.Type;
}

partial struct value {
    internal @unsafe.Pointer typ;
    internal @unsafe.Pointer ptr;
}

internal static value valueOfIface(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    var p = Ꮡv.Reinterpret<any, ifaceHeader>();
    return new value(typ: p.Type, ptr: p.Data);
}

internal static any /*x*/ getIface(this value v) {
    ref var x = ref heap<any>(out var Ꮡx);

    global::go.golib.HeaderStore.Store(Ꮡx.Reinterpret<any, ifaceHeader>(), new ifaceHeader(Type: v.typ, Data: v.ptr));
    return x;
}

partial struct point {
    public nint X, Y;
}

partial struct info {
    internal @string name;
}

partial struct MessageState {
    internal ж<info> atomicMessageInfo;
}

partial struct messageState /*MessageState*/;

partial struct message {
    internal MessageState state;
    internal int32 sizeCache;
    internal @string name;
}

internal static ж<messageState> messageStateOf(ж<message> m) {
    return m.Reinterpret<message, messageState>();
}

internal static ж<message> message⁔(/*this*/ ж<messageState> Ꮡms) {
    return Ꮡms.Reinterpret<messageState, message>();
}

internal static void main() {
    var p = Ꮡ(new point(1, 2));
    var m = new map<@string, nint>{["a"] = 1};

    foreach (var (_, x) in range(slice<any>([(int32)1, (@string)"s", new point(3, 4), p.OrTypedNil(), m, default]))) {
        var evalᴛ1 = unpackEFace(x);
        var evalᴛ2 = reflect.TypeOf(x);
        var evalᴛ3 = unpackEFace(evalᴛ2);
        var agree = evalᴛ1.rtype == evalᴛ3.data;
        fmt.Printf("%T reflect agrees %v\n"u8, x, agree);
    }

    fmt.Println("typeOf same type", typeOf((int32)1) == typeOf((int32)2));
    fmt.Println("typeOf other type", typeOf((int32)1) == typeOf((int64)1));
    fmt.Println("typeOf pointer vs value", typeOf(p.OrTypedNil()) == typeOf(new point()));
    fmt.Println("typeOf nil", typeOf(default) == nil);

    fmt.Println("round trip int32", AreEqual(valueOfIface((int32)7).getIface(), ((any)(int32)7)));
    fmt.Println("round trip string", AreEqual(valueOfIface("str").getIface(), ((any)(@string)("str"u8))));
    fmt.Println("round trip struct", AreEqual(valueOfIface(new point(5, 6)).getIface(), ((any)new point(5, 6))));
    fmt.Println("round trip pointer", AreEqual(valueOfIface(p.OrTypedNil()).getIface(), ((any)p.OrTypedNil())));
    fmt.Println("round trip map", valueOfIface(m).getIface()._<map<@string, nint>>()["a"]);
    fmt.Println("round trip nil", valueOfIface(default).getIface() == nil);

    var packed = packEFace(unpackEFace(p.OrTypedNil()).rtype, @unsafe.Pointer.FromPinnedBox(p));
    fmt.Println("pack pointer", AreEqual(packed, ((any)p.OrTypedNil())), packed._<ж<point>>().Y);

    var mm = Ꮡ(new message(name: "m"));
    var ms = messageStateOf(mm);
    ms.Value.atomicMessageInfo = Ꮡ(new info("mi"));
    var evalᴛ4 = ms.message();
    var evalᴛ5 = evalᴛ4 == mm;
    var evalᴛ6 = ms.message();
    fmt.Println("message state", mm.state.atomicMessageInfo.name, evalᴛ5, evalᴛ6.name);
}

} // end main_package
