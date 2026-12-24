namespace go;

using fmt = fmt_package;
using time = time_package;
using ꓸꓸꓸlabel = variadic<main_package.label>;

partial class main_package {

partial struct label /*@string*/;

partial struct level /*num:nint*/;

partial struct ratio /*num:float64*/;

internal static readonly @string prefix = "x"u8;

internal static readonly label typedLabel = "t"u8;

internal static readonly @string plainText = "p"u8;

internal static UntypedInt depth => 3;

internal static UntypedFloat half => 0.5;

partial struct H {
    internal @string s;
}

internal static void label⁔(/*this*/ ref H h, label n) { fmt.Println("label", h.s, n); }
internal static void val⁔(/*this*/ H h, label n) { fmt.Println("val", n); }
internal static void two⁔(/*this*/ ref H h, label n, level l) { fmt.Println("two", n, l); }
internal static void rat⁔(/*this*/ ref H h, ratio r, @string s) { fmt.Println("rat", r, s); }

internal static void many⁔(/*this*/ ref H h, nint a, params ꓸꓸꓸlabel nʗp) {
    var n = nʗp.slice();

    fmt.Println("many", a, n);
}

internal static error res⁔(/*this*/ ref H h, label n) {
    fmt.Println("res", n);
    return default;
}

internal static void tail(params ꓸꓸꓸlabel nʗp) {
    var n = nʗp.slice();

    fmt.Println("tail", len(n), n);
}

internal static void free(label n) { fmt.Println("free", n); }

partial interface labeler {
    void label(label n);
}

internal static void constants(ж<H> h, @string s) { GoFrame ᒐ = default; try {
    labeler i = new Hжlabeler(h);
    defer(h.label, (label)(prefix), ref ᒐ);
    defer(h.label, (label)(prefix + "y"), ref ᒐ);
    defer(h.label, (label)("z" + prefix), ref ᒐ);
    defer(h.label, (label)(prefix + prefix), ref ᒐ);
    defer(h.label, (label)(prefix), ref ᒐ);
    defer(h.label, typedLabel, ref ᒐ);
    defer(h.label, typedLabel + "u"u8, ref ᒐ);
    defer(h.label, (label)s, ref ᒐ);
    defer(h.label, (label)plainText, ref ᒐ);
    defer(h.label, (label)(time.RFC822), ref ᒐ);
    defer(h.label, (label)(time.Kitchen + "!"), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.val(ᴛ1), h.Value, (@string)prefix, ref ᒐ);
    defer(h.two, (label)(prefix), (level)(depth), ref ᒐ);
    defer(h.two, (label)((@string)"a"), (level)(depth + 1), ref ᒐ);
    defer(h.rat, (ratio)(half), (@string)prefix, ref ᒐ);
    defer(h.rat, (ratio)(half * 2D), plainText, ref ᒐ);
    defer(() => h.Value.many(1, prefix, (label)((@string)("b")), prefix + "c"), ref ᒐ);
    defer(h.res, (label)(prefix), ref ᒐ);
    defer(() => h.Value.many(1, "a"u8, (label)((@string)("b"))), ref ᒐ);
    defer(() => tail("a"u8, (label)((@string)("")), (label)((@string)("c")), (label)((@string)("d" + "e"))), ref ᒐ);
    defer(() => free(prefix), ref ᒐ);
    var iʗ1 = i;
    defer(iʗ1.label, (label)(prefix), ref ᒐ);
    defer([GoFunc("constants.func1")] (label n) => {
        fmt.Println("lit", n);
    }, (label)(prefix), ref ᒐ);
    defer([GoFunc("constants.func2")] (label n) => {
        fmt.Println("lit", n);
    }, (label)(prefix + "w"), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void labels() {
    constants(Ꮡ(new H("h")), "s");
    var c = new channel<bool>(0);
    var cʗ1 = c;
    goǃ([GoFunc("labels.func1")] (label n) => {
        fmt.Println(n);
        cʗ1.ᐸꟷ(true);
    }, (label)(prefix));
    ᐸꟷ(c);
    var h = Ꮡ(new H("g"));
    var cʗ2 = c;
    var hʗ1 = h;
    goǃ([GoFunc("labels.func2")] () => {
        hʗ1.label(prefix);
        cʗ2.ᐸꟷ(true);
    });
    ᐸꟷ(c);
}

} // end main_package
