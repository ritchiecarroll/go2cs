global using ParseError = go.net_package.ParseError;
global using PathError = go.io.fs_package.PathError;
global using IP = go.net_package.IP;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using fs = io.fs_package;
using Δnet = net_package;
using io;

partial class main_package {

partial struct named {
    internal @string @in;
    internal error err;
}

internal static partial @string report(error err) { return err.Error(); }

internal partial struct main_elided /*dyn*/ {
    internal @string @in;
    internal error err;
}

internal partial struct main_ptrs /*dyn*/ {
    internal error err;
}

internal partial struct main_addrs /*dyn*/ {
    internal @string host;
    internal fmt.Stringer addr;
}

internal static void main() {
    var elided = slice<main_elided>([
        new("a", new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "IP address", Text: "a")))),
        new("b", default)
    ]);
    var keyed = slice<main_elided>([
        new(@in: "c", err: new fs.PathErrorжerror(Ꮡ(new PathError(Op: "open", Path: "c", Err: fs.ErrNotExist))))
    ]);
    var ptrs = slice<ж<main_ptrs>>([Ꮡ(new main_ptrs(new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "CIDR", Text: "d")))))]);
    var typed = new named("e", new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "MAC", Text: "e"))));
    var typedKeyed = new named(err: new fs.PathErrorжerror(Ꮡ(new PathError(Op: "stat", Path: "f", Err: fs.ErrExist))));
    var m = new map<@string, error>{["g"] = new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "host", Text: "g")))};
    error direct = new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "port", Text: "h")));
    var addrs = slice<main_addrs>([new("lo", new net_IPᴠStringer(new IP(new byte[]{127, 0, 0, 1}.slice())))]);

    fmt.Println(elided[0].err, elided[1].err == nil, keyed[0].err, (~ptrs[0]).err);
    var evalᴛ1 = Ꮡ(new PathError(Op: "read", Path: "i", Err: fs.ErrClosed));
    var evalᴛ2 = report(new fs.PathErrorжerror(evalᴛ1));
    fmt.Println(typed.err, typedKeyed.err, m["g"], direct, evalᴛ2);

    ref var pe = ref heap<ж<Δnet.ParseError>>(out var Ꮡpe);
    var evalᴛ3 = fmt.Sprintf("%T"u8, typed.err);
    var evalᴛ4 = errors.As((~ptrs[0]).err, Ꮡpe);
    fmt.Println(elided[0].@in, typed.@in, evalᴛ3, evalᴛ4, pe.Text);
    var evalᴛ5 = fmt.Sprintf("%T"u8, addrs[0].addr);
    fmt.Println(addrs[0].host, addrs[0].addr, evalᴛ5);
}

} // end main_package
