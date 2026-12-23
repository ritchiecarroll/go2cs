namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair {
    internal nint a, b;
}
partial struct word {
    internal nint n;
}
partial struct tiny {
    internal uint8 a, b;
}
partial struct five {
    internal nint a, b, c, d, e;
}
partial struct outer {
    internal pair @in;
}
partial struct holder {
    internal ж<nint> p;
}

internal static nint set(this ref pair p) {
    p.a = 9;
    return 1;
}

internal static nint setThrough(ref pair p) {
    p.a = 9;
    return 1;
}

internal static partial nint call(Func<nint> f) { return f(); }

internal static @string two(any v, nint n) { return fmt.Sprint(v, n); }

internal static Func<nint> kept;

internal static (any, nint) results() {
    ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
    [GoFunc("results.func1")] nint set() {
        Ꮡl.Value.a = 9;
        return 1;
    }
    return (l, set());
}

internal static void parameter(pair l) {
    [GoFunc("parameter.func1")] nint set() {
        l.a = 9;
        return 1;
    }
    var evalᴛ1 = set();
    fmt.Println("a parameter", l, evalᴛ1);
}

internal static pair /*l*/ result() {
    pair l = default;

    l = new pair(1, 2);
    [GoFunc("result.func1")] nint set() {
        l.a = 9;
        return 1;
    }
    var evalᴛ1 = set();
    fmt.Println("a named result", l, evalᴛ1);
    return l;
}

internal static void copied() {
    ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
    [GoFunc("copied.func1")] nint set() {
        Ꮡl.Value.a = 9;
        return 1;
    }
    fmt.Println("a struct", l, set());
    l = new pair(1, 2);
    fmt.Println("two calls", l, set(), l, set());
    l = new pair(1, 2);
    fmt.Println("an argument", two(l, set()));
    l = new pair(1, 2);
    var list = slice<any>([l, set()]);
    fmt.Println("a slice literal", list);
    l = new pair(1, 2);
    list = append(slice<any>([]), (any)(l), (any)(set()));
    fmt.Println("append", list);
    l = new pair(1, 2);
    var same = false;
    nint n = 0;
    (same, n) = (l == new pair(1, 2), set());
    fmt.Println("a comparison", same, n);
    l = new pair(1, 2);
    var evalᴛ1 = l;
    var evalᴛ2 = set();
    fmt.Println("a map key", new map<pair, nint>{[new(1, 2)] = 10, [new(9, 2)] = 90}[evalᴛ1] + evalᴛ2);
    l = new pair(1, 2);
    var setʗ1 = set;
    [GoFunc("copied.func2")] nint again() => setʗ1();
    fmt.Println("a closure in a closure", l, again());
    l = new pair(1, 2);
    fmt.Println("a literal called in place", l, func([GoFunc("copied.func3")] nint () => {
        Ꮡl.Value.a = 9;
        return 1;
    })());

    (var v, n) = results();
    fmt.Println("results", v, n);
    (v, n) = func([GoFunc("copied.func4")] (any, nint) () => {
        ref var m = ref heap<pair>(new pair(3, 4), out var Ꮡm);
        [GoFunc("copied.func4.1")] nint change() {
            Ꮡm.Value.a = 9;
            return 1;
        }
        return (Ꮡm.Value, change());
    })();
    fmt.Println("a literal's results", v, n);

    ref var w = ref heap<outer>(new outer(new pair(1, 2)), out var Ꮡw);
    [GoFunc("copied.func5")] nint setField() {
        Ꮡw.Value.@in.a = 9;
        return 1;
    }
    fmt.Println("a field", w.@in, setField());

    var b = true;
    [GoFunc("copied.func6")] nint setBool() {
        b = false;
        return 1;
    }
    fmt.Println("a bool", b, setBool());

    ref var t = ref heap<tiny>(new tiny(1, 2), out var Ꮡt);
    [GoFunc("copied.func7")] nint setTiny() {
        Ꮡt.Value.a = 9;
        return 1;
    }
    fmt.Println("two bytes", t, setTiny());

    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 2;
    ref var p = ref heap<ж<nint>>(Ꮡx, out var Ꮡp);
    [GoFunc("copied.func8")] nint setPointer() {
        Ꮡp.ValueSlot = Ꮡy;
        return 1;
    }
    list = slice<any>([p.OrTypedNil(), setPointer()]);
    fmt.Println("a pointer", list[0]._<ж<nint>>().Value);
    ref var h = ref heap<holder>(new holder(Ꮡx), out var Ꮡh);
    [GoFunc("copied.func9")] nint setHolder() {
        Ꮡh.Value.p = Ꮡy;
        return 1;
    }
    list = slice<any>([h, setHolder()]);
    fmt.Println("a pointer in a struct", list[0]._<holder>().p.Value);
    h = new holder(Ꮡx);
    var evalᴛ3 = h;
    var evalᴛ4 = setHolder();
    fmt.Println("a field of a conversion", ((any)evalᴛ3)._<holder>().p.Value, evalᴛ4);

    @string s = "ab";
    [GoFunc("copied.func10")] nint setString() {
        s = "zz";
        return 1;
    }
    list = append(slice<any>([]), (any)(s[0]), (any)(setString()));
    fmt.Println("a string's byte", list);
}

