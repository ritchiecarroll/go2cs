global using Own = go.EmptyStruct;

namespace go;

using fmt = fmt_package;
using lib = ExportedEmptyStructAlias.lib_package;
using ExportedEmptyStructAlias;

partial class main_package {

partial struct gate {
    internal channel<libꓸNone> done;
    internal map<nint, libꓸNone> seen;
    internal libꓸNone last;
}

internal static libꓸNone /*out*/ close⁔(/*this*/ ref gate g, libꓸNone v) {
    libꓸNone @out = default;

    g.last = v;
    close(g.done);
    return @out;
}

internal static nint each<T>(params variadic<T> itemsʗp) {
    var items = itemsʗp.sslice();

    return len(items);
}

internal static @string kind(any v) {
    switch (v.type()) {
    case libꓸNone: {
        return "none";
    }
    case lib.Empty: {
        return "empty";
    }}

    return "other";
}

internal static void main() {
    var s = lib.New("a", "b");
    s["c"] = new libꓸNone();
    s["d"] = new EmptyStruct();
    s["e"] = new Own();
    var (_, ok) = ((any)new libꓸNone())._<EmptyStruct>(ᐧ);
    fmt.Println(len(s), ok, kind(new EmptyStruct()), kind(new Own()), kind(new lib.Empty()), kind((nint)1));

    var g = Ꮡ(new gate(done: new channel<libꓸNone>(0), seen: new map<nint, libꓸNone>{[1] = new()}));
    g.close(new libꓸNone());
    var (v, open) = ᐸꟷ(g.done, ꟷ);
    fmt.Println(v, open, g.last == new libꓸNone(), len(g.seen), each(new libꓸNone(), new EmptyStruct()), each<libꓸNone>());
    fmt.Printf("%T %T %v\n"u8, s, g.done, slice<libꓸNone>([new(), new()]));

    ж<libꓸNone> p = default;
    fmt.Println(p == nil, @new<libꓸNone>() != nil);
}

} // end main_package
