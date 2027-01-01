namespace go;

using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct leg {
    internal nint n;
}

internal static void M(this leg l, any a) { fmt.Println("leg", l.n, a); }

public partial interface take_ms /*dyn*/ :
    mover,
    both
{
    new void M(any _);
}

internal static nint take(slice<take_ms> ms) { return len(ms); }

internal static nint takeEmbed(slice<take_ms> ms) { return len(ms); }

internal partial interface embedSpellings_type /*dyn*/ :
    Δio.Reader
{
}

internal partial interface embedSpellings_rw /*dyn*/ :
    Δio.Reader,
    Δio.Writer
{
}

internal static partial void embedSpellings() {
    any a = slice<take_ms>([new leg(1)]);
    var (b, ok) = a._<slice<take_ms>>(ᐧ);
    fmt.Println(ok, len(b));
    if (ok) {
        b[0].M((@string)"x");
    }
    any c = slice<take_ms>([new leg(2)]);
    (_, ok) = c._<slice<take_ms>>(ᐧ);
    fmt.Println(ok);

    switch (c.type()) {
    case slice<take_ms>: {
        fmt.Println("embeds");
        break;
    }
    default: {
        fmt.Println("no");
        break;
    }}

    var s = slice<take_ms>([new leg(3), new leg(4)]);
    slice<take_ms> t = s;
    t[1].M((@string)"y");
    fmt.Println(take(s), takeEmbed(t));

    mover mv = s[0];
    mv.M("z");
    mv = t[0];
    mv.M("w");

    var mp = new map<@string, take_ms>{["a"] = new leg(5)};
    map<@string, take_ms> mq = mp;
    mq["a"].M((@string)"v");

    var f = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("embedSpellings.func1")] (take_ms x) => {
        x.M("f");
    };
    Action<take_ms> g = f;
    g(new leg(6));

    any r = slice<embedSpellings_type>([new strings_ReaderжembedSpellings_type(strings.NewReader("abc"))]);
    (var rs, ok) = r._<slice<embedSpellings_type>>(ᐧ);
    fmt.Println(ok, len(rs));
    slice<embedSpellings_rw> rw = default;
    slice<Δio.ReadWriter> rw2 = default;
    any arw = rw;
    var (_, ok1) = arw._<slice<Δio.ReadWriter>>(ᐧ);
    var (_, ok2) = ((any)rw2)._<slice<embedSpellings_rw>>(ᐧ);
    var (_, ok3) = arw._<slice<embedSpellings_rw>>(ᐧ);
    fmt.Println(ok1, ok2, ok3);
    fmt.Println(has<Set<take_ms>>(new Set<take_ms>()), has<channel<take_ms>>(new channel<take_ms>(0)));

    fmt.Printf("%T %T\n"u8, a, c);
}

partial struct Rows /*[]take_ms*/;

public static slice<take_ms> Shown;

public static partial void Take(take_ms m) { m.M("take"); }

public partial interface both {
    void M(any _);
}

internal static partial void two(take_ms x, take_ms y) {
    y = x;
    x = y;
    both b = x;
    b.M("two");
    x.M("x");
}


partial struct nest {
    public take_ms F;
    public Func<take_ms, slice<take_ms>> G;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object shownˢ = (@string)"shown"u8;

internal partial struct nestedEmbedSpellings_type /*dyn*/ {
    public slice<take_ms> F;
}

internal partial interface nestedEmbedSpellings_hidden /*dyn*/ :
    mover
{
    void hid();
}

internal static partial void nestedEmbedSpellings() {
    any a = new nestedEmbedSpellings_type();
    var (_, ok) = a._<nestedEmbedSpellings_type>(ᐧ);
    var n = new nest(G: [GoFunc("nestedEmbedSpellings.func1")] (take_ms x) => slice<take_ms>([x]));
    n.F = new leg(7);
    n.G(n.F)[0].M((@string)"n");
    Rows r = Shown;
    r = append(r, n.F);
    Shown = r;
    Shown[0].M(shownˢ);
    Take(r[0]);
    two(r[0], r[0]);
    fmt.Println(ok, len(r));
    fmt.Printf("%T %T\n"u8, n.F, (n.G).OrTypedNilFunc());
    nestedEmbedSpellings_hidden hidden = default;
    nestedEmbedSpellings_hidden hidden2 = hidden;
    fmt.Println(hidden2 == nil);
}

} // end main_package
