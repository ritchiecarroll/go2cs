namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸжnint = variadic<ж<nint>>;

partial class main_package {

partial struct Context {
    public @string Name;
    public Funcꓸꓸꓸ<@string, @string> JoinPath;
    public Actionꓸꓸꓸ<@string, any> Log;
}

internal static @string slashJoin(params ꓸꓸꓸstring elemʗp) {
    var elem = elemʗp.sslice();

    @string joined = "";

    foreach (var (i, e) in range(elem)) {
        if (i > 0) {
            joined += "/"u8;
        }

        joined += e;
    }

    return joined;
}

internal static partial @string join(this ref Context c, params ꓸꓸꓸstring elemʗp) {
    var elem = elemʗp.slice();

    if (c.JoinPath != nil) {
        return c.JoinPath(elem.ꓸꓸꓸ);
    }

    return slashJoin(elem.ꓸꓸꓸ);
}

internal static partial void main() {
    var ctxt = new Context(
        Name: "demo",
        JoinPath: slashJoin,
        Log: [GoFunc("main.func1")] (@string format, params ꓸꓸꓸany argsʗp) => {
            var args = argsʗp;
            fmt.Printf(format + "\n"u8, args.ꓸꓸꓸ);
        }
    );

    fmt.Println(ctxt.JoinPath("a", "b", "c"));

    fmt.Println(ctxt.JoinPath() == ""u8);

    var parts = slice<@string>(["x", "y"]);
    fmt.Println(ctxt.join(parts.ꓸꓸꓸ));

    ctxt.JoinPath = [GoFunc("main.func2")] @string (params ꓸꓸꓸstring elemʗp) => {
        var elem = elemʗp.sslice();
        return fmt.Sprint(len(elem));
    };
    fmt.Println(ctxt.JoinPath("p", "q"));

    ctxt.Log("%s:%d", ctxt.Name, (nint)3);
    ctxt.Log("done");

    namedLists();
}

partial struct Level /*num:nint*/;

partial struct Filters /*[]Funcꓸꓸꓸ<Level, @string, any, bool>*/;

public static partial bool Any(this Filters fs, Level level, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    foreach (var (_, f) in range<Funcꓸꓸꓸ<Level, @string, any, bool>>(fs)) {
        if (f(level, msg, args.ꓸꓸꓸ)) {
            return true;
        }
    }

    return false;
}

internal static bool always(Level level, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    return true;
}

internal static bool above(this Level l, Level level, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    return level > l;
}

partial struct Pair /*[2]Funcꓸꓸꓸ<@string, @string>*/;

partial struct Counters /*[]map<@string, Funcꓸꓸꓸ<nint, nint>>*/;

partial struct Runners /*[]Actionꓸꓸꓸ<Actionꓸꓸꓸ<ж<nint>>, slice<nint>>*/;

partial struct Table /*[]slice<Actionꓸꓸꓸ<any>>*/;

internal static partial void namedLists() {
    var filters = new Filters(new Funcꓸꓸꓸ<Level, @string, any, bool>[]{
        [GoFunc("namedLists.func1")] (Level level, @string msg, params ꓸꓸꓸany argsʗp) => {
            var args = argsʗp.sslice();
            return level > 3;
        },
        [GoFunc("namedLists.func2")] (Level level, @string msg, params ꓸꓸꓸany argsʗp) => {
            var args = argsʗp.sslice();
            return len(args) == 2;
        }
    }.slice());
    fmt.Println(filters.Any(1, "a"), filters.Any(4, "b"), filters.Any(1, "c", (nint)1, (@string)"d"), ((Filters)default).Any(9, "e"));

    filters = append(filters, (Funcꓸꓸꓸ<Level, @string, any, bool>)([GoFunc("namedLists.func3")] (Level level, @string msg, params ꓸꓸꓸany argsʗp) => {
        var args = argsʗp.sslice();
        return msg == "f"u8;
    }));
    filters = append(filters, (Funcꓸꓸꓸ<Level, @string, any, bool>)(always), (Funcꓸꓸꓸ<Level, @string, any, bool>)([GoWrapper("Level.above-fm")] (Level p1, @string p2, params ꓸꓸꓸany p3) => ((Level)7).above(p1, p2, p3)));
    var one = filters[0];
    filters = append(filters, one);
    fmt.Println(len(filters), filters[2](1, "f"), filters[3](1, "g"), filters[4](8, "h", (nint)1), filters[5](1, "i"));

    Pair pair = default;
    pair[1] = slashJoin;
    fmt.Println(pair[0] == nil, pair[1]("m", "n"));

    var counters = new Counters(new map<@string, Funcꓸꓸꓸ<nint, nint>>[]{new map<@string, Funcꓸꓸꓸ<nint, nint>>{["len"] = [GoFunc("namedLists.func4")] (params ꓸꓸꓸnint valuesʗp) => {
        var values = valuesʗp.sslice();
        return len(values);
    }}}.slice());
    fmt.Println(counters[0]["len"](1, 2, 3));

    var runners = new Runners(new Actionꓸꓸꓸ<Actionꓸꓸꓸ<ж<nint>>, slice<nint>>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedLists.func5")] (Actionꓸꓸꓸ<ж<nint>> run, params variadic<slice<nint>> valuesʗp) => {
        var values = valuesʗp.sslice();
        run(Ꮡ(values[0], 1), (ж<nint>)(nil));
    }
    }.slice());
    runners[0]([GoFunc("namedLists.func6")] (params ꓸꓸꓸжnint valuesʗp) => {
        var values = valuesʗp.sslice();
        fmt.Println(len(values), values[0].Value);
    }, slice<nint>([5, 6]));

    var table = new Table(new slice<Actionꓸꓸꓸ<any>>[]{new Actionꓸꓸꓸ<any>[]{[GoFunc("namedLists.func7")] (params ꓸꓸꓸany valuesʗp) => {
        var values = valuesʗp;
        fmt.Println(values.ꓸꓸꓸ);
    }}.slice()}.slice());
    table[0][0]((@string)"x", (nint)1, (any)(default));
}

} // end main_package
