namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static void places() {
    maps();
    ranges();
    compares();
    switches();
    concats();
    copies();
}

internal static bool yes⁔(/*this*/ ref reader r) {
    r.buf[0] = (byte)'X';
    return true;
}

internal static bool two(bool a, nint _) { return a; }
internal static bool owt(nint _, bool a) { return a; }

internal partial struct maps_key /*dyn*/ {
    internal @string s;
    internal nint n;
}

internal static void maps() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var m = new map<@string, nint>{["fig"] = 1, ["Xig"] = 2};
    fmt.Println("map lookup", m[builtin.tmpstring(r.buf)], m[builtin.tmpstring(r.buf)] + r.zero());
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var (v, ok) = m[builtin.tmpstring(r.buf), ꟷ];
    r.next();
    fmt.Println("map ok", v, ok);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var n = new map<@string, nint>{};
    n[((@string)r.buf)] = 5;
    r.next();
    fmt.Println("map store", n["fig"], n["Xig"]);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ1 = r.zero();
    n[((@string)r.buf)] += 1 + evalᴛ1;
    fmt.Println("map op", n["fig"], n["Xig"]);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var k = new map<maps_key, nint>{[new("fig", 1)] = 7};
    fmt.Println("map struct key", k[new maps_key((@string)r.buf, 1)]);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var l = slice<@string>([(@string)r.buf]);
    var a = array<@string>([(@string)r.buf]);
    var e = (any)((@string)r.buf);
    var t = new maps_key((@string)r.buf, 2);
    r.next();
    fmt.Println("kept", l, a.Clone(), e, t, l[0] == "fig", a[0] == "fig", AreEqual(e, (@string)("fig")));
}

internal static void ranges() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    r.buf = slice<byte>("aéz"u8);
    var b = r.buf;
    foreach (var (i, c) in ((@string)b)) {
        b[len(b) - 1] = (byte)'Y';
        fmt.Print(i, (@string)c, " ");
    }
    fmt.Println();
    b = slice<byte>("abc"u8);
    foreach (var (i, _) in ((@string)b)) {
        b[2] = 0xff;
        fmt.Print(i, " ");
    }
    foreach (var (i, c) in range(slice<byte>((@string)b))) {
        b[1] = (byte)'Q';
        fmt.Print(i, c, " ");
    }
    @string s = "abc";
    foreach (var (i, c) in range(slice<byte>(s))) {
        fmt.Print(i, c, " ");
    }
    fmt.Println();
}

internal static void compares() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("cmp then call", ((sstring)r.buf) == "fig"u8, r.zero());
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("call then cmp", r.zero(), ((sstring)r.buf) == "fig"u8);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ1 = r.zero();
    fmt.Println("two", two(((sstring)r.buf) == "fig"u8, evalᴛ1));
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("owt", owt(r.zero(), ((sstring)r.buf) == "fig"u8));
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("and", ((sstring)r.buf) == "fig"u8 && r.yes() && ((sstring)r.buf) == "Xig"u8);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ2 = r.changed();
    fmt.Println("operand", ((@string)r.buf) == evalᴛ2);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("operand left", r.changed() == ((@string)r.buf));
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var c = slice<byte>("fig"u8);
    var evalᴛ3 = r.zero();
    fmt.Println("operand conv", ((sstring)r.buf) == ((sstring)(c.slice(evalᴛ3))));
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    fmt.Println("operand conv left", ((sstring)(c.slice(r.zero()))) == ((sstring)r.buf));
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ4 = r.zero();
    var x = ((sstring)r.buf) == "fig"u8;
    nint y = evalᴛ4;
    fmt.Println("tuple", x, y);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    (y, x) = (r.zero(), ((sstring)r.buf) == "fig"u8);
    fmt.Println("tuple2", x, y);
}

internal static void switches() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var exprᴛ1 = ((sstring)r.buf);
    var matchᴛ1 = false;
    if (exprᴛ1 == "zzz"u8) { matchᴛ1 = true;
        fmt.Println("no");
    }
    else if (exprᴛ1 == "fig"u8) { matchᴛ1 = true;
        r.next();
        fmt.Print("fig ");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && exprᴛ1 == "other"u8) { matchᴛ1 = true;
        fmt.Print("other ");
    }
    else if (exprᴛ1 == "Xig"u8) {
        fmt.Print("wrong ");
    }
    else if (!matchᴛ1) { /* default: */
        fmt.Print("default ");
    }

    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    @string s = (@string)r.buf;
    switch (ᐧ) {
    case {} when s == "fig"u8: {
        r.next();
        fmt.Println("local fig", s == "fig"u8, s);
        break;
    }
    case {} when s == "Xig"u8: {
        fmt.Println("wrong");
        break;
    }}

    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var a = r.buf;
    var exprᴛ3 = ((sstring)a) + "!"u8;
    switch (ᐧ) {
    case {} when exprᴛ3 == "fig!"u8: {
        fmt.Println("concat tag");
        break;
    }}

}

internal static void concats() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ1 = r.changed();
    fmt.Println("concat call", ((@string)r.buf) + evalᴛ1);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var evalᴛ2 = r.changed();
    fmt.Println("concat three", ((sstring)r.buf) + "-" + evalᴛ2);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    @string s = ((sstring)r.buf) + "-"u8;
    r.next();
    fmt.Println("concat kept", s);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    s = ((sstring)r.buf) + ""u8;
    r.next();
    fmt.Println("concat empty", s);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    s = ""u8 + ((sstring)r.buf);
    r.next();
    fmt.Println("concat empty left", s, s == "fig"u8);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    @string t = "a";
    t += ((@string)r.buf);
    r.next();
    fmt.Println("concat assign", t);
}

internal static void copies() {
    var r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var b = r.buf;
    @string s = strings.Clone((@string)b);
    r.next();
    fmt.Println("Clone", s == "fig"u8);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    b = r.buf;
    @string t = ""u8 + ((sstring)b);
    r.next();
    fmt.Println("empty +", t == "fig"u8);
    r = Ꮡ(new reader(slice<byte>("fig"u8)));
    var d = r.buf;
    @string u = strings.Clone((@string)d);
    @string v = ""u8 + ((sstring)d);
    @string w = ((@string)d);
    @string z = ((@string)d);
    r.next();
    fmt.Println("unwritten name", u == "fig"u8, v == "fig"u8, w == "fig"u8, z == "fig"u8);
}

} // end main_package
