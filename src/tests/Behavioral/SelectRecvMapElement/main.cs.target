namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

partial struct box {
    internal nint n;
}

internal static @string key(@string s) {
    fmt.Println("key evaluated:", s);
    return s;
}

internal static void recvInto<K, V, MM>(MM m, K k, channel<V> c)
    where MM : /* ~map[K]V */ IMap<K, V>, ISupportMake<MM>, new()
{
    k = k.ΔCopy();

    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var mᴛ1): {
        global::go.golib.GoValueAssign.CopyInto(ref m[k, builtin.GoZero<V>], mᴛ1);
        break;
    }}
}

internal static void main() {
    var m = new map<@string, nint>{};
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(5);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var mᴛ1): {
        m["k"] = mᴛ1;
        fmt.Println("map element:", m["k"]);
        break;
    }}

    bool ok = default;
    ch.ᐸꟷ(6);
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out var mᴛ2, out ok): {
        m["v"] = mᴛ2;
        fmt.Println("map element, ok:", m["v"], ok);
        break;
    }}

    close(ch);
    var chᴛ3 = ch;
    switch (select(ᐸꟷ(chᴛ3, ꓸꓸꓸ))) {
    case 0 when chᴛ3.ꟷᐳ(out var mᴛ3, out ok): {
        m["closed"] = mᴛ3;
        fmt.Println("closed channel:", m["closed"], ok, len(m));
        break;
    }}

    var ready = new channel<nint>(1);
    var idle = new channel<nint>(0);
    ready.ᐸꟷ(7);
    var readyᴛ1 = ready;
    var idleᴛ1 = idle;
    switch (select(ᐸꟷ(readyᴛ1, ꓸꓸꓸ), ᐸꟷ(idleᴛ1, ꓸꓸꓸ))) {
    case 0 when readyᴛ1.ꟷᐳ(out var mᴛ4): {
        m[key("chosen")] = mᴛ4;
        break;
    }
    case 1 when idleᴛ1.ꟷᐳ(out var mᴛ5): {
        m[key("not chosen")] = mᴛ5;
        break;
    }}
    fmt.Println("chosen:", m["chosen"]);

    var strs = new map<nint, @string>{};
    var sc = new channel<@string>(1);
    sc.ᐸꟷ("s");
    var scᴛ1 = sc;
    switch (select(ᐸꟷ(scᴛ1, ꓸꓸꓸ))) {
    case 0 when scᴛ1.ꟷᐳ(out var strsᴛ1): {
        strs[1] = strsᴛ1;
        break;
    }}
    var b = new box();
    var arr = slice<nint>([0, 0]);
    var p = @new<nint>();
    var nc = new channel<nint>(3);
    nc.ᐸꟷ(1);
    nc.ᐸꟷ(2);
    nc.ᐸꟷ(3);
    for (nint i = 0; i < 3; i++) {
        var ncᴛ1 = nc;
        var idleᴛ2 = idle;
        var idleᴛ3 = idle;
        switch (select(ᐸꟷ(ncᴛ1, ꓸꓸꓸ), ᐸꟷ(idleᴛ2, ꓸꓸꓸ), ᐸꟷ(idleᴛ3, ꓸꓸꓸ))) {
        case 0 when ncᴛ1.ꟷᐳ(out b.n): {
            break;
        }
        case 1 when idleᴛ2.ꟷᐳ(out arr[1]): {
            break;
        }
        case 2 when idleᴛ3.ꟷᐳ(out p.Value): {
            break;
        }}
    }
    fmt.Println("other targets:", strs[1], b.n, arr, p.Value);

    var arrs = GoReflect.WithMapElemDims(new map<nint, array<nint>>{}, 2);
    var ac = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    ac.ᐸꟷ(array<nint>([8, 9]));
    var acᴛ1 = ac;
    switch (select(ᐸꟷ(acᴛ1, ꓸꓸꓸ))) {
    case 0 when acᴛ1.ꟷᐳ(out var arrsᴛ1): {
        arrs[1] = arrsᴛ1;
        break;
    }}
    fmt.Println("map of arrays:", arrs[1, () => new array<nint>(2)], len(arrs));

    var gm = new map<@string, nint>{};
    var gc = new channel<nint>(1);
    gc.ᐸꟷ(10);
    recvInto(gm, (@string)"g", gc);
    fmt.Println("type parameter map:", gm["g"]);

    var keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        keys = append(keys, k);
    }
    sort.Strings(keys);
    fmt.Println("keys:", keys);
}

} // end main_package
