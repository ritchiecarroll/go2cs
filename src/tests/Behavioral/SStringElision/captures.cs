namespace go;

using fmt = fmt_package;
using sort = sort_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static slice<@string> words = ["apple", "fig", "kiwi", "pear"];

internal static nint find(slice<byte> key) {
    @string s = (@string)key;
    nint i = sort.Search(len(words), [GoFunc("find.func1")] (nint iΔ1) => words[iΔ1] >= s);
    if (i < len(words) && words[i] == s) {
        return i;
    }
    return -1;
}

internal static bool atOnce(slice<byte> key) {
    @string s = (@string)key;
    return func([GoFunc("atOnce.func1")] bool () => {
        return s == "fig"u8;
    })();
}

internal static partial nint nested(slice<byte> key) {
    @string s = (@string)key;
    [GoFunc("nested.func1")] Func<nint> f() => [GoFunc("nested.func1.1")] () => len(s);
    return f()();
}

internal static partial bool own(slice<byte> key) {
    var keyʗ1 = key;
    [GoFunc("own.func1")] bool f() {
        sstring s = (sstring)keyʗ1;
        return s == "pear"u8 && s[0] == 'p';
    }
    return f();
}

internal static partial bool inner(slice<byte> key) {
    var keyʗ1 = key;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inner.func1")] bool f() {
        @string s = (@string)keyʗ1;
        [GoFunc("inner.func1.1")] bool g() => s != "kiwi"u8;
        return g();
    }
    return f();
}

internal static bool plain(slice<byte> key) {
    sstring s = (sstring)key;
    return s == "apple"u8 && len(s) == 5;
}

