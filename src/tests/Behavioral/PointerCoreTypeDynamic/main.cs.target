namespace go;

using fmt = fmt_package;
using marsh = PointerCoreTypeDynamic.marsh_package;
using PointerCoreTypeDynamic;

partial class main_package {

partial struct user {
    internal @string name;
    internal nint seen;
}

internal static error Marshal(this ж<user> Ꮡu, ж<marsh.Encoder> Ꮡenc) {
    ref var u = ref Ꮡu.DerefOrNull();
    ref var enc = ref Ꮡenc.DerefOrNull();

    if (Ꮡu == nil) {
        enc.Add("nil user");
        return default;
    }
    u.seen++;
    enc.Add("user "u8 + u.name);
    return default;
}

internal static partial void main() {
    var users = slice<user>([new(name: "a"), new(name: "b"), new(name: "c")]);

    ref var enc = ref heap(new marsh.Encoder(), out var Ꮡenc);
    var am = marsh.Values<user>(users);
    fmt.Println(am.MarshalArray(Ꮡenc), enc.Lines());

    fmt.Println(users[0].seen, users[1].seen, users[2].seen);

    var (first, last, nilM, anyV) = marsh.Inspect<user>(users);
    ref var enc2 = ref heap(new marsh.Encoder(), out var Ꮡenc2);
    fmt.Println(first.Marshal(Ꮡenc2), last.Marshal(Ꮡenc2), enc2.Lines());
    fmt.Println(nilM != nil, nilM.Marshal(Ꮡenc2), enc2.Lines()[2]);
    var (u, ok) = anyV._<ж<user>>(ᐧ);
    fmt.Println(ok, u.name, u.seen, users[0].seen);

    marsh.Holder<ж<user>, user> h = default;
    fmt.Println(h.IsNil(), h.Set(Ꮡ(users, 1)).IsNil(), h.Set(nil).IsNil());
}

} // end main_package
