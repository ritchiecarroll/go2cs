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

internal static void main() {
    var m = new map<@string, nint>{};
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(5);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out m["k"]): {
        fmt.Println("map element:", m["k"]);
        break;
    }}

    bool ok = default;
    ch.ᐸꟷ(6);
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out m["v"], out ok): {
        fmt.Println("map element, ok:", m["v"], ok);
        break;
    }}

    close(ch);
    var chᴛ3 = ch;
    switch (select(ᐸꟷ(chᴛ3, ꓸꓸꓸ))) {
    case 0 when chᴛ3.ꟷᐳ(out m["closed"], out ok): {
        fmt.Println("closed channel:", m["closed"], ok, len(m));
        break;
    }}

    var ready = new channel<nint>(1);
    var idle = new channel<nint>(0);
    ready.ᐸꟷ(7);
    var readyᴛ1 = ready;
    var idleᴛ1 = idle;
    switch (select(ᐸꟷ(readyᴛ1, ꓸꓸꓸ), ᐸꟷ(idleᴛ1, ꓸꓸꓸ))) {
    case 0 when readyᴛ1.ꟷᐳ(out m[key("chosen")]): {
        break;
    }
    case 1 when idleᴛ1.ꟷᐳ(out m[key("not chosen")]): {
        break;
    }}
    fmt.Println("chosen:", m["chosen"]);

    var strs = new map<nint, @string>{};
    var sc = new channel<@string>(1);
    sc.ᐸꟷ("s");
    var scᴛ1 = sc;
    switch (select(ᐸꟷ(scᴛ1, ꓸꓸꓸ))) {
    case 0 when scᴛ1.ꟷᐳ(out strs[1]): {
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

    var keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        keys = append(keys, k);
    }
    sort.Strings(keys);
    fmt.Println("keys:", keys);
}

} // end main_package
