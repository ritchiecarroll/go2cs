namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct shape {
    internal bool b;
    internal nint n;
    internal complex128 c;
    internal byte u;
    internal inner @in;
    internal @string name;
}

partial struct inner {
    internal nint x, y;
}

partial interface speaker {
    @string speak();
}

partial struct small /*num:byte*/;

internal static @string speak(this small s) { return fmt.Sprint("small ", (byte)s); }
internal static @string speak(this inner i) { return fmt.Sprint("inner ", i.x, i.y); }

internal static @string text;
internal static bool flag;
internal static nint num;
internal static complex128 cplx;
internal static shape one;
internal static map<@string, shape> byKey;
internal static map<@string, bool> flags;
internal static array<byte> Δarray = new(2);
internal static map<@string, inner> loud;
internal static map<@string, small> quiet;
internal static ж<shape> ptr;

internal static void reset() {
    (text, flag, num, cplx) = ("abc", false, 1, 1D + 2D.i());
    one = new shape(b: false, n: 1, c: 1D + 2D.i(), u: 1, @in: new inner(1, 2), name: "old");
    byKey = new map<@string, shape>{["k"] = one};
    flags = new map<@string, bool>{["k"] = false};
    Δarray.Assign(array<byte>([1, 2]));
    loud = new map<@string, inner>{["k"] = new(1, 2)};
    quiet = new map<@string, small>{["k"] = 1};
    ptr = Ꮡ(new shape(n: 1, u: 1));
}

internal static partial @string set() {
    (text, flag, num, cplx) = ("zyx", true, 9, 9D + 8D.i());
    one = new shape(b: true, n: 9, c: 9D + 8D.i(), u: 9, @in: new inner(9, 8), name: "new");
    byKey["k"] = one;
    flags["k"] = true;
    Δarray.Assign(array<byte>([9, 8]));
    loud["k"] = new inner(9, 8);
    quiet["k"] = 9;
    ptr = Ꮡ(new shape(n: 9, u: 9));
    return "set";
}

internal static partial speaker setSpeaker() {
    set();
    return ((small)200);
}

internal static partial error setError() {
    set();
    return errors.New("set");
}

internal static partial nint setNumber() {
    set();
    return 77;
}

internal static partial byte setByte() {
    set();
    return 77;
}

internal static partial void appends() {
    [GoFunc("appends.func1")] void line(@string name, slice<any> values) {
        fmt.Println("append", name, values);
        reset();
    }
    reset();

    line("string byte", append(slice<any>([]), (any)(text[0]), (any)(set())));
    line("bool of a map", append(slice<any>([]), (any)(flags["k"]), (any)(set())));
    line("not", append(slice<any>([]), (any)(!flag), (any)(set())));
    line("comparison", append(slice<any>([]), (any)(num == 1), (any)(set())));
    line("complex", append(slice<any>([]), (any)(-cplx), (any)(set())));
    line("complex sum", append(slice<any>([]), (any)(cplx + (complex128)1D), (any)(set())));
    line("map element", append(slice<any>([]), (any)(byKey["k"]), (any)(set())));
    line("map element's fields", append(slice<any>([]), (any)(byKey["k"].b), (any)(byKey["k"].c), (any)(byKey["k"].u), (any)(byKey["k"].@in), (any)(set())));
    line("byte arithmetic", append(slice<any>([]), (any)((byte)(Δarray[0] + 1)), (any)(set())));
    line("conversion", append(slice<any>([]), (any)((small)Δarray[0]), (any)((inner)one.@in), (any)(set())));

    var evalᴛ1 = set();
    line("variables", append(slice<any>([]), (any)(flag), (any)(num), (any)(cplx), (any)(text), (any)(evalᴛ1)));
    var evalᴛ2 = set();
    line("fields", append(slice<any>([]), (any)(one.b), (any)(one.n), (any)(one.c), (any)(one.u), (any)(one.@in), (any)(one.name), (any)(evalᴛ2)));
    var evalᴛ3 = set();
    line("elements", append(slice<any>([]), (any)(Δarray[0]), (any)(Δarray[1]), (any)(ptr.n), (any)(ptr.u), (any)(evalᴛ3)));
    var evalᴛ4 = set();
    line("int and string of a map", append(slice<any>([]), (any)(byKey["k"].n), (any)(byKey["k"].name), (any)(num + 1), (any)(text + "!"), (any)(evalᴛ4)));

    line("after the call", append(slice<any>([]), (any)(set()), (any)(text[0]), (any)(flags["k"])));
    line("between calls", append(slice<any>([]), (any)(text[0]), (any)(set()), (any)(text[0]), (any)(setNumber()), (any)(text[0])));
    line("base", append(slice<any>([text[1]]), (any)(text[0]), (any)(set())));
    line("nested", append(append(slice<any>([]), (any)(text[0]), (any)(set())), (any)(text[0]), (any)(setNumber())));
    line("nested, one call", append(append(slice<any>([]), (any)(text[0])), (any)(text[1]), (any)(set())));
    line("converted", append(slice<any>([]), (any)text[0], (any)(set())));
    line("in a call's argument", append(slice<any>([]), (any)(fmt.Sprint(text[0], set())), (any)(text[0]), (any)(setNumber())));

    var some = slice<any>([text[0], flag]);
    line("spread", appendꓸꓸꓸ(some, some));
    line("spread beside a call", appendꓸꓸꓸ(append(some.slice(0, 1, 1), (any)(text[0]), (any)(set())), some));
    var letters = append(slice<byte>([text[0]]), text.ꓸꓸꓸ);
    fmt.Println("append bytes of a string", letters, (@string)append(letters.slice(0, 1, 1), set().ꓸꓸꓸ), text[0]);
    reset();

    var evalᴛ5 = setByte();
    fmt.Println("append bytes", append(slice<byte>([]), text[0], evalᴛ5));
    reset();
    var evalᴛ6 = set();
    fmt.Println("append bools", append(slice<bool>([]), flags["k"], evalᴛ6 == "set"u8));
    reset();
    var evalᴛ7 = set();
    fmt.Println("append structs", append(slice<shape>([]), byKey["k"], new shape(name: evalᴛ7)));
    reset();
}