internal static nint /*n*/ deferred(slice<byte> key) { nint n = default; GoFrame ᒐ = default; try {
    @string s = (@string)key;
    defer([GoFunc("deferred.func1")] () => {
        n += len(s);
    }, ref ᒐ);
    n = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void deferArg(slice<byte> key) { GoFrame ᒐ = default; try {
    sstring s = (sstring)key;
    defer((ᴛ1, ᴛ2, ᴛ3) => fmt.Println("deferArg", ᴛ1, ᴛ2, ᴛ3), len(s), s == "fig"u8, s + "!", ref ᒐ);
    defer(show, len(s), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void show(nint n) { fmt.Println("show", n); }

internal static partial void goArg(slice<byte> key) {
    @string s = (@string)key;
    var done = new channel<nint>(0);
    goǃ(send, done, len(s));
    fmt.Println("goArg", ᐸꟷ(done));
    var doneʗ1 = done;
    goǃ([GoFunc("goArg.func1")] () => {
        doneʗ1.ᐸꟷ((nint)s[0]);
    });
    fmt.Println("goLit", ᐸꟷ(done));
}

internal static void send(channel<nint> c, nint n) { c.ᐸꟷ(n); }

internal static partial void seq(Func<@string, bool> yield) {
    foreach (var (_, w) in range(words)) {
        if (!yield(w)) {
            return;
        }
    }
}

internal static Action<Func<T, bool>> seqAny<T>(T v) {
    v = v.ΔCopy();

    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("seqAny[...].func1")] (Func<T, bool> y) => {
        _ = y(v) && y(v);
    };
}

internal static partial nint rangeFunc(slice<byte> key) {
    @string s = (@string)key;
    nint n = 0;
    // for w := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("rangeFunc-range1")] (@string w) => {
        rangeᴛ1.Enter();
        if (w == s) {
            return rangeᴛ1.Break();
        }
        n++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for w := range seqAny("fig")
    var seqᴛ1 = seqAny((@string)"fig");
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("rangeFunc-range2")] (@string w) => {
        rangeᴛ2.Enter();
        if (s == w) {
            n += 10;
        }
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    return n;
}

internal static nint rangeFuncOwn(slice<byte> key) {
    nint n = 0;
    // for w := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    var keyʗ1 = key;
    seq([GoFunc("rangeFuncOwn-range1")] (@string w) => {
        rangeᴛ1.Enter();
        sstring s = (sstring)keyʗ1;
        if (s == w) {
            n += len(s);
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return n;
}

internal static @string sw(slice<byte> key) {
    @string s = (@string)key;
    @string @out = default;
    func([GoFunc("sw.func1")] () => {
        var sᴛ1 = s;
        switch (ᐧ) {
        case {} when sᴛ1 == "fig"u8: {
            @out = "is fig";
            break;
        }
        default: {
            @out = "other";
            break;
        }}

    })();
    return @out;
}

internal static @string /*out*/ recovers(slice<byte> key) { @string @out = default; GoFrame ᒐ = default; try {
    @string s = (@string)key;
    defer([GoFunc("recovers.func1")] () => {
        var r = recover(); if (r != nil) {
            @out = fmt.Sprint(r, len(s));
        }
    }, ref ᒐ);
    if (s == "fig"u8) {
        throw panic("p");
    }
    @out = s + "-"u8;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

internal static nint selects(slice<byte> key) {
    @string s = (@string)key;
    var c = new channel<nint>(1);
    var cᴛ1 = c.ᐸꟷ(len(s), ꓸꓸꓸ);
    switch (builtin.trySelect(cᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    var cᴛ2 = c;
    switch (select(ᐸꟷ(cᴛ2, ꓸꓸꓸ))) {
    case 0 when cᴛ2.ꟷᐳ(out var n): {
        if (s[0] == 'f') {
            return n + 100;
        }
        return n;
    }}
    return default;
}

internal static partial nint inPlace(slice<byte> key) {
    nint n = 0;
    var keyʗ1 = key;
    [GoFunc("inPlace.func1")] bool f(@string w) => ((sstring)keyʗ1) == w;
    foreach (var (_, w) in range(words)) {
        if (((sstring)key) == w || f(w)) {
            n++;
        }
    }
    return n;
}

internal static nint inPlaceRange(slice<byte> key) {
    nint n = 0;
    // for w := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    var keyʗ1 = key;
    seq([GoFunc("inPlaceRange-range1")] (@string w) => {
        rangeᴛ1.Enter();
        if (((sstring)keyʗ1) == w) {
            n++;
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (((sstring)key) == "fig"u8 || ((sstring)key) == "pear"u8) {
        n += 10;
    }
    return n;
}

internal static nint inPlaceOnlyRange(slice<byte> key) {
    nint n = 0;
    // for w := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    var keyʗ1 = key;
    seq([GoFunc("inPlaceOnlyRange-range1")] (@string w) => {
        rangeᴛ1.Enter();
        for (nint i = 0; i < 2; i++) {
            if (((sstring)keyʗ1) == w || ((sstring)keyʗ1) > "x"u8) {
                n++;
            }
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return n;
}

internal static nint /*n*/ rangeSwitch(slice<byte> key) {
    nint n = default;

    @string s = (@string)key;
    // for w := range seq
    var rangeᴛ1 = new golib.RangeFuncState();
    seq([GoFunc("rangeSwitch-range1")] (@string w) => {
        rangeᴛ1.Enter();
        var sᴛ1 = s;
        switch (ᐧ) {
        case {} when sᴛ1 == w: {
            n++;
            break;
        }
        case {} when sᴛ1 == "zzz"u8: {
            n += 2;
            break;
        }}

        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return n;
}

[GoLazy] partial class lazyᴛg { internal static Func<slice<byte>, Func<nint>> g = [GoFunc("init.func1")] (slice<byte> b) => {
    @string s = (@string)b;
    return [GoFunc("init.func1.1")] () => len(s);
}; }

internal static partial void captures() {
    foreach (var (_, k) in range(slice<@string>(["fig", "pear", "zzz"]))) {
        var bΔ1 = slice<byte>(k);
        fmt.Println(k, find(bΔ1), atOnce(bΔ1), nested(bΔ1), own(bΔ1), inner(bΔ1), plain(bΔ1), deferred(bΔ1));
        deferArg(bΔ1);
        goArg(bΔ1);
        fmt.Println(rangeFunc(bΔ1), rangeFuncOwn(bΔ1), sw(bΔ1), recovers(bΔ1), selects(bΔ1), inPlace(bΔ1), g(bΔ1)(), inPlaceRange(bΔ1), inPlaceOnlyRange(bΔ1), rangeSwitch(bΔ1));
    }
    var b = slice<byte>("fig"u8);
    var f = keep(b);
    b[0] = (byte)'X';
    fmt.Println(f(), (@string)b);
}

internal static Func<bool> keep(slice<byte> b) {
    @string s = (@string)b;
    return [GoFunc("keep.func1")] () => s == "fig"u8;
}

} // end main_package
