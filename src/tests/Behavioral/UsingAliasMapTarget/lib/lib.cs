global using PackageName = go.@string;
global using Symbol = go.@string;
global using References = go.map<go.UsingAliasMapTarget.lib_package.PackageName, go.map<go.UsingAliasMapTarget.lib_package.Symbol, bool>>;
global using Hdrs = go.map<go.UsingAliasMapTarget.lib_package.PackageName, go.slice<go.UsingAliasMapTarget.lib_package.Header>>;
global using Ptrs = go.map<go.UsingAliasMapTarget.lib_package.Symbol, go.ж<go.UsingAliasMapTarget.lib_package.Header>>;
global using Pairs = go.map<go.UsingAliasMapTarget.lib_package.PackageName, go.array<go.UsingAliasMapTarget.lib_package.Symbol>>;
global using Chans = go.map<go.UsingAliasMapTarget.lib_package.Symbol, go.channel<go.UsingAliasMapTarget.lib_package.PackageName>>;
global using Boxes = go.map<go.@string, go.UsingAliasMapTarget.lib_package.Box<go.UsingAliasMapTarget.lib_package.PackageName>>;
global using Stringers = go.map<go.@string, go.fmt.Stringer>;
global using Headers = go.http.Header;
global using Modes = go.fs.FileMode;
global using Tables = go.slice<go.map<go.UsingAliasMapTarget.lib_package.PackageName, nint>>;

namespace go.UsingAliasMapTarget;

using fmt = fmt_package;
using fs = io.fs_package;
using http = net.http_package;
using io;
using net;

partial class lib_package {

partial struct Box<T> {
    public T V;
}

partial struct Header {
    public nint N;
}

public static nint Count(References r) {
    nint n = 0;
    foreach (var (_, syms) in r) {
        n += len(syms);
    }
    return n;
}

partial struct name /*@string*/;

internal static @string String⁔(/*this*/ name n) { return "name:"u8 + ((@string)n); }

public static @string Describe() {
    var h = new Hdrs{["a"] = [new(N: 1), new(N: 2)]};
    var p = new Ptrs{["b"] = Ꮡ(new Header(N: 3))};
    var q = new Pairs{["c"] = array<Symbol>(["x", "y"])};
    var c = new Chans{["d"] = new channel<PackageName>(1)};
    c["d"].ᐸꟷ("e");
    var b = new Boxes{["f"] = new(V: "g")};
    var s = new Stringers{["h"] = ((name)(@string)"i")};
    var w = new Headers{["j"] = new http.Header(new map<@string, slice<@string>>{["K"] = ["l"]})};
    var m = new Modes{["m"] = fs.ModeDir};
    var t = slice<map<PackageName, nint>>([new map<PackageName, nint>{["n"] = 4}]);
    var evalᴛ1 = len(h["a"]);
    var evalᴛ2 = ᐸꟷ(c["d"]);
    var evalᴛ3 = w["j"].Get("K");
    var evalᴛ4 = m["m"].IsDir();
    return fmt.Sprint(evalᴛ1, p["b"].N, q["c", () => new array<Symbol>(2)][1], evalᴛ2, b["f"].V, s["h"], evalᴛ3, evalᴛ4, t[0]["n"]);
}

} // end lib_package