partial struct anys /*[]any*/;

partial struct list<T> /*[]T*/;

internal static void add<T>(this ref list<T> l, T value, T last) { l = append(l, value.ΔCopy(), last.ΔCopy()); }

internal static partial slice<T> elements<T>(map<@string, T> first, Func<T> last) {
    var evalᴛ1 = last();
    return append(slice<T>([]), first["k", builtin.GoZero<T>].ΔCopy(), evalᴛ1);
}

internal static partial void interfaces() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("interfaces.func1")] void line(@string name, slice<speaker> values) {
        fmt.Print("speakers ", name, ":");

        foreach (var (_, value) in range(values)) {
            fmt.Print(" ", value.speak(), ";");
        }

        fmt.Println();
        reset();
    }

    line("byte of a string", append(slice<speaker>([]), (speaker)((small)text[0]), setSpeaker()));
    line("map elements", append(slice<speaker>([]), (speaker)(loud["k"]), (speaker)(quiet["k"]), setSpeaker()));
    var evalᴛ1 = byKey["k"].@in;
    var evalᴛ2 = setSpeaker();
    line("field", append(slice<speaker>([]), (speaker)(one.@in), (speaker)(evalᴛ1), evalᴛ2));

    anys named = default;
    named = append(named, (any)(text[0]), (any)(set()));
    fmt.Println("named slice", named);
    reset();
    fmt.Println("generic elements", elements(flags, [GoFunc("interfaces.func2")] bool () => set() == "set"u8));
    reset();

    list<any> l = default;
    l.add(text[0], set());
    var evalᴛ3 = text[0];
    var evalᴛ4 = set();
    l = append(l, (any)(evalᴛ3), (any)(evalᴛ4));
    fmt.Println("generic slice", l);
    reset();

    slice<error> errs = default;
    errs = append(errs, (error)((code)text[0]), setError());
    fmt.Println("errors", errs);
    reset();
}

partial struct code /*num:byte*/;

internal static @string Error(this code c) { return fmt.Sprint("code ", (byte)c); }

internal static void show(@string name, params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.slice();

    fmt.Println("return", name, values);
    reset();
}

internal static (byte, @string) otherResults() {
    var (a, b) = func([GoFunc("otherResults.func1")] (any, any) () => {
        return (text[0], set());
    })();
    show("in a function of bytes", a, b);
    var evalᴛ1 = set();
    return (text[0], evalᴛ1);
}

internal static (any, any) anyResults() {
    var (a, b) = func([GoFunc("anyResults.func1")] (byte, @string) () => {
        var evalᴛ1 = set();
        return (text[0], evalᴛ1);
    })();
    show("bytes in a function of any", a, b);
    var (c, d) = func([GoFunc("anyResults.func2")] (bool, nint) () => {
        var evalᴛ2 = setNumber();
        return (flags["k"], evalᴛ2);
    })();
    show("bool in a function of any", c, d);
    return (text[0], set());
}

