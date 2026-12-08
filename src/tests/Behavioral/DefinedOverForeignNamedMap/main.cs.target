namespace go;

using fmt = fmt_package;
using sort = sort_package;
using lib = DefinedOverForeignNamedMap.lib_package;
using DefinedOverForeignNamedMap;

partial class main_package {

partial struct headers /*global::go.DefinedOverForeignNamedMap.lib_package.Header*/;

partial struct headerView /*headers*/;

partial struct table /*global::go.DefinedOverForeignNamedMap.lib_package.Table*/;

partial struct counts /*map[@string, nint]*/;

partial struct tally /*counts*/;

internal static slice<@string> keys(this headers h) {
    var ks = new slice<@string>(0, len(h));
    foreach (var (k, _) in h) {
        ks = append(ks, k);
    }
    sort.Strings(ks);
    return ks;
}

internal static void main() {
    var @base = new lib.Header(new map<@string, slice<@string>>{});
    @base.Add("a", "1");
    @base.Add("a", "2");
    @base.Add("b", "3");

    var h = (headers)@base;
    h["c"] = ["4"];
    fmt.Println(len(h), len(@base), @base.Get("c"));

    var (v, ok) = h["a", ꟷ];
    fmt.Println(v, ok);
    (_, ok) = h["zz", ꟷ];
    fmt.Println(ok);

    delete(h, "b"u8);
    fmt.Println(len(@base), h.keys());

    var back = (lib.Header)h;
    fmt.Println(back.Get("a"));

    var view = (headerView)h;
    view["d"] = default;
    fmt.Println(len(view), len(h), ((headers)view).keys());

    nint total = 0;
    foreach (var (k, vs) in view) {
        total += len(k) + len(vs);
    }
    fmt.Println(total);

    var m = new headers(2);
    m["x"] = ["y"];
    fmt.Println(len(m), m["x"]);

    headers nilh = default;
    fmt.Println(nilh == nil, len(nilh), nilh["q"]);

    var t = new table(new map<nint, lib.Entry>{[1] = new(N: 10)});
    t[2] = new lib.Entry(N: 20);
    var (e, found) = t[2, ꟷ];
    fmt.Println(len(t), e.N, found, t[3].N);
    delete(t, 1);
    fmt.Println(len((lib.Table)t));

    var c = new tally(new map<@string, nint>{["k"] = 1});
    c["k"]++;
    c["j"] = 5;
    delete(c, "j"u8);
    fmt.Println(len(c), c["k"], (((counts)c))["k"]);
}

} // end main_package
