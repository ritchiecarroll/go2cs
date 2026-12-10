namespace go;

using fmt = fmt_package;
using sort = sort_package;
using proto = IfaceMapKeyCrossPackage.proto_package;
using IfaceMapKeyCrossPackage;

partial class main_package {

partial interface Type {
    nint Protocol();
}

partial struct local /*num:nint*/;

internal static nint Protocol(this local _) { return 2; }

partial struct lptr {
    internal nint n;
}

internal static nint Protocol(this ref lptr p) { return 3; }

internal static ж<lptr> lp = Ꮡ(new lptr(n: 7));

[GoLazy] partial class lazyᴛnames { internal static map<Type, @string> names = new map<Type, @string>{
    [new proto_ICMPTypeᴠType(proto.TypeEcho)] = "echo",
    [new proto_ICMPTypeᴠType(proto.TypeEchoReply)] = "echo reply",
    [((local)3)] = "local",
    [new lptrжType(lp)] = "local pointer"
}; }

internal static map<@string, Type> byName = new map<@string, Type>{["echo"] = new proto_ICMPTypeᴠType(proto.TypeEcho), ["local"] = ((local)4)
};

internal static slice<Type> ordered = [new proto_ICMPTypeᴠType(proto.TypeEchoReply), new proto_ICMPTypeᴠType(proto.TypeEcho), ((local)5)];

partial struct message {
    public Type Type;
    public nint Code;
}

internal static @string describe(Type t) { return fmt.Sprint(t, "/", t.Protocol()); }

internal static void main() {
    fmt.Println("key:", names[new proto_ICMPTypeᴠType(((proto.ICMPType)8))], names[new proto_ICMPTypeᴠType(proto.TypeEchoReply)], names[((local)3)], len(names));
    var (_, missing) = names[new proto_ICMPTypeᴠType(((proto.ICMPType)9)), ꟷ];
    fmt.Println("missing:", missing);
    fmt.Println("pointer key:", names[new lptrжType(lp)], names[new lptrжType(Ꮡ(new lptr(n: 7)))] == "");

    var keys = new slice<@string>(0, len(names));
    foreach (var (k, v) in names) {
        keys = append(keys, fmt.Sprint(k.Protocol(), ":", v));
    }
    sort.Strings(keys);
    fmt.Println("keys:", keys);

    var evalᴛ1 = byName["echo"].Protocol();
    var evalᴛ2 = byName["local"].Protocol();
    fmt.Println("value:", byName["echo"], evalᴛ1, evalᴛ2);
    foreach (var (i, tΔ1) in range(ordered)) {
        fmt.Println("slice:", i, tΔ1.Protocol());
    }

    var m = new message(Type: new proto_ICMPTypeᴠType(proto.TypeEcho), Code: 0);
    fmt.Println("field:", m.Type, m.Type.Protocol());

    Type t = new proto_ICMPTypeᴠType(((proto.ICMPType)0));
    fmt.Println("assign:", t, AreEqual(t, ((Type)new proto_ICMPTypeᴠType(proto.TypeEchoReply))));
    fmt.Println("arg:", describe(new proto_ICMPTypeᴠType(proto.TypeEcho)), describe((local)6));
}

} // end main_package
