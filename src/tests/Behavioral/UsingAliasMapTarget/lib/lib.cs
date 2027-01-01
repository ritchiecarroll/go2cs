global using PackageName = go.@string;
global using Symbol = go.@string;
global using References = go.map<go.@string, go.map<go.@string, bool>>;
global using Hdrs = go.map<go.@string, go.slice<go.UsingAliasMapTarget.lib_package.Header>>;
global using Ptrs = go.map<go.@string, go.ж<go.UsingAliasMapTarget.lib_package.Header>>;
global using Pairs = go.map<go.@string, go.array<go.@string>>;
global using Chans = go.map<go.@string, go.channel<go.@string>>;
global using Boxes = go.map<go.@string, go.UsingAliasMapTarget.lib_package.Box<go.@string>>;
global using Stringers = go.map<go.@string, go.fmt_package.Stringer>;
global using Headers = go.map<go.@string, go.net.http_package.Header>;
global using Modes = go.map<go.@string, go.io.fs_package.FileMode>;
global using Tables = go.slice<go.map<go.@string, nint>>;
global using Visitors = go.map<go.@string, System.Func<go.@string, nint>>;
global using Variadics = go.slice<go.Funcꓸꓸꓸ<go.@string, go.@string, (nint n, go.error err)>>;
global using Value = object;
global using Source = go.io_package.Reader;
global using Values = go.slice<object>;
global using ByName = go.map<go.@string, object>;
global using Same = go.UsingAliasMapTarget.lib_package.Pair<object, object>;
global using Mixed = go.UsingAliasMapTarget.lib_package.Pair<go.slice<object>, go.map<nint, go.io_package.Reader>>;
global using Reads = System.Func<object, go.io_package.Reader>;
global using Queue = go.channel<object>;
global using Held = go.ж<go.UsingAliasMapTarget.lib_package.Pair<object, go.io_package.Reader>>;

namespace go.UsingAliasMapTarget;

using fmt = fmt_package;
using io = io_package;
using fs = go.io.fs_package;
using http = net.http_package;
using strings = strings_package;
using go.io;
using net;
using ꓸꓸꓸSymbol = variadic<Symbol>;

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

public static partial nint Visit() {
    var v = new Visitors{["a"] = [GoFunc("Visit.func1")] (PackageName p) => len(p)};
    var w = new Funcꓸꓸꓸ<@string, Symbol, (nint n, error err)>[]{[GoFunc("Visit.func2")] (@string s, params ꓸꓸꓸSymbol symsʗp) => {
        var syms = symsʗp.sslice();
        return (len(s) + len(syms), default);
    }}.slice();
    var (n, _) = w[0]("ab", "c", "d");
    return v["a"]("abc") + n;
}

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

internal static Pair<V, K> Swapped⁔<K, V>(/*this*/ Pair<K, V> p) { return new Pair<V, K>(p.Val.ΔCopy(), p.Key.ΔCopy()); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object sentˢ = (@string)"sent"u8;
private static readonly object heldˢ = (@string)"held"u8;
private static readonly object twoˢ = (@string)"two"u8;

public static partial @string Nested() {
    Reads read = [GoFunc("Nested.func1")] (Value v) => new strings_ReaderжReader(strings.NewReader(fmt.Sprint(v)));
    var (text, _) = io.ReadAll(read((nint)42));
    var queue = new Queue(1);
    queue.ᐸꟷ(sentˢ);
    var mixed = new Mixed([(nint)1, default], new map<nint, Source>{[2] = read((@string)"q")});
    var held = Ꮡ(new Pair<Value, Source>((@string)"h", read(heldˢ)));
    var (more, _) = io.ReadAll(held.Val);
    var evalᴛ1 = new Same((nint)1, (@string)"x").Swapped();
    var evalᴛ2 = ᐸꟷ(queue);
    return fmt.Sprint(global::go.golib.DeclaredType.Of(slice<Value>([(nint)1, twoˢ]), typeof(slice<Valueᴅ>)), global::go.golib.DeclaredType.Of(new ByName{["a"] = 1.5D}, typeof(map<Symbol, Valueᴅ>)), evalᴛ1, (@string)text, evalᴛ2, len(mixed.Key), len(mixed.Val), held.Key, (@string)more);
}

} // end lib_package
