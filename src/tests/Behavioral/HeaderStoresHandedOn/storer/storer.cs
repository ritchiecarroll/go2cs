namespace go.HeaderStoresHandedOn;

using header = go.HeaderStoresHandedOn.header_package;
using @unsafe = unsafe_package;
using go.HeaderStoresHandedOn;

partial class storer_package {

partial struct box {
    internal ж<header.Eface> e;
}

public static void Copy(ж<header.Eface> to, ж<header.Eface> Ꮡfrom) {
    ref var from = ref Ꮡfrom.DerefOrNull();

    global::go.golib.HeaderStore.Store(to, from);
}

public static void Fields(ж<header.Eface> to, ж<header.Eface> Ꮡfrom) {
    ref var from = ref Ꮡfrom.DerefOrNull();

    (to.Rtype, to.Data) = (from.Rtype, from.Data);
    global::go.golib.HeaderStore.Commit(to);
}

public static void OneByOne(ж<header.Eface> to, ж<header.Eface> Ꮡfrom) {
    ref var from = ref Ꮡfrom.DerefOrNull();

    to.Rtype = from.Rtype;
    global::go.golib.HeaderStore.Commit(to);
    to.Data = from.Data;
    global::go.golib.HeaderStore.Commit(to);
}

public static void Data(ж<header.Eface> to, @unsafe.Pointer d) {
    to.Data = d;
    global::go.golib.HeaderStore.Commit(to);
}

public static void Kept(ж<header.Eface> to, ж<header.Eface> Ꮡfrom) {
    ref var from = ref Ꮡfrom.DerefOrNull();

    var b = new box(to);
    global::go.golib.HeaderStore.Store(b.e, from);
}

public static void Clear(ж<header.Eface> to) { global::go.golib.HeaderStore.Store(to, new header.Eface()); }

internal static void set⁔(/*this*/ box b, ж<header.Eface> Ꮡfrom) {
    ref var from = ref Ꮡfrom.DerefOrNull();

    var headerᴛ1 = b.e;
    headerᴛ1.Rtype = from.Rtype;
    global::go.golib.HeaderStore.Commit(headerᴛ1);
    var headerᴛ2 = b.e;
    headerᴛ2.Data = from.Data;
    global::go.golib.HeaderStore.Commit(headerᴛ2);
}

public static void Method(ж<header.Eface> to, ж<header.Eface> from) { new box(to).set(from); }

public static void InClosure(ж<header.Eface> toʗp, ж<header.Eface> from) {
    ref var to = ref heap(toʗp, out var Ꮡto);

    func([GoFunc("InClosure.func1")] () => {
        global::go.golib.HeaderStore.Store(Ꮡto.ValueSlot, from.Value);
    })();
}

public static ж<header.Eface> Moved(ж<header.Eface> to, ж<header.Plain> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.A = default;
    to.Data = p.B;
    global::go.golib.HeaderStore.Commit(to);
    return to;
}

} // end storer_package