internal static partial void literals() {
    var (a, b) = func([GoFunc("literals.func1")] (any, any) () => {
        return (text[0], set());
    })();
    show("in a literal", a, b);

    any c = default, d = default, e = default;
    (c, d, e) = func([GoFunc("literals.func2")] (any, any, any) () => {
        return (flags["k"], byKey["k"].c, set());
    })();
    show("three results", c, d, e);

    (c, d) = func([GoFunc("literals.func3")] (any, any) () => {
        var evalᴛ1 = set();
        return (one.@in, evalᴛ1);
    })();
    show("with an address", c, d);

    var (s, err) = func([GoFunc("literals.func4")] (speaker, error) () => {
        return (((small)text[0]), setError());
    })();
    show("interfaces with methods", s.speak(), err);

    (a, b) = func([GoFunc("literals.func5")] (any, any) () => {
        var (xΔ1, yΔ1, z) = func([GoFunc("literals.func5.1")] (byte, any, any) () => {
            var evalᴛ2 = text[1];
            var evalᴛ3 = set();
            return (text[0], evalᴛ2, evalᴛ3);
        })();
        show("literal in a literal", xΔ1, yΔ1, z);
        var (p, q) = func([GoFunc("literals.func5.2")] (any, @string) () => {
            return (text[0], set());
        })();
        show("literal in a literal, two", p, q);
        return (text[2], set());
    })();
    show("the outer literal", a, b);

    (a, b) = otherResults();
    show("of the function of bytes", a, b);
    (a, b) = anyResults();
    show("of the function of any", a, b);

    [GoFunc("literals.func6")] (any first, any second) named() {
        return (text[0], set());
    }
    (a, b) = named();
    show("named results", a, b);
    (a, b) = func([GoFunc("literals.func7")] (any, any) () => { any first = default; any second = default; GoFrame ᒐ = default; try {
        defer([GoFunc("literals.func7.1")] () => {
            second = fmt.Sprint(first, " then ", second);
        }, ref ᒐ);
        (first, second) = (text[0], set()); goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (first, second); })();
    show("named results and a defer", a, b);
    (a, b) = func([GoFunc("literals.func8")] (any, @string) () => {
        any first = default;
        @string second = default;
        (first, second) = (text[0], set());
        return (first, second);
    })();
    show("a bare return", a, b);

    var done = new channel<EmptyStruct>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("literals.func9")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
        var (xΔ2, yΔ2) = func([GoFunc("literals.func9.1")] (any, any) () => {
            return (text[0], set());
        })();
        show("in a goroutine", xΔ2, yΔ2);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);

    func([GoFunc("literals.func10")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("literals.func10.1")] () => {
            var (xΔ3, yΔ3) = func([GoFunc("literals.func10.1.1")] (any, any) () => {
                return (text[0], set());
            })();
            show("in a deferred literal", xΔ3, yΔ3);
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    reset();

    func([GoFunc("literals.func11")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("literals.func11.1")] () => {
            var stopped = recover();
            var stoppedʗ1 = stopped;
            var (xΔ4, yΔ4) = func([GoFunc("literals.func11.1.1")] (any, any) () => {
                return (AreEqual(stoppedʗ1, (@string)("stop")) && !flag, set());
            })();
            show("in a recover", xΔ4, yΔ4);
        }, ref ᒐ);
        throw panic("stop");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    (a, b) = func([GoFunc("literals.func12")] (any, any) (map<@string, shape> byKeyΔ1) => {
        foreach ((_, _) in byKeyΔ1) {
            if (num == 1) {
                return (byKeyΔ1["k"].b, set());
            }
        }
        return (default, default);
    })(byKey);
    show("inside a loop", a, b);

    var (ᴛ1, ᴛ2) = func([GoFunc("literals.func13")] (any, any) () => {
        return (text[0], set());
    })();
    show("passed on", fmt.Sprint(ᴛ1, ᴛ2));

    [GoFunc("literals.func14")] any single() => append(slice<any>([]), (any)(text[0]), (any)(set()));
    show("append in a literal", single());
    [GoFunc("literals.func15")] (slice<any>, any) results() => (append(slice<any>([]), (any)(text[0])), set());
    var (x, y) = results();
    show("append beside a call", x, y);
}

internal static Func<(any, any)> packageLiteral = [GoFunc("init.func1")] () => (text[0], set());

partial struct holder {
    internal Func<(any, any)> pick;
}

internal static partial (nint, error) results(this holder h) {
    var (a, b) = func([GoFunc("holder.results.func1")] (any, error) () => {
        return (text[0], setError());
    })();
    show("in a method", a, b);
    (a, var c) = h.pick();
    show("of a field", a, c);
    return (0, default);
}

internal static partial void main() {
    appends();
    interfaces();
    literals();

    var (a, b) = packageLiteral();
    show("of a package variable", a, b);
    new holder([GoFunc("main.func1")] () => (flags["k"], set())).results();
}

} // end main_package
