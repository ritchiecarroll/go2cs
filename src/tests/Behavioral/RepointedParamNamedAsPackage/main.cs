global using strings2 = go.strings_package.Builder;

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

internal static @string reassign(ж<strings.Builder> Ꮡstrings, slice<@string> more) {
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    if (Ꮡstrings == nil) {
        foreach (var (_, m) in range(more)) {
            if (len(m) > 1) {
                Ꮡstrings = other(m); stringsΔ1 = ref Ꮡstrings.DerefOrNull();
                break;
            }
        }
    }
    return stringsΔ1.String();
}

internal static ж<strings.Builder> other(@string s) {
    var b = Ꮡ(new strings.Builder());
    b.WriteString(s);
    return b;
}

internal static nint plainAssign(ж<time.Time> Ꮡtime, ж<time.Time> u) {
    ref var timeΔ1 = ref Ꮡtime.DerefOrNull();

    Ꮡtime = u; timeΔ1 = ref Ꮡtime.DerefOrNull();
    var time2 = Ꮡtime;
    return time2.Year() + Ꮡtime.YearDay();
}

internal static Func<@string> captured(ж<strings.Builder> stringsΔ1) {
    stringsΔ1 = other("cap");
    return [GoFunc("captured.func1")] () => {
        stringsΔ1 = other(stringsΔ1.DerefOrNull().String() + "!"u8);
        return stringsΔ1.DerefOrNull().String();
    };
}

internal static @string addressed(ж<strings.Builder> stringsʗp) {
    ref var stringsΔ1 = ref heap(stringsʗp, out var ᏑstringsΔ1);

    var p = ᏑstringsΔ1;
    p.ValueSlot = other("addr");
    return stringsΔ1.String();
}

partial struct box {
    internal ж<strings.Builder> b;
}

internal static void set(this ref box x, ж<strings.Builder> Ꮡstrings) {
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    (Ꮡstrings, x.b) = (other("two"), Ꮡstrings); stringsΔ1 = ref Ꮡstrings.DerefOrNull();
    var evalᴛ1 = stringsΔ1.String();
    x.b.WriteString(evalᴛ1);
}

internal static @string /*out*/ deferred(ж<strings.Builder> Ꮡstrings) { @string @out = default; GoFrame ᒐ = default; try {
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    defer([GoFunc("deferred.func1")] () => {
        @out = Ꮡstrings.Value.String();
    }, ref ᒐ);
    Ꮡstrings = other("late"); stringsΔ1 = ref Ꮡstrings.DerefOrNull();
    @out = "x";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

internal static (@string, nint) defined(ж<strings.Builder> Ꮡstrings) {
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    Ꮡstrings = other("defined"); stringsΔ1 = ref Ꮡstrings.DerefOrNull();
    nint n = 7;
    return (stringsΔ1.String(), n);
}

internal static @string received(ж<strings.Builder> Ꮡstrings, channel<ж<strings2>> c) {
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    var cᴛ1 = c;
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out Ꮡstrings): {
        stringsΔ1 = ref Ꮡstrings.DerefOrNull();
        return stringsΔ1.String();
    }
    default: {
        return "nothing: "u8 + stringsΔ1.String();
    }}
}

internal static @string /*out*/ ranged(ж<strings.Builder> Ꮡstrings, slice<ж<strings2>> all) {
    @string @out = default;
    ref var stringsΔ1 = ref Ꮡstrings.DerefOrNull();

    foreach (var (_, vᴛ1) in range(all)) {
        Ꮡstrings = vᴛ1;
        stringsΔ1 = ref Ꮡstrings.DerefOrNull();

        @out += stringsΔ1.String();
    }

    return @out + stringsΔ1.String();
}

partial struct ring {
    internal ж<ring> next;
    internal @string name;
}

internal static nint /*total*/ walked(ж<time.Time> Ꮡtime, nint step) {
    nint total = default;
    ref var timeΔ1 = ref Ꮡtime.DerefOrNull();

    for (Ꮡtime = after(Ꮡtime, step), timeΔ1 = ref Ꮡtime.DerefOrNull(); Ꮡtime != nil; Ꮡtime = after(Ꮡtime, step), timeΔ1 = ref Ꮡtime.DerefOrNull()) {
        total += Ꮡtime.YearDay();
    }

    return total;
}

internal static ж<time.Time> after(ж<time.Time> t, nint step) {
    ref var next = ref heap<time.Time>(t.AddDate(0, 0, step), out var Ꮡnext); if (next.Year() == t.Year()) {
        return Ꮡnext;
    }

    return default;
}

internal static @string last(this ж<ring> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    while (r.next != nil) {
        Ꮡr = r.next; r = ref Ꮡr.DerefOrNull();
    }

    return r.name;
}

internal static partial void main() {
    var b = other("b");
    fmt.Println(reassign(nil, ["a", "bb"]), reassign(b, default));
    ref var t = ref heap<time.Time>(out var Ꮡt);
    t = time.Unix(0, 0).UTC();
    ref var u = ref heap<time.Time>(out var Ꮡu);
    u = time.Unix(86400 * 400, 0).UTC();
    fmt.Println(plainAssign(Ꮡt, Ꮡu));
    var f = captured(b);
    fmt.Println(f(), f(), addressed(b), deferred(b));
    var x = Ꮡ(new box());
    x.set(b);
    fmt.Println(x.b.OrTypedNil());

    var (ᴛ1, ᴛ2) = defined(b);
    fmt.Println(ᴛ1, ᴛ2);

    var c = new channel<ж<strings.Builder>>(1);
    fmt.Println(received(b, c));
    c.ᐸꟷ(other("sent"));
    fmt.Println(received(b, c), ranged(b, slice<ж<strings.Builder>>([other("1"), other("2")])));
    fmt.Println(walked(Ꮡt, 100), (Ꮡ(new ring(Ꮡ(new ring(nil, "end")), "start"))).last());
}

} // end main_package
