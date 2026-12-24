namespace go;

using errors = errors_package;
using fmt = fmt_package;
using strings = strings_package;
using time = time_package;
using ꓸꓸꓸtimeꓸDuration = variadic<time_package.Duration>;
using ꓸꓸꓸжstringsꓸBuilder = variadic<ж<strings_package.Builder>>;

partial class main_package {

public partial struct options {
    internal ж<strings.Builder> b;
}

public delegate error Option(ж<options> _);

public static Option Secure(params ꓸꓸꓸжstringsꓸBuilder stringsʗp) {
    var stringsΔ1 = stringsʗp.slice();

    var stringsʗ1 = stringsΔ1;
    return [GoFunc("Secure.func1")] error (ж<options> o) => {
        if (len(stringsʗ1) > 1) {
            return errors.New("more than one");
        }
        if (len(stringsʗ1) == 1) {
            o.b = stringsʗ1[0];
        }
        return default;
    };
}

internal static Func<nint> one(ж<strings.Builder> stringsΔ1) { return [GoFunc("one.func1")] () => stringsΔ1.Value.Len(); }

internal static Func<@string> waits(params ꓸꓸꓸtimeꓸDuration timeʗp) {
    var timeΔ1 = timeʗp.slice();

    var timeʗ1 = timeΔ1;
    return [GoFunc("waits.func1")] () => fmt.Sprint(timeʗ1);
}

internal static @string direct(params ꓸꓸꓸtimeꓸDuration timeʗp) {
    var timeΔ1 = timeʗp.slice();

    timeΔ1 = append(timeΔ1, (time.Duration)1);
    return fmt.Sprint(timeΔ1);
}

internal static nint /*n*/ both(params ꓸꓸꓸжstringsꓸBuilder stringsʗp) { nint n = default; GoFrame ᒐ = default; try {
    var stringsΔ1 = stringsʗp.slice();

    var stringsʗ1 = stringsΔ1;
    defer([GoFunc("both.func1")] () => {
        n = len(stringsʗ1);
    }, ref ᒐ);
    foreach (var (_, stringsΔ2) in range(stringsΔ1)) {
        stringsΔ2.WriteString("+");
        var stringsʗ2 = stringsΔ2;
        func([GoFunc("both.func2")] () => {
            var evalᴛ1 = stringsʗ2.Len();
            n += evalᴛ1;
        })();
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static @string passed(params ꓸꓸꓸtimeꓸDuration timeʗp) {
    var timeΔ1 = timeʗp;

    return direct(timeΔ1.ꓸꓸꓸ);
}

internal static time2 first(params ꓸꓸꓸtimeꓸDuration timeʗp) {
    ref var timeΔ1 = ref heap(timeʗp.slice(), out var ᏑtimeΔ1);

    var p = ᏑtimeΔ1;
    p.ValueSlot = append(p.ValueSlot, (time.Duration)7);
    return (time2)len(timeΔ1);
}

partial struct time2 /*num:nint*/;

partial struct host {
}

internal static Func<nint> add(this host _, params ꓸꓸꓸtimeꓸDuration timeʗp) {
    var timeΔ1 = timeʗp.slice();

    var timeʗ1 = timeΔ1;
    return [GoFunc("host.add.func1")] () => len(timeʗ1);
}

internal static void main() {
    var b = Ꮡ(new strings.Builder());
    b.WriteString("go");
    ref var o = ref heap(new options(), out var Ꮡo);
    fmt.Println(Secure(b)(Ꮡo), o.b.String(), Secure(b, b)(Ꮡo), Secure()(Ꮡo), one(b)());
    fmt.Println(waits(time.Second, 5)(), direct(2), both(b, b), b.OrTypedNil(), new host().add(1, 2, 3)());
    fmt.Println(passed(3), first(1, 2));

    [GoFunc("main.func1")] Func<nint> literal(params ꓸꓸꓸtimeꓸDuration timeΔ1ʗp) {
        var timeΔ1 = timeΔ1ʗp.slice();
        var timeʗ1 = timeΔ1;
        return [GoFunc("main.func1.1")] () => len(timeʗ1);
    }
    fmt.Println(literal(1, 2)());
}

} // end main_package
