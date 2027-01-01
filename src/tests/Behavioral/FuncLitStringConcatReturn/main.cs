namespace go;

using fmt = fmt_package;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object abcˢ = (@string)"abc"u8;

internal static partial void main() {
    [GoFunc("main.func1")] @string pick(any v) {
        switch (v.type()) {
        case @string t: {
            return "string:"u8 + t;
        }
        case nint t: {
            return fmt.Sprintf("int:%d"u8, t);
        }
        default: {
            var t = v;
            return fmt.Sprintf("other:%v"u8, t);
        }}
    }

    fmt.Println(pick(abcˢ));
    fmt.Println(pick((nint)42));
    fmt.Println(pick(true));

    [GoFunc("main.func2")] @string wrap(@string s, bool quote) {
        if (quote) {
            return "q:"u8 + s;
        }
        return fmt.Sprintf("p:%s"u8, s);
    }

    fmt.Println(wrap("x", true));
    fmt.Println(wrap("y", false));

    [GoFunc("main.func3")] @string tag(@string s) {
        if (len(s) == 0) {
            return "tag:"u8 + "empty"u8;
        }
        return "tag:"u8 + s;
    }

    fmt.Println(tag("z"));
    fmt.Println(tag(""));

    [GoFunc("main.func4")] @string bang(@string s) {
        if (len(s) > 1) {
            return s + "!"u8;
        }
        return fmt.Sprintf("%s?"u8, s);
    }

    fmt.Println(bang("hi"));
    fmt.Println(bang("h"));

    Func<@string, bool, @string> pad = [GoFunc("main.func5")] (@string s, bool wide) => {
        if (wide) {
            return "  "u8 + s;
        }
        return fmt.Sprintf("[%s]"u8, s);
    };

    fmt.Println(pad("v", true));
    fmt.Println(pad("v", false));

    [GoFunc("main.func6")] (nint dur, slice<byte> cov, @string errMsg) fuzzish(nint entry) {
        if (entry < 0) {
            @string msg = fmt.Sprintf("bad entry %d"u8, entry);
            return (entry, default, msg);
        }
        if (entry == 0) {
            return (entry, default, "");
        }
        return (entry, slice<byte>([(byte)entry]), "");
    }

    var (d1, c1, e1) = fuzzish(-1);
    fmt.Println(d1, c1, e1 != ""u8, e1);
    var (d2, c2, e2) = fuzzish(0);
    fmt.Println(d2, c2, e2 != ""u8, e2);
    var (d3, c3, e3) = fuzzish(2);
    fmt.Println(d3, c3, e3 != ""u8, e3);

    [GoFunc("main.func7")] (@string, error) sget(bool ok) {
        if (!ok) {
            return ("", fmt.Errorf("no string"u8));
        }
        return ("found", default);
    }

    var (s1, err1) = sget(false);
    fmt.Println(s1 == ""u8, err1 != nil);
    var (s2, err2) = sget(true);
    fmt.Println(s2, err2 == nil);

    [GoFunc("main.func8")] error quiet(nint n) {
        if (n > 0) {
            return default;
        }
        return default;
    }

    fmt.Println(quiet(1) == nil, quiet(0) == nil);

    Func<nint, error> hush = [GoFunc("main.func9")] (nint n) => default;
    fmt.Println(hush(3) == nil);

    [GoFunc("main.func10")] error mixed(nint n) {
        if (n < 0) {
            return fmt.Errorf("neg %d"u8, n);
        }
        return default;
    }

    fmt.Println(mixed(-1) != nil, mixed(1) == nil);
}

} // end main_package
