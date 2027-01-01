namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct MessageInfo {
    internal @string name;
}

partial struct MessageState {
    internal ж<MessageInfo> atomicMessageInfo;
}

public partial struct messageState /*MessageState*/;

public static ж<MessageInfo> LoadMessageInfo(this ж<messageState> Ꮡms) {
    return @unsafe.Pointer.To<MessageInfo>(atomic.LoadPointer(Ꮡms.of(messageState.ᏑatomicMessageInfo)));
}

public static void StoreMessageInfo(this ж<messageState> ms, ж<MessageInfo> mi) {
    ms.Value.atomicMessageInfo = mi;
    global::go.golib.HeaderStore.Commit(ms);
}

partial struct Pointer /*global::go.unsafe_package.Pointer*/;

public static ж<messageState> MessageStateOf(Pointer p) {
    return @unsafe.Pointer.To<messageState>((@unsafe.Pointer)p);
}

partial struct StringValue {
    internal MessageState state;
    public @string Value;
    internal nint count;
}

internal static ж<messageState> protoReflect(ж<StringValue> x) {
    var ms = MessageStateOf(new Pointer(@unsafe.Pointer.FromPinnedBox(x)));

    if (ms.LoadMessageInfo() == nil) {
        ms.StoreMessageInfo(Ꮡ(new MessageInfo(name: "StringValue")));
    }

    return ms;
}

partial struct header {
    internal int32 n;
    internal @string tag;
}

partial struct view /*header*/;

partial struct Δrecord {
    internal header h;
    internal slice<byte> body;
}

internal static void main() {
    var x = Ꮡ(new StringValue(Value: "hello"));
    var ms = protoReflect(x);
    fmt.Println("load", ms.LoadMessageInfo().name, x.state.atomicMessageInfo.name);

    var ms2 = protoReflect(x);
    fmt.Println("same", ms == ms2, ms2.LoadMessageInfo() == x.state.atomicMessageInfo);

    x.state.atomicMessageInfo = Ꮡ(new MessageInfo(name: "replaced"));
    fmt.Println("parent write", ms.LoadMessageInfo().name);

    ms.StoreMessageInfo(Ꮡ(new MessageInfo(name: "stored")));
    fmt.Println("view write", x.state.atomicMessageInfo.name, (~x).Value);

    var r = Ꮡ(new Δrecord(h: new header(n: 7, tag: "t"), body: slice<byte>("b"u8)));
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(r);
    var v = @unsafe.Pointer.To<view>(p);
    v.n++;
    v.tag = "u";
    fmt.Println("view", r.h.n, r.h.tag, v.n, v.tag, (@string)r.body);

    r.h.n = 40;
    fmt.Println("parent", v.n);

    var w = r.Reinterpret<Δrecord, view>();
    fmt.Println("agree", w == v, w.n, w.tag);
}

} // end main_package
