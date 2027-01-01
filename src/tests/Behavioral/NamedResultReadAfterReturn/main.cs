namespace go;

using errors = errors_package;
using fmt = fmt_package;
using os = os_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Conn {
    public @string Name;
}

public static void Close(this ж<Conn> Ꮡc) { fmt.Println("close", Ꮡc != nil); }

internal static slice<Action> cleanups;

internal static void cleanup(Action f) { cleanups = append(cleanups, f); }

internal static ж<Conn> /*c*/ open(@string name) {
    ж<Conn> c = default;

    cleanup([GoFunc("open.func1")] () => {
        c.Close();
    });
    return c = Ꮡ(new Conn(name));
}

internal static (ж<Conn> c, error err) openErr(@string name) {
    ж<Conn> c = default;
    error err = default;

    cleanup([GoFunc("openErr.func1")] () => {
        fmt.Println("open", c != nil, err);
    });
    if (name == ""u8) {
        (c, err) = (default, errors.New("no name")); return (c, err);
    }
    (c, err) = dial(name); return (c, err);
}

internal static (ж<Conn>, error) dial(@string name) { return (Ꮡ(new Conn(name)), default); }

partial struct counter {
    internal Func<nint> get;
}

internal static (nint n, counter c) newCounter() {
    nint n = default;
    counter c = default;

    c.get = [GoFunc("newCounter.func1")] () => n;
    (n, counter ᴛ1) = (5, c); return (n, ᴛ1);
}

internal static (nint n, ж<nint> p) pointer() {
    ref var n = ref heap(new nint(), out var Ꮡn);
    ж<nint> p = default;

    p = Ꮡn;
    (n, ж<nint> ᴛ2) = (7, p); return (n, ᴛ2);
}

internal static (/*[3]*/ array<nint> a, slice<nint> s, Func<nint> get) Δarray() {
    array<nint> a = new(3);
    slice<nint> s = default;
    Func<nint> get = default;

    s = a[..];
    get = [GoFunc("array.func1")] () => a[1];
    (var ᴛ5, slice<nint> ᴛ3, Func<nint> ᴛ4) = (array<nint>([1, 2, 3]), s, get); a.Assign(ᴛ5); return (a.Clone(), ᴛ3, ᴛ4);
}

internal static /*[2]*/ array<nint> /*a*/ oneArray(ref Func<nint> keep) {
    array<nint> a = new(2);

    keep = [GoFunc("oneArray.func1")] () => a[0] + a[1];
    a.Assign(array<nint>([3, 4])); return a.Clone();
}

internal static (@string a, @string b) swap(ref Func<@string> keep) {
    @string a = default;
    @string b = default;

    (a, b) = ("a", "b");
    keep = [GoFunc("swap.func1")] @string () => a + b;
    (a, b) = (b, a); return (a, b);
}

internal static (@string s, nint n, error err) shorter(ref Func<@string> keep) {
    @string s = default;
    nint n = default;
    error err = default;

    keep = [GoFunc("shorter.func1")] @string () => fmt.Sprint(s, n, err);
    (s, n, err) = (strings.ToUpper("x"), len(s), default); return (s, n, err);
}

internal static partial nint /*sum*/ goroutine(channel<bool> start, channel<bool> done) {
    nint sum = default;

    var doneʗ1 = done;
    var startʗ1 = start;
    goǃ([GoFunc("goroutine.func1")] () => {
        ᐸꟷ(startʗ1);
        fmt.Println("sum", sum);
        doneʗ1.ᐸꟷ(true);
    });
    foreach (var i in range(4)) {
        if (i == 3) {
            return sum = i * 10;
        }
    }
    return sum = -1;
}

internal static T /*r*/ generic<T>(T v, ref Func<T> keep) {
    T r = builtin.GoZero<T>();
    v = v.ΔCopy();

    keep = [GoFunc("generic[...].func1")] () => r.ΔCopy();
    r = v; return r.ΔCopy();
}

internal static partial void inLiteral() {
    ref var show = ref heap<Action>(out var Ꮡshow);
    [GoFunc("inLiteral.func1")] (slice<nint> r, bool ok) f() {
        slice<nint> r = default;
        bool ok = default;
        Ꮡshow.ValueSlot = [GoFunc("inLiteral.func1.1")] () => {
            fmt.Println("literal", r, ok);
        };
        return (r = slice<nint>([1, 2]), ok = true);
    }
    f();
    show();
}

internal static nint /*n*/ throughHelper(ref Action keep) {
    nint n = default;

    [GoFunc("throughHelper.func1")] void print() {
        fmt.Println("helper", n);
    }
    var printʗ1 = print;
    keep = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("throughHelper.func2")] () => {
        printʗ1();
    };
    return n = 9;
}

internal static partial (nint n, error err) helperOnly() {
    nint n = default;

    [GoFunc("helperOnly.func1")] void add(nint d) {
        n += d;
    }
    add(2);
    add(3);
    return (n * 2, default);
}

internal static @string /*v*/ kept(bool old) {
    @string v = default;

    v = "old";
    cleanup([GoFunc("kept.func1")] () => {
        fmt.Println("kept", v);
    });
    if (old) {
        return v;
    }
    var (_, found) = os.LookupEnv("NAMED_RESULT_READ_AFTER_RETURN");
    switch (ᐧ) {
    case {} when found: {
        return v = "found";
    }
    default: {
        return v = "new";
    }}

}

internal static partial void runCleanups() {
    foreach (var (_, f) in range(cleanups)) {
        f();
    }
    cleanups = default;
}

internal static partial void main() {
    open("db");
    openErr("");
    openErr("db");
    kept(true);
    kept(false);
    runCleanups();

    var (n, c) = newCounter();
    n++;
    fmt.Println("counter", n, c.get());

    var (m, p) = pointer();
    p.Value += 1;
    fmt.Println("pointer", m, p.Value);

    var (a, s, get) = Δarray();
    s[1] = 20;
    fmt.Println("array", a.Clone(), s, get());

    ref var sum = ref heap<Func<nint>>(out var Ꮡsum);
    var b = oneArray(ref sum);
    b[0] = 100;
    fmt.Println("one array", b.Clone(), sum());

    ref var both = ref heap<Func<@string>>(out var Ꮡboth);
    var (x, y) = swap(ref both);
    fmt.Println("swap", x, y, both());

    ref var all = ref heap<Func<@string>>(out var Ꮡall);
    var (ᴛ6, ᴛ7, ᴛ8) = shorter(ref all);
    fmt.Println(ᴛ6, ᴛ7, ᴛ8);
    fmt.Println(all());

    var (start, done) = (new channel<bool>(0), new channel<bool>(0));
    fmt.Println(goroutine(start, done));
    start.ᐸꟷ(true);
    ᐸꟷ(done);

    ref var g = ref heap<Func<@string>>(out var Ꮡg);
    fmt.Println(generic((@string)"t", ref g), g());

    inLiteral();

    ref var h = ref heap<Action>(out var Ꮡh);
    throughHelper(ref h);
    h();
    var (ᴛ9, ᴛ10) = helperOnly();
    fmt.Println(ᴛ9, ᴛ10);
}

} // end main_package