internal static void mixed() {
    ref var l = ref heap<pair>(out var Ꮡl);
    l = new pair(1, 2);
    nint n = 1;
    @string s = "a";
    [GoFunc("mixed.func1")] nint set() {
        (Ꮡl.Value.a, n, s) = (9, 9, "z");
        return 1;
    }
    var evalᴛ1 = l;
    var evalᴛ2 = set();
    fmt.Println("beside an int", evalᴛ1, n, evalᴛ2);
    (l, n, s) = (new pair(1, 2), 1, "a");
    var evalᴛ3 = l;
    var evalᴛ4 = set();
    fmt.Println("beside a string", s, evalᴛ3, evalᴛ4);
    (l, n, s) = (new pair(1, 2), 1, "a");
    var evalᴛ5 = set();
    var evalᴛ6 = l;
    var evalᴛ7 = set();
    fmt.Println("between the calls", evalᴛ5, n, evalᴛ6, evalᴛ7, s);
    (l, n, s) = (new pair(1, 2), 1, "a");
    var evalᴛ8 = l;
    var evalᴛ9 = set();
    var list = slice<any>([n, evalᴛ8, s, evalᴛ9]);
    fmt.Println("in a literal", list);
    (l, n, s) = (new pair(1, 2), 1, "a");
    var evalᴛ10 = l;
    var evalᴛ11 = set();
    fmt.Println("a field that is an int", l.a, evalᴛ10, evalᴛ11);
}

internal static partial void readAfter() {
    parameter(new pair(1, 2));
    result();

    {
        ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
        var set = [GoFunc("readAfter.func1")] nint () => {
            Ꮡl.Value.a = 9;
            return 1;
        };
        kept = set;
        var evalᴛ1 = set();
        fmt.Println("a stored closure", l, evalᴛ1);
    }
    {
        ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
        [GoFunc("readAfter.func2")] nint set() { GoFrame ᒐ = default; try {
            defer([GoFunc("readAfter.func2.1")] () => {
            }, ref ᒐ);
            Ꮡl.Value.a = 9;
            return 1;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
        var evalᴛ2 = set();
        fmt.Println("a closure with a defer", l, evalᴛ2);
    }
    {
        ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
        var evalᴛ3 = call([GoFunc("readAfter.func3")] () => {
            Ꮡl.Value.a = 9;
            return 1;
        });
        fmt.Println("a closure passed on", l, evalᴛ3);
    }
    {
        ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
        Func<nint> set = default;
        set = [GoFunc("readAfter.func4")] nint () => {
            Ꮡl.Value.a = 9;
            return 1;
        };
        var evalᴛ4 = set();
        fmt.Println("a closure assigned later", l, evalᴛ4);
    }
    {
        var l = new pair(1, 2);
        var evalᴛ5 = l.set();
        fmt.Println("a pointer method", l, evalᴛ5);
        l = new pair(1, 2);
        var evalᴛ6 = setThrough(ref l);
        fmt.Println("its address", l, evalᴛ6);
    }
    {
        ref var l = ref heap<pair>(new pair(1, 2), out var Ꮡl);
        var done = new channel<nint>(0);
        var doneʗ1 = done;
        goǃ([GoFunc("readAfter.func5")] () => {
            Ꮡl.Value.a = 9;
            doneʗ1.ᐸꟷ(1);
        });
        var evalᴛ7 = ᐸꟷ(done);
        fmt.Println("a goroutine", l, evalᴛ7);
    }
    {
        ref var l = ref heap<five>(new five(a: 1), out var Ꮡl);
        [GoFunc("readAfter.func6")] nint set() {
            Ꮡl.Value.a = 9;
            return 1;
        }
        var evalᴛ8 = set();
        fmt.Println("five fields", l, evalᴛ8);
    }
    {
        ref var l = ref heap<word>(new word(1), out var Ꮡl);
        [GoFunc("readAfter.func7")] nint set() {
            Ꮡl.Value.n = 9;
            return 1;
        }
        var evalᴛ9 = set();
        fmt.Println("one int in a struct", l, evalᴛ9);
    }
    {
        var l = Ꮡ(new pair(1, 2));
        var lʗ1 = l;
        [GoFunc("readAfter.func8")] nint set() {
            lʗ1.a = 9;
            return 1;
        }
        var evalᴛ10 = set();
        fmt.Println("through a pointer", l.Value, evalᴛ10);
    }
    {
        var l = slice<pair>([new(1, 2)]);
        var lʗ2 = l;
        [GoFunc("readAfter.func9")] nint set() {
            lʗ2[0].a = 9;
            return 1;
        }
        var evalᴛ11 = set();
        fmt.Println("a slice's element", l[0], evalᴛ11);
    }
}

internal static void main() {
    copied();
    mixed();
    readAfter();
}

} // end main_package
