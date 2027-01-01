namespace go;

using fmt = fmt_package;
using os = os_package;
using sort = sort_package;
using syscall = syscall_package;
using time = time_package;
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

internal static partial @string describe(Type t) { return fmt.Sprint(t, "/", t.Protocol()); }

internal static partial void main() {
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

    literalShapes();
}

partial struct pair {
    internal nint a, b;
}

internal static nint Protocol(this pair p) { return p.a + p.b; }

partial struct signals /*map[os.Signal, nint]*/;

internal static map<os.Signal, @string> pkgSignals = new map<os.Signal, @string>{[new syscall_SignalᴠSignal(syscall.SIGINT)] = "interrupt"};

internal static void literalShapes() {
    var local = new map<os.Signal, nint>{[new syscall_SignalᴠSignal(syscall.SIGTERM)] = 15};
    fmt.Println("foreign iface:", local[new syscall_SignalᴠSignal(syscall.SIGTERM)], pkgSignals[new syscall_SignalᴠSignal(syscall.SIGINT)], len(local));

    var defined = new signals(new map<os.Signal, nint>{[new syscall_SignalᴠSignal(syscall.SIGTERM)] = 7, [new syscall_SignalᴠSignal(syscall.SIGINT)] = 2});
    fmt.Println("defined map:", defined[new syscall_SignalᴠSignal(syscall.SIGTERM)], defined[new syscall_SignalᴠSignal(syscall.SIGINT)], len(defined));

    var nested = new map<@string, map<os.Signal, nint>>{["outer"] = new map<os.Signal, nint>{[new syscall_SignalᴠSignal(syscall.SIGTERM)] = 9}};
    fmt.Println("nested:", nested["outer"][new syscall_SignalᴠSignal(syscall.SIGTERM)]);

    os.Signal already = new syscall_SignalᴠSignal(((syscall.Signal)syscall.SIGTERM));
    var same = new map<os.Signal, nint>{[already] = 1};
    fmt.Println("already iface:", same[already], same[new syscall_SignalᴠSignal(syscall.SIGTERM)]);

    var structs = new map<Type, @string>{[new pair(1, 2)] = "pair", [new proto_ICMPTypeᴠType(proto.TypeEcho)] = "echo"};
    fmt.Println("struct key:", structs[new pair(1, 2)], structs[new pair(2, 1)] == "", structs[new proto_ICMPTypeᴠType(proto.TypeEcho)]);

    var moment = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC);
    var stringers = new map<fmt.Stringer, nint>{[new time_TimeᴠStringer(moment)] = 1, [new time_MonthᴠStringer(time.March)] = 3};
    fmt.Println("foreign struct key:", stringers[new time_TimeᴠStringer(moment)], stringers[new time_MonthᴠStringer(((time.Month)3))], len(stringers));
}

} // end main_package
