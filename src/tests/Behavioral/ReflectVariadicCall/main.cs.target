namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static @string join(@string prefix, params ꓸꓸꓸnint partsʗp) {
    var parts = partsʗp.sslice();

    @string @out = prefix;
    foreach (var (_, p) in range(parts)) {
        @out += fmt.Sprintf("/%d"u8, p);
    }
    return @out;
}

internal static nint sum(params ꓸꓸꓸnint numsʗp) {
    var nums = numsʗp.sslice();

    nint total = 0;
    foreach (var (_, n) in range(nums)) {
        total += n;
    }
    return total;
}

internal static @string describe(@string tag, params ꓸꓸꓸany valsʗp) {
    var vals = valsʗp.slice();

    return fmt.Sprintf("%s%v"u8, tag, vals);
}

internal static (nint, error) firstNonZero(params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.sslice();

    foreach (var (_, v) in range(vals)) {
        if (v != 0) {
            return (v, default);
        }
    }
    return (0, errors.New("all zero"));
}

internal static slice<@string> recorded;

internal static void record(@string label, params ꓸꓸꓸstring partsʗp) {
    var parts = partsʗp.sslice();

    @string line = label;
    foreach (var (_, p) in range(parts)) {
        line += ":"u8 + p;
    }
    recorded = append(recorded, line);
}

internal static nint between(nint lo, nint hi, params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.sslice();

    nint n = 0;
    foreach (var (_, v) in range(vals)) {
        if (v >= lo && v <= hi) {
            n++;
        }
    }
    return n;
}

partial struct counter {
    internal nint @base;
}

internal static nint Total(this counter c, params ꓸꓸꓸnint valsʗp) {
    var vals = valsʗp.sslice();

    nint t = c.@base;
    foreach (var (_, v) in range(vals)) {
        t += v;
    }
    return t;
}

internal static @string callString(any fn, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var @in = new slice<reflect.Value>(len(args), () => new(nil));
    foreach (var (i, a) in range(args)) {
        @in[i] = reflect.ValueOf(a);
    }
    var @out = reflect.ValueOf(fn).Call(@in);
    var parts = new slice<@string>(len(@out));
    foreach (var (i, o) in range(@out)) {
        parts[i] = fmt.Sprintf("%v"u8, o.Interface());
    }
    return "["u8 + fmt.Sprint(parts) + "]"u8;
}

internal static partial void main() {
    fmt.Println("join3    :", callString(((Funcꓸꓸꓸ<@string, nint, @string>)(join)), "go", (nint)1, (nint)2, (nint)3));
    fmt.Println("join0    :", callString(((Funcꓸꓸꓸ<@string, nint, @string>)(join)), "go"));

    fmt.Println("sum      :", callString(((Funcꓸꓸꓸ<nint, nint>)(sum)), (nint)4, (nint)5, (nint)6));
    fmt.Println("sum0     :", callString(((Funcꓸꓸꓸ<nint, nint>)(sum))));

    fmt.Println("describe :", callString(((Funcꓸꓸꓸ<@string, any, @string>)(describe)), "tag=", (nint)1, "two", true));

    fmt.Println("firstA   :", callString(((Funcꓸꓸꓸ<nint, (nint, error)>)(firstNonZero)), (nint)0, (nint)0, (nint)9));
    fmt.Println("firstB   :", callString(((Funcꓸꓸꓸ<nint, (nint, error)>)(firstNonZero))));

    fmt.Println("recordN  :", len(reflect.ValueOf(((Actionꓸꓸꓸ<@string, @string>)(record))).Call(slice<reflect.Value>([
        reflect.ValueOf("a"), reflect.ValueOf("x"), reflect.ValueOf("y")
    ]))));
    fmt.Println("recorded :", recorded);

    fmt.Println("between  :", callString(((Funcꓸꓸꓸ<nint, nint, nint, nint>)(between)), (nint)2, (nint)4, (nint)1, (nint)2, (nint)3, (nint)4, (nint)5));

    var m = reflect.ValueOf(new counter(@base: 100)).MethodByName("Total");
    fmt.Println("method   :", callString(m.Interface(), (nint)1, (nint)2));

    var funcs = new map<@string, any>{
        ["cat"] = ((Funcꓸꓸꓸ<@string, @string, @string>)([GoFunc("main.func1")] @string (@string sep, params ꓸꓸꓸstring partsʗp) => {
            var parts = partsʗp.sslice();
            @string @out = "";
            foreach (var (i, p) in range(parts)) {
                if (i > 0) {
                    @out += sep;
                }
                @out += p;
            }
            return @out;
        })),
        ["count"] = ((Funcꓸꓸꓸ<any, nint>)([GoFunc("main.func2")] nint (params ꓸꓸꓸany valsʗp) => {
            var vals = valsʗp.sslice();
            return len(vals);
        })),
        ["pair"] = ((Funcꓸꓸꓸ<nint, nint, (nint, nint)>)([GoFunc("main.func3")] (nint, nint) (nint a, params ꓸꓸꓸnint restʗp) => {
            var rest = restʗp.sslice();
            nint t = 0;
            foreach (var (_, r) in range(rest)) {
                t += r;
            }
            return (a, t);
        }))
    };
    var names = new slice<@string>(0, len(funcs));
    foreach (var (name, _) in funcs) {
        names = append(names, name);
    }
    sort.Strings(names);
    foreach (var (_, name) in range(names)) {
        var fn = reflect.ValueOf(funcs[name]);
        fmt.Printf("funcmap %-6s: variadic=%v numIn=%d in-last=%v\n"u8,
            name, fn.Type().IsVariadic(), fn.Type().NumIn(), fn.Type().In(fn.Type().NumIn() - 1));
    }
    fmt.Println("cat      :", callString(funcs["cat"], "-", "a", "b", "c"));
    fmt.Println("count    :", callString(funcs["count"], (nint)1, (nint)2, (nint)3, (nint)4));
    fmt.Println("pair     :", callString(funcs["pair"], (nint)7, (nint)1, (nint)2));

    fmt.Println("toofew   :", recoverText([GoFunc("main.func4")] () => {
        reflect.ValueOf(((Funcꓸꓸꓸ<@string, nint, @string>)(join))).Call(default);
    }));
    fmt.Println("ok-empty :", recoverText([GoFunc("main.func5")] () => {
        reflect.ValueOf(((Funcꓸꓸꓸ<nint, nint>)(sum))).Call(default);
    }));
}

internal static partial @string /*msg*/ recoverText(Action f) { @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("recoverText.func1")] () => {
        var r = recover(); if (r != nil) {
            msg = fmt.Sprintf("%v"u8, r);
        }
    }, ref ᒐ);
    f();
    msg = "<no panic>";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

} // end main_package
